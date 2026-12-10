package main

// HTTP 서버: 라우팅, 쿠키 세션, 정적 파일, 정리 작업
import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"
)

// 전역 상태 (API 처리는 apiMu 로 한 번에 하나씩)
var (
	apiMu                         sync.Mutex
	gdb                           *DB
	gContent                      *Content
	gQuiz                         *Quiz
	gWQuiz                        *WQuiz
	contentDir, baseDir, patchDir string
	cookieSecure                  bool
	prodCache                     bool
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func reloadContent() (*Report, error) {
	next, err := loadContent(contentDir, baseDir, patchDir)
	if err != nil {
		return nil, err
	}
	gContent = next
	gQuiz = makeQuiz(next)
	gWQuiz = makeWordQuiz(next)
	migrateCards(gdb, next)
	errs := 0
	for _, f := range next.Report.Files {
		errs += len(f.Errors)
	}
	log.Printf("콘텐츠 %d/%d자, 단어 %d개 (패치 폴더 %s, 오류 줄 %d)", next.Report.Ready, next.Report.Total, next.Report.Words, patchDir, errs)
	for _, f := range next.Report.Files {
		for i, e := range f.Errors {
			if i >= 20 {
				break
			}
			log.Printf("  %s:%d %s %s", f.File, e.Line, e.C, e.Msg)
		}
	}
	return next.Report, nil
}

// 콘텐츠 보안 정책: 스크립트는 이 사이트 파일만, 글꼴은 Google Fonts, 다른 사이트에 넣어 보이기(iframe) 금지
// style-src 의 'unsafe-inline' 은 화면의 style="" 속성 때문에 필요하다 (스크립트는 막혀 있다)
const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
	"font-src 'self' https://fonts.gstatic.com; img-src 'self' data:; connect-src 'self'; manifest-src 'self'; worker-src 'self'; " +
	"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// ---------- 요청 맥락 ----------
type Ctx struct {
	db      *DB
	content *Content
	quiz    *Quiz
	wquiz   *WQuiz
	user    Row
	sid     string
	params  map[string]string
	query   url.Values
	body    M
	path    string
	ip      string // 접속한 곳 (프록시 뒤면 X-Forwarded-For)
	raw     bool
	cookie  string
}

func (c *Ctx) setSession(t string) { c.cookie = sessionCookie(t, 30*86400) }
func (c *Ctx) clearSession()       { c.cookie = sessionCookie("", 0) }

func sessionCookie(v string, maxAge int) string {
	s := fmt.Sprintf("sid=%s; Path=/; HttpOnly; SameSite=Lax; Max-Age=%d", v, maxAge)
	if cookieSecure {
		s += "; Secure"
	}
	return s
}

func (c *Ctx) need() Row {
	if c.user == nil {
		panic(httpErr(401, "로그인이 필요해요."))
	}
	if c.user.I("must_change") != 0 && !strings.HasPrefix(c.path, "/api/auth/") && c.path != "/api/me" {
		panic(httpErr(403, "새 비밀번호를 먼저 정해 주세요.", "must_change"))
	}
	return c.user
}
func (c *Ctx) member() Row {
	u := c.need()
	if u.S("role") == "guest" {
		panic(httpErr(403, "회원가입 후 이용할 수 있어요.", "guest"))
	}
	return u
}
func (c *Ctx) admin() Row {
	u := c.need()
	if u.S("role") != "admin" {
		panic(httpErr(403, "관리자만 볼 수 있어요."))
	}
	return u
}

// ---------- 라우팅 ----------
type route struct {
	method string
	re     *regexp.Regexp
	names  []string
	fn     func(*Ctx) any
}

var routes []route

func addRoutes(table map[string]func(*Ctx) any) {
	for key, fn := range table {
		p := strings.SplitN(key, " ", 2)
		names := []string{}
		pat := regexp.MustCompile(`:(\w+)`).ReplaceAllStringFunc(p[1], func(m string) string {
			names = append(names, m[1:])
			return `([^/]+)`
		})
		routes = append(routes, route{method: p[0], re: regexp.MustCompile("^" + pat + "$"), names: names, fn: fn})
	}
}

// 인증 요청 속도 제한 (IP당 1분 30회)
type hit struct {
	n     int
	reset int64
}

var (
	hitsMu sync.Mutex
	hits   = map[string]*hit{}
)

// rateLimited: key(IP + 종류)마다 1분에 limit 번까지
func rateLimited(key string, limit int) bool {
	hitsMu.Lock()
	defer hitsMu.Unlock()
	t := nowMs()
	h := hits[key]
	if h == nil {
		h = &hit{reset: t + 60e3}
		hits[key] = h
	}
	if t > h.reset {
		h.n = 0
		h.reset = t + 60e3
	}
	h.n++
	return h.n > limit
}

// clientIP: 요청한 곳의 IP. X-Forwarded-For 는 바로 앞이 내부망(Caddy 같은 프록시)일 때만 믿는다
// (인터넷에서 바로 들어온 요청이 헤더를 꾸며 비율 제한을 피하지 못하게)
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil && (ip.IsLoopback() || ip.IsPrivate()) {
		if xf := r.Header.Get("X-Forwarded-For"); xf != "" {
			parts := strings.Split(xf, ",")
			// 프록시가 덧붙인 마지막 값이 실제로 접속한 곳이다
			if v := strings.TrimSpace(parts[len(parts)-1]); net.ParseIP(v) != nil {
				return v
			}
		}
	}
	return host
}

