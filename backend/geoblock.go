package main

// 국가 차단: APNIC 이 공개하는 IP 배정 목록(delegated-apnic-latest)에서 막을 나라의 대역을 뽑아,
// 그 대역에서 온 요청에 403 을 준다. 가입·키가 필요 없다.
//   GEOBLOCK_COUNTRIES  막을 나라 (ISO 코드, 쉼표로 구분. 예: CN). 비우면 끈다 (기본: 끔)
//   GEOBLOCK_URL        목록 주소 (기본: APNIC)
//   GEOBLOCK_CACHE      받은 목록을 저장할 파일 (기본: DB 폴더의 geoblock-apnic.txt). 재시작할 때 바로 쓴다
// 목록은 하루에 한 번 새로 받는다. 받기에 실패하면 마지막 목록을 계속 쓰고,
// 목록이 아예 없으면 막지 않는다 (사이트 전체가 막히는 일을 피하려고).
// 기준은 "어느 나라·지역에 배정한 대역인가"이다. 홍콩(HK)·마카오(MO)·대만(TW)은 CN 과 따로 적어야 한다.

import (
	"bufio"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const geoDefaultURL = "https://ftp.apnic.net/stats/apnic/delegated-apnic-latest"

type span64 struct{ lo, hi uint64 }

type geoTable struct {
	v4 []span64 // IPv4 주소(32비트)
	v6 []span64 // IPv6 앞 64비트 (APNIC 배정은 /64 보다 넓다)
}

var (
	geoTab     atomic.Pointer[geoTable]
	geoBlocked atomic.Int64
)

func (t *geoTable) size() int { return len(t.v4) + len(t.v6) }

func spanHas(s []span64, x uint64) bool {
	i := sort.Search(len(s), func(i int) bool { return s[i].hi >= x })
	return i < len(s) && s[i].lo <= x
}

func (t *geoTable) has(a netip.Addr) bool {
	a = a.Unmap()
	if a.Is4() {
		b := a.As4()
		return spanHas(t.v4, uint64(b[0])<<24|uint64(b[1])<<16|uint64(b[2])<<8|uint64(b[3]))
	}
	if a.Is6() {
		b := a.As16()
		var x uint64
		for _, c := range b[:8] {
			x = x<<8 | uint64(c)
		}
		return spanHas(t.v6, x)
	}
	return false
}

// 정렬하고 겹치거나 붙은 구간을 합친다
func mergeSpans(s []span64) []span64 {
	sort.Slice(s, func(i, j int) bool { return s[i].lo < s[j].lo })
	out := s[:0]
	for _, x := range s {
		if n := len(out); n > 0 && x.lo <= out[n-1].hi+1 {
			if x.hi > out[n-1].hi {
				out[n-1].hi = x.hi
			}
			continue
		}
		out = append(out, x)
	}
	return out
}

// parseDelegated: "apnic|CN|ipv4|1.0.1.0|256|20110414|allocated" 같은 줄에서 고른 나라의 대역만 뽑는다
// (ipv4 는 다섯째 칸이 주소 개수, ipv6 는 접두사 길이)
func parseDelegated(r io.Reader, countries map[string]bool) (*geoTable, error) {
	t := &geoTable{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 4096), 4096)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || line[0] == '#' {
			continue
		}
		f := strings.Split(line, "|")
		if len(f) < 7 || !countries[f[1]] {
			continue
		}
		if f[6] != "allocated" && f[6] != "assigned" {
			continue
		}
		a, err := netip.ParseAddr(f[3])
		if err != nil {
			continue
		}
		n, err := strconv.ParseUint(f[4], 10, 64)
		if err != nil || n == 0 {
			continue
		}
		switch {
		case f[2] == "ipv4" && a.Is4():
			b := a.As4()
			lo := uint64(b[0])<<24 | uint64(b[1])<<16 | uint64(b[2])<<8 | uint64(b[3])
			hi := lo + n - 1
			if hi > 0xFFFFFFFF {
				continue
			}
			t.v4 = append(t.v4, span64{lo, hi})
		case f[2] == "ipv6" && a.Is6() && n >= 1 && n <= 64:
			b := a.As16()
			var lo uint64
			for _, c := range b[:8] {
				lo = lo<<8 | uint64(c)
			}
			hi := lo | (^uint64(0) >> n)
			t.v6 = append(t.v6, span64{lo, hi})
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	t.v4, t.v6 = mergeSpans(t.v4), mergeSpans(t.v6)
	if t.size() == 0 {
		return nil, fmt.Errorf("목록에 고른 나라의 대역이 없어요")
	}
	return t, nil
}

func loadGeoFile(path string, countries map[string]bool) (*geoTable, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return parseDelegated(f, countries)
}

// 목록을 받아 임시 파일에 쓰고, 읽어서 문제없으면 캐시 파일로 바꾼다
func fetchGeo(url, cache string, countries map[string]bool) (*geoTable, error) {
	c := &http.Client{Timeout: 2 * time.Minute}
	resp, err := c.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	tmp := cache + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(f, io.LimitReader(resp.Body, 64<<20))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return nil, err
	}
	t, err := loadGeoFile(tmp, countries)
	if err != nil {
		os.Remove(tmp)
		return nil, err
	}
	// 받은 목록이 지금 것보다 크게 줄었으면 잘린 파일로 보고 버린다
	if old := geoTab.Load(); old != nil && t.size() < old.size()/2 {
		os.Remove(tmp)
		return nil, fmt.Errorf("대역 수가 너무 줄었어요 (%d → %d)", old.size(), t.size())
	}
	if err := os.Rename(tmp, cache); err != nil {
		return nil, err
	}
	return t, nil
}