func acceptsGzip(r *http.Request) bool {
	for _, p := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		if strings.TrimSpace(strings.SplitN(p, ";", 2)[0]) == "gzip" {
			return true
		}
	}
	return false
}

func gzipBytes(b []byte, level int) []byte {
	var buf bytes.Buffer
	w, _ := gzip.NewWriterLevel(&buf, level)
	w.Write(b)
	w.Close()
	return buf.Bytes()
}

func send(w http.ResponseWriter, r *http.Request, status int, body []byte, headers map[string]string) {
	h := w.Header()
	for k, v := range headers {
		h.Set(k, v)
	}
	if len(body) > 1024 && acceptsGzip(r) && h.Get("Content-Encoding") == "" {
		body = gzipBytes(body, gzip.DefaultCompression)
		h.Set("Content-Encoding", "gzip")
		h.Set("Vary", "Accept-Encoding")
	}
	h.Set("Content-Length", fmt.Sprint(len(body)))
	w.WriteHeader(status)
	if r.Method != http.MethodHead && status != http.StatusNotModified {
		w.Write(body)
	}
}

func readBody(r *http.Request) M {
	b, err := io.ReadAll(io.LimitReader(r.Body, 256*1024+1))
	if err != nil {
		panic(httpErr(400, "잘못된 요청이에요."))
	}
	if len(b) > 256*1024 {
		panic(httpErr(413, "요청이 너무 커요."))
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return M{}
	}
	var v any
	if json.Unmarshal(b, &v) != nil {
		panic(httpErr(400, "잘못된 요청이에요."))
	}
	return obj(v)
}

func handleAPI(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	var rt *route
	var m []string
	for i := range routes {
		if routes[i].method == r.Method {
			if mm := routes[i].re.FindStringSubmatch(p); mm != nil {
				rt, m = &routes[i], mm
				break
			}
		}
	}
	if rt == nil {
		panic(httpErr(404, "없는 주소예요."))
	}
	// 인증 요청 비율 제한: 로그인·가입 등 IP당 1분 30회, 아이디 확인(입력할 때마다 부름) 120회
	if strings.HasPrefix(p, "/api/auth/") {
		kind, limit := "auth", 30
		if r.Method == "GET" {
			kind, limit = "check", 120
		}
		if rateLimited(clientIP(r)+"|"+kind, limit) {
			panic(httpErr(429, "요청이 너무 많아요. 잠시 뒤에 다시 시도해 주세요."))
		}
	}
	// 다른 사이트에서 보낸 상태 변경 요청 차단
	if r.Method != "GET" && r.Header.Get("X-Requested-With") != "kanji" {
		panic(httpErr(403, "허용되지 않은 요청이에요."))
	}
	params := map[string]string{}
	for i, n := range rt.names {
		v, err := url.PathUnescape(m[i+1])
		if err != nil {
			v = m[i+1]
		}
		params[n] = v
	}
	body := M{}
	if r.Method != "GET" {
		body = readBody(r)
	}

	apiMu.Lock()
	defer apiMu.Unlock()
	sid := ""
	if ck, err := r.Cookie("sid"); err == nil {
		sid, _ = url.QueryUnescape(ck.Value)
	}
	c := &Ctx{db: gdb, content: gContent, quiz: gQuiz, wquiz: gWQuiz, sid: sid, params: params, query: r.URL.Query(), body: body, path: p, ip: clientIP(r)}
	c.user = currentUser(gdb, sid)
	result := rt.fn(c)
	if c.cookie != "" {
		w.Header().Add("Set-Cookie", c.cookie)
	}
	if c.raw {
		ct := c.content
		if r.Header.Get("If-None-Match") == ct.Etag {
			send(w, r, 304, nil, map[string]string{"ETag": ct.Etag})
			return
		}
		hdr := map[string]string{"Content-Type": "application/json; charset=utf-8", "ETag": ct.Etag, "Cache-Control": "no-cache"}
		if acceptsGzip(r) {
			// 콘텐츠는 불러올 때 한 번만 압축해 둔다
			if ct.Gz == nil {
				ct.Gz = gzipBytes(ct.Raw, gzip.BestCompression)
			}
			hdr["Content-Encoding"] = "gzip"
			hdr["Vary"] = "Accept-Encoding"
			send(w, r, 200, ct.Gz, hdr)
			return
		}
		send(w, r, 200, ct.Raw, hdr)
		return
	}
	if result == nil {
		result = M{}
	}
	b, err := jsonMarshal(result)
	if err != nil {
		panic(err)
	}
	send(w, r, 200, b, map[string]string{"Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-store"})
}

// ---------- 정적 파일 ----------
type staticEntry struct {
	buf  []byte
	gz   []byte // 미리 압축해 둔 내용 (처음 요청 때 만든다)
	etag string
}

var (
	webDir      string
	staticMu    sync.Mutex
	staticCache = map[string]*staticEntry{}
)

var mimeTypes = map[string]string{
	".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8",
	".svg": "image/svg+xml", ".json": "application/json", ".webmanifest": "application/manifest+json",
	".png": "image/png", ".ico": "image/x-icon", ".txt": "text/plain; charset=utf-8", ".woff2": "font/woff2",
}

func serveStatic(w http.ResponseWriter, r *http.Request) {
	p, err := url.PathUnescape(r.URL.Path)
	if err != nil {
		p = r.URL.Path
	}
	if p == "/" || path.Ext(p) == "" {
		p = "/index.html"
	}
	clean := path.Clean("/" + p)
	file := filepath.Join(webDir, filepath.FromSlash(clean))
	if !strings.HasPrefix(file, webDir) {
		send(w, r, 403, []byte("forbidden"), nil)
		return
	}
	staticMu.Lock()
	e := staticCache[file]
	staticMu.Unlock()
	if e == nil {
		st, err := os.Stat(file)
		if err != nil || !st.Mode().IsRegular() {
			send(w, r, 404, []byte("not found"), map[string]string{"Content-Type": "text/plain"})
			return
		}
		buf, err := os.ReadFile(file)
		if err != nil {
			send(w, r, 404, []byte("not found"), map[string]string{"Content-Type": "text/plain"})
			return
		}
		sum := sha256.Sum256(buf)
		e = &staticEntry{buf: buf, etag: `"` + hex.EncodeToString(sum[:])[:16] + `"`}
		if prodCache {
			staticMu.Lock()
			staticCache[file] = e
			staticMu.Unlock()
		}
	}
	ext := path.Ext(clean)
	cache := "public, max-age=3600"
	switch {
	case strings.HasPrefix(clean, "/strokes/"):
		// 획순 묶음: 거의 바뀌지 않지만 이름이 같아서 immutable 로 두지 않는다
		cache = "public, max-age=604800"
	case strings.HasPrefix(clean, "/assets/"):
		// Vite 빌드 결과: 파일 이름에 해시가 들어 있다
		cache = "public, max-age=31536000, immutable"
	case clean == "/index.html" || clean == "/sw.js" || clean == "/manifest.webmanifest":
		cache = "no-cache"
	}
	if r.Header.Get("If-None-Match") == e.etag {
		send(w, r, 304, nil, map[string]string{"ETag": e.etag})
		return
	}
	ct := mimeTypes[ext]
	if ct == "" {
		ct = mime.TypeByExtension(ext)
	}
	if ct == "" {
		ct = "application/octet-stream"
	}
	hdr := map[string]string{"Content-Type": ct, "ETag": e.etag, "Cache-Control": cache}
	// 글자 파일(획순 묶음·JS·CSS 등)은 한 번만 압축해 두고 다시 쓴다
	if len(e.buf) > 1024 && acceptsGzip(r) && !strings.HasPrefix(ct, "image/png") && ct != "font/woff2" {
		staticMu.Lock()
		if e.gz == nil {
			e.gz = gzipBytes(e.buf, gzip.BestCompression)
		}
		gz := e.gz
		staticMu.Unlock()
		hdr["Content-Encoding"] = "gzip"
		hdr["Vary"] = "Accept-Encoding"
		send(w, r, 200, gz, hdr)
		return
	}
	send(w, r, 200, e.buf, hdr)
}