func startGeoblock(dataDir string) {
	countries := map[string]bool{}
	for _, c := range strings.Split(os.Getenv("GEOBLOCK_COUNTRIES"), ",") {
		if c = strings.ToUpper(strings.TrimSpace(c)); c != "" {
			countries[c] = true
		}
	}
	if len(countries) == 0 {
		return
	}
	names := make([]string, 0, len(countries))
	for c := range countries {
		names = append(names, c)
	}
	sort.Strings(names)
	url := env("GEOBLOCK_URL", geoDefaultURL)
	cache := env("GEOBLOCK_CACHE", filepath.Join(dataDir, "geoblock-apnic.txt"))

	fresh := false
	if t, err := loadGeoFile(cache, countries); err == nil {
		geoTab.Store(t)
		log.Printf("[geoblock] %v 차단: 저장된 목록 %d개 대역", names, t.size())
		if st, err := os.Stat(cache); err == nil && time.Since(st.ModTime()) < 20*time.Hour {
			fresh = true
		}
	}
	update := func() {
		t, err := fetchGeo(url, cache, countries)
		if err != nil {
			if geoTab.Load() == nil {
				log.Printf("[geoblock] 목록을 받지 못해 아직 막지 않아요: %v", err)
			} else {
				log.Printf("[geoblock] 새 목록을 받지 못해 이전 목록을 계속 써요: %v", err)
			}
			return
		}
		geoTab.Store(t)
		log.Printf("[geoblock] %v 차단: 새 목록 %d개 대역 (지난 갱신 뒤 막은 요청 %d번)", names, t.size(), geoBlocked.Swap(0))
	}
	go func() {
		if !fresh {
			update()
		}
		for range time.Tick(24 * time.Hour) {
			update()
		}
	}()
}

// geoDenied: 막을 나라에서 온 요청인가 (내부망·목록 없음은 통과)
func geoDenied(r *http.Request) bool {
	t := geoTab.Load()
	if t == nil {
		return false
	}
	a, err := netip.ParseAddr(clientIP(r))
	if err != nil || a.IsLoopback() || a.IsPrivate() {
		return false
	}
	if t.has(a) {
		geoBlocked.Add(1)
		return true
	}
	return false
}

const geoContact = "minthod0ri@gmail.com"

// 막힌 사람에게 보여 주는 안내 페이지 (한국어·English·日本語·中文). 스크립트 없이 CSP 안에서 보인다
const geoPage = `<!doctype html>
<html lang="ko">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex">
<title>Access restricted · 접속 제한 · アクセス制限 · 访问受限</title>
<style>
body{margin:0;background:#f6f4ef;color:#222;font:16px/1.7 system-ui,-apple-system,"Segoe UI","Noto Sans KR","Noto Sans JP","Noto Sans SC",sans-serif}
main{max-width:640px;margin:0 auto;padding:40px 20px 60px}
h1{font-size:22px;margin:0 0 6px;text-align:center}
.mark{font-size:44px;line-height:1;margin-bottom:12px;text-align:center}
section{background:#fff;border:1px solid #e4dfd4;border-radius:12px;padding:18px 20px;margin:14px 0}
section h2{font-size:17px;margin:0 0 6px}
section p{margin:0}
.mail{display:block;text-align:center;font-size:20px;font-weight:700;margin:22px 0 6px;color:#b5402f;text-decoration:none;word-break:break-all}
.ip{text-align:center;color:#666;font-size:14px}
code{background:#f0ece3;padding:2px 6px;border-radius:6px}
@media (prefers-color-scheme:dark){body{background:#1b1a18;color:#eee}section{background:#262522;border-color:#3a3833}.ip{color:#aaa}code{background:#33312c}.mail{color:#ef7b66}}
</style>
</head>
<body>
<main>
<div class="mark">🚫</div>
<h1>Access restricted</h1>
<a class="mail" href="mailto:{{MAIL}}">{{MAIL}}</a>
<p class="ip">IP: <code>{{IP}}</code></p>

<section lang="ko">
<h2>접속이 제한되었습니다</h2>
<p>고객님의 IP 대역(중국·홍콩·마카오·대만)에서는 이 사이트에 접속할 수 없도록 막혀 있습니다. 이용을 원하시면 위 메일 주소로 연락해 주세요. 메일에 위의 IP 주소를 함께 적어 주시면 확인이 빠릅니다.</p>
</section>

<section lang="en">
<h2>Access restricted</h2>
<p>Access to this site is blocked for your IP range (mainland China, Hong Kong, Macau and Taiwan). If you would like to use this site, please contact us at the email address above. Including the IP address shown above will help us respond faster.</p>
</section>

<section lang="ja">
<h2>アクセスが制限されています</h2>
<p>お客様のIPアドレス帯(中国・香港・マカオ・台湾)からは、このサイトにアクセスできないよう制限されています。ご利用を希望される場合は、上記のメールアドレスまでご連絡ください。メールに上記のIPアドレスを記載いただくと、確認がスムーズです。</p>
</section>

<section lang="zh-Hans">
<h2>访问受限</h2>
<p>您所在的IP地址段(中国大陆、香港、澳门、台湾)已被限制访问本网站。如需使用，请发送邮件至上方地址。邮件中请附上上方显示的IP地址，以便我们尽快处理。</p>
</section>

<section lang="zh-Hant">
<h2>存取受限</h2>
<p>您所在的IP位址範圍(中國大陸、香港、澳門、台灣)已被限制存取本網站。如需使用，請寄信至上方地址。信中請附上上方顯示的IP位址，以便我們盡快處理。</p>
</section>
</main>
</body>
</html>
`

// sendGeoBlocked: 막힌 요청에 403 과 안내를 보낸다 (API 는 JSON, 나머지는 안내 페이지)
func sendGeoBlocked(w http.ResponseWriter, r *http.Request) {
	ip := html.EscapeString(clientIP(r))
	hdr := map[string]string{"Cache-Control": "no-store"}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		hdr["Content-Type"] = "application/json; charset=utf-8"
		b, _ := jsonMarshal(M{"error": "Access from your region is restricted. Contact: " + geoContact, "code": "geo_blocked"})
		send(w, r, 403, b, hdr)
		return
	}
	hdr["Content-Type"] = "text/html; charset=utf-8"
	page := strings.NewReplacer("{{MAIL}}", geoContact, "{{IP}}", ip).Replace(geoPage)
	send(w, r, 403, []byte(page), hdr)
}