func handler(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy", csp)
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	defer func() {
		if rec := recover(); rec != nil {
			status, msg, code := 500, "서버에 문제가 생겼어요. 잠시 뒤에 다시 시도해 주세요.", ""
			var he *HttpError
			if err, ok := rec.(error); ok && errors.As(err, &he) {
				status, msg, code = he.Status, he.Msg, he.Code
			} else {
				log.Printf("오류: %v\n%s", rec, debug.Stack())
			}
			out := M{"error": msg}
			if code != "" {
				out["code"] = code
			}
			b, _ := jsonMarshal(out)
			h.Del("Set-Cookie")
			send(w, r, status, b, map[string]string{"Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-store"})
		}
	}()
	p := r.URL.Path
	if p == "/healthz" {
		send(w, r, 200, []byte("ok"), map[string]string{"Content-Type": "text/plain"})
		return
	}
	if geoDenied(r) {
		sendGeoBlocked(w, r)
		return
	}
	if strings.HasPrefix(p, "/api/") {
		handleAPI(w, r)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		panic(httpErr(405, "method not allowed"))
	}
	serveStatic(w, r)
}

// ---------- 정리 작업 (6시간마다) ----------
func cleanup() {
	apiMu.Lock()
	defer apiMu.Unlock()
	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("정리 작업 오류: %v", rec)
		}
	}()
	t := nowMs()
	gdb.Run("DELETE FROM sessions WHERE expires < ?", t)
	gdb.Run("DELETE FROM users WHERE role = 'guest' AND last_active < ?", t-30*864e5)
	gdb.Run("DELETE FROM review_log WHERE at < ?", t-120*864e5)
	gdb.Run("DELETE FROM exams WHERE kind = 'mock' AND started < ?", t-7*864e5)
	cleanLoginLocks()
	hitsMu.Lock()
	for ip, h := range hits {
		if t > h.reset {
			delete(hits, ip)
		}
	}
	hitsMu.Unlock()
}

func main() {
	log.SetFlags(log.LstdFlags)
	if len(os.Args) > 1 && os.Args[1] == "check" {
		os.Exit(checkMain(os.Args[2:]))
	}

	if len(os.Args) > 1 && os.Args[1] == "backup" {
		os.Exit(backupMain(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "audit" {
		os.Exit(auditMain())
	}
	here, _ := os.Getwd()
	port := env("PORT", "8080")
	dbFile := env("DB_FILE", filepath.Join(here, "data", "kanji.db"))
	webDir, _ = filepath.Abs(env("WEB_DIR", filepath.Join(here, "web")))
	contentDir = env("CONTENT_DIR", filepath.Join(here, "content"))
	// BASE_DIR: 기본 학습 데이터(*.txt) 폴더. 저장소에 없는 실제 데이터를 따로 두거나, CI에서 테스트용 데이터를 쓸 때 바꾼다
	baseDir = env("BASE_DIR", filepath.Join(contentDir, "base"))
	patchDir = env("PATCH_DIR", filepath.Join(filepath.Dir(dbFile), "content"))
	cookieSecure = os.Getenv("COOKIE_SECURE") != "false"
	prodCache = env("APP_ENV", os.Getenv("NODE_ENV")) == "production"

	var err error
	gdb, err = openDB(dbFile)
	if err != nil {
		log.Fatalf("DB를 열 수 없습니다: %v", err)
	}
	if _, err := reloadContent(); err != nil {
		log.Fatalf("콘텐츠를 읽을 수 없습니다: %v", err)
	}
	if err := seedAdmin(gdb); err != nil {
		log.Fatalf("[admin] %v", err)
	}

	addRoutes(authRoutes)
	addRoutes(learnRoutes)
	addRoutes(wordRoutes)
	addRoutes(examRoutes)
	addRoutes(adminRoutes)

	startGeoblock(filepath.Dir(dbFile))

	cleanup()
	go func() {
		for range time.Tick(6 * time.Hour) {
			cleanup()
		}
	}()

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           http.HandlerFunc(handler),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGTERM, syscall.SIGINT)
		<-ch
		srv.Close()
	}()
	log.Printf("[kanji] http://0.0.0.0:%s  (db: %s)", port, dbFile)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	apiMu.Lock()
	gdb.Close()
}
