package main

// 회원가입·로그인·세션·계정 관리. 가입 때 받는 정보는 닉네임·아이디·비밀번호뿐이다.
import (
	"errors"
	"log"
	"math"
	"os"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"
)

const sessionDays = 30

// ---------- 로그인 잠금 (아이디+IP) ----------
const (
	ipLockFails      = 5     // 같은 IP에서 이만큼 틀리면 그 IP만 잠금
	accountLockFails = 30    // 모든 IP를 합쳐 이만큼 틀리면 계정 잠금
	lockMs           = 600e3 // 10분
)

type loginFail struct {
	n     int
	until int64 // 잠금 끝 (0 = 안 잠김)
	reset int64 // 이 시각이 지나면 틀린 수를 다시 센다
}

var (
	failMu sync.Mutex
	fails  = map[string]*loginFail{}
)

func loginLockedUntil(key string) int64 {
	failMu.Lock()
	defer failMu.Unlock()
	if f := fails[key]; f != nil {
		return f.until
	}
	return 0
}

func loginFailed(key string) {
	failMu.Lock()
	defer failMu.Unlock()
	t := nowMs()
	f := fails[key]
	if f == nil || t > f.reset {
		f = &loginFail{reset: t + lockMs}
		fails[key] = f
	}
	f.n++
	if f.n >= ipLockFails {
		f.n, f.until, f.reset = 0, t+lockMs, t+lockMs
	}
}

// clearLoginLocks: 로그인 성공·관리자 잠금 해제 때 그 아이디의 IP 잠금을 모두 푼다
func clearLoginLocks(login string) {
	failMu.Lock()
	defer failMu.Unlock()
	for k := range fails {
		if strings.HasPrefix(k, login+"|") {
			delete(fails, k)
		}
	}
}

// lockedLogins: 지금 어느 IP에서든 잠겨 있는 아이디 (관리자 화면용)
func lockedLogins() []string {
	failMu.Lock()
	defer failMu.Unlock()
	t := nowMs()
	seen := map[string]bool{}
	out := []string{}
	for k, f := range fails {
		if f.until > t {
			login := k[:strings.LastIndex(k, "|")]
			if !seen[login] {
				seen[login] = true
				out = append(out, login)
			}
		}
	}
	return out
}

// cleanLoginLocks: 오래된 기록 정리 (정리 작업에서 부른다)
func cleanLoginLocks() {
	failMu.Lock()
	defer failMu.Unlock()
	t := nowMs()
	for k, f := range fails {
		if t > f.reset && t > f.until {
			delete(fails, k)
		}
	}
}

// dummyHash: 없는 아이디로 로그인할 때 비교용으로 쓰는 해시 (한 번만 만든다)
var dummyHash = sync.OnceValue(func() string { return hashPassword(newToken()) })

var (
	loginRe  = regexp.MustCompile(`^[a-z0-9_]{4,20}$`)
	reLetter = regexp.MustCompile(`[A-Za-z]`)
	reDigit  = regexp.MustCompile(`[0-9]`)
)

func checkPassword(v any) *HttpError {
	pw, ok := v.(string)
	n := utf16Len(pw)
	if !ok || n < 8 || n > 72 {
		return bad("비밀번호는 8~72자로 입력해 주세요.", "password")
	}
	if !reLetter.MatchString(pw) || !reDigit.MatchString(pw) {
		return bad("비밀번호에 영문과 숫자를 함께 써 주세요.", "password")
	}
	return nil
}

func utf16Len(s string) int { return len(utf16Units(s)) }

func mustPassword(v any) string {
	if e := checkPassword(v); e != nil {
		panic(e)
	}
	return v.(string)
}

func checkNickname(v any) string {
	n, ok := v.(string)
	n = strings.TrimSpace(n)
	if !ok || n == "" || utf8.RuneCountInString(n) > 20 {
		panic(bad("닉네임은 1~20자로 입력해 주세요.", "nickname"))
	}
	return n
}

func currentUser(db *DB, sid string) Row {
	if sid == "" {
		return nil
	}
	row := db.Get(`SELECT u.* FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token_hash = ? AND s.expires > ?`, sha256hex(sid), nowMs())
	if row != nil && nowMs()-int64(row.I("last_active")) > 5*60e3 {
		db.Run("UPDATE users SET last_active = ? WHERE id = ?", nowMs(), row.I("id"))
	}
	return row
}

func createSession(db *DB, userID int) string {
	t := newToken()
	db.Run("INSERT INTO sessions (token_hash, user_id, expires) VALUES (?, ?, ?)", sha256hex(t), userID, nowMs()+sessionDays*864e5)
	return t
}

func publicUser(u Row) any {
	if u == nil {
		return nil
	}
	onKana := u.S("on_kana")
	if onKana == "" {
		onKana = "kata"
	}
	wd := u.I("word_daily")
	if wd == 0 {
		wd = 5
	}
	return M{
		"id": u.I("id"), "login": u.Opt("login"), "nickname": u.S("nickname"), "role": u.S("role"), "mustChange": u.I("must_change") != 0,
		"tz": u.S("tz"), "goal": u.S("goal"), "furigana": u.S("furigana"), "autoplay": u.I("autoplay") != 0, "onKana": onKana,
		"writing": u.Null("writing") || u.I("writing") != 0, "dailySets": u.I("daily_sets"), "wordDaily": wd,
	}
}

func userByID(db *DB, id int) Row { return db.Get("SELECT * FROM users WHERE id = ?", id) }

// seedAdmin: 관리자가 하나도 없을 때만 ADMIN_ID / ADMIN_PASSWORD 로 만든다 (처음 시작할 때)
func seedAdmin(db *DB) error {
	if db.Get("SELECT id FROM users WHERE role = 'admin' LIMIT 1") != nil {
		return nil
	}
	login := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_ID")))
	pw := os.Getenv("ADMIN_PASSWORD")
	if login == "" || pw == "" {
		log.Println("[admin] ADMIN_ID / ADMIN_PASSWORD 가 없어 관리자 계정을 만들지 않았습니다.")
		return nil
	}
	if !loginRe.MatchString(login) {
		return errors.New("ADMIN_ID 는 영문 소문자·숫자·밑줄 4~20자여야 합니다")
	}
	if e := checkPassword(pw); e != nil {
		return errors.New("ADMIN_PASSWORD: " + e.Msg)
	}
	t := nowMs()
	db.Run(`INSERT INTO users (login, nickname, pw_hash, role, created_at, last_active) VALUES (?, ?, ?, 'admin', ?, ?)`,
		login, env("ADMIN_NICKNAME", "관리자"), hashPassword(pw), t, t)
	log.Printf("[admin] 관리자 계정 '%s' 을 만들었습니다.", login)
	return nil
}

var authRoutes = map[string]func(*Ctx) any{
	"POST /api/auth/guest": func(c *Ctx) any {
		if c.user != nil {
			return M{"user": publicUser(c.user)}
		}
		t := nowMs()
		id := c.db.Run(`INSERT INTO users (nickname, role, created_at, last_active) VALUES ('손님', 'guest', ?, ?)`, t, t)
		c.setSession(createSession(c.db, int(id)))
		return M{"user": publicUser(userByID(c.db, int(id)))}
	},

	"GET /api/auth/check-id": func(c *Ctx) any {
		login := strings.ToLower(c.query.Get("login"))
		if !loginRe.MatchString(login) {
			return M{"ok": false, "reason": "영문 소문자·숫자·밑줄 4~20자로 입력해 주세요."}
		}
		taken := c.db.Get("SELECT 1 FROM users WHERE login = ?", login) != nil
		reason := ""
		if taken {
			reason = "이미 쓰고 있는 아이디예요."
		}
		return M{"ok": !taken, "reason": reason}
	},

	"POST /api/auth/signup": func(c *Ctx) any {
		login := strings.ToLower(strings.TrimSpace(strOf(c.body["login"])))
		if !loginRe.MatchString(login) {
			panic(bad("아이디는 영문 소문자·숫자·밑줄 4~20자로 입력해 주세요.", "login"))
		}
		nickname := checkNickname(c.body["nickname"])
		pw := mustPassword(c.body["password"])
		if c.db.Get("SELECT 1 FROM users WHERE login = ?", login) != nil {
			panic(bad("이미 쓰고 있는 아이디예요.", "login"))
		}
		hash := hashPassword(pw)
		t := nowMs()
		var id int
		if c.user != nil && c.user.S("role") == "guest" {
			// 게스트로 학습하던 기록을 그대로 새 계정으로 옮긴다
			id = c.user.I("id")
			c.db.Run(`UPDATE users SET login = ?, nickname = ?, pw_hash = ?, role = 'user', last_active = ? WHERE id = ?`, login, nickname, hash, t, id)
			c.db.Run("DELETE FROM sessions WHERE user_id = ?", id)
		} else {
			id = int(c.db.Run(`INSERT INTO users (login, nickname, pw_hash, role, created_at, last_active) VALUES (?, ?, ?, 'user', ?, ?)`, login, nickname, hash, t, t))
		}
		c.setSession(createSession(c.db, id))
		return M{"user": publicUser(userByID(c.db, id))}
	},

	"POST /api/auth/login": func(c *Ctx) any {
		login := strings.ToLower(strings.TrimSpace(strOf(c.body["login"])))
		pw := strOf(c.body["password"])
		u := c.db.Get("SELECT * FROM users WHERE login = ? AND role != 'guest'", login)
		if u == nil {
			// 없는 아이디도 해시를 계산해서, 응답 시간으로 아이디가 있는지 알 수 없게 한다
			verifyPassword(pw, dummyHash())
			panic(httpErr(401, "아이디 또는 비밀번호가 맞지 않아요."))
		}
		// 잠금은 두 가지:
		//  - (아이디, 접속 IP)마다 5번 틀리면 그 IP에서만 10분 잠금 → 남이 일부러 틀려서 내 계정을 잠그지 못한다
		//  - 아이디 전체로 30번 틀리면(여러 IP에서 나눠 시도) 계정을 10분 잠금 (관리자가 풀 수 있음)
		lockKey := login + "|" + c.ip
		lu := max(int64(u.I("locked_until")), loginLockedUntil(lockKey))
		if lu > nowMs() {
			min := int(math.Ceil(float64(lu-nowMs()) / 60e3))
			panic(httpErr(423, sprintf("로그인을 여러 번 잘못해서 잠겼어요. %d분 뒤에 다시 시도하거나 관리자에게 문의해 주세요.", min)))
		}
		if !verifyPassword(pw, u.S("pw_hash")) {
			loginFailed(lockKey)
			fails := u.I("failed_logins") + 1
			if fails >= accountLockFails {
				c.db.Run("UPDATE users SET failed_logins = 0, locked_until = ? WHERE id = ?", nowMs()+lockMs, u.I("id"))
			} else {
				c.db.Run("UPDATE users SET failed_logins = ? WHERE id = ?", fails, u.I("id"))
			}
			panic(httpErr(401, "아이디 또는 비밀번호가 맞지 않아요."))
		}
		clearLoginLocks(login)
		c.db.Run("UPDATE users SET failed_logins = 0, locked_until = 0, last_active = ? WHERE id = ?", nowMs(), u.I("id"))
		if c.sid != "" {
			c.db.Run("DELETE FROM sessions WHERE token_hash = ?", sha256hex(c.sid))
		}
		c.setSession(createSession(c.db, u.I("id")))
		return M{"user": publicUser(u)}
	},

	"POST /api/auth/logout": func(c *Ctx) any {
		if c.sid != "" {
			c.db.Run("DELETE FROM sessions WHERE token_hash = ?", sha256hex(c.sid))
		}
		c.clearSession()
		return M{"ok": true}
	},

	"POST /api/auth/first-password": func(c *Ctx) any {
		u := c.need()
		if u.I("must_change") == 0 {
			panic(bad("바꿀 필요가 없어요."))
		}
		pw := mustPassword(c.body["password"])
		c.db.Run("UPDATE users SET pw_hash = ?, must_change = 0 WHERE id = ?", hashPassword(pw), u.I("id"))
		nu := u.Copy()
		nu["must_change"] = int64(0)
		return M{"user": publicUser(nu)}
	},

	"GET /api/me": func(c *Ctx) any { return M{"user": publicUser(c.user)} },

	"PATCH /api/me/settings": func(c *Ctx) any {
		u := c.need()
		b := c.body
		cols := []string{}
		vals := []any{}
		set := func(k string, v any) { cols = append(cols, k+" = ?"); vals = append(vals, v) }
		oneOf := func(key, col, msg string, opts ...string) {
			v, has := b[key]
			if !has {
				return
			}
			s, _ := v.(string)
			if !containsStr(opts, s) {
				panic(bad(msg))
			}
			set(col, s)
		}
		oneOf("goal", "goal", "목표 값이 올바르지 않아요.", "light", "normal", "hard")
		oneOf("furigana", "furigana", "후리가나 값이 올바르지 않아요.", "all", "hide_learned")
		if v, has := b["autoplay"]; has {
			set("autoplay", truthy(v))
		}
		if v, has := b["writing"]; has {
			set("writing", truthy(v))
		}
		if v, has := b["dailySets"]; has {
			n, ok := numInt(v)
			if !ok || n < 0 || n > 4 {
				panic(bad("하루 세트 수가 올바르지 않아요."))
			}
			set("daily_sets", n)
		}
		if v, has := b["wordDaily"]; has {
			n, ok := numInt(v)
			if !ok || n < 1 || n > 20 {
				panic(bad("하루 단어 수는 1~20개 사이로 정해 주세요."))
			}
			set("word_daily", n)
		}
		oneOf("onKana", "on_kana", "음독 표기 값이 올바르지 않아요.", "kata", "hira")
		if v, has := b["tz"]; has {
			s, _ := v.(string)
			if !validTz(s) {
				panic(bad("시간대가 올바르지 않아요."))
			}
			set("tz", s)
		}
		if v, has := b["nickname"]; has {
			set("nickname", checkNickname(v))
		}
		if len(cols) > 0 {
			c.db.Run("UPDATE users SET "+strings.Join(cols, ", ")+" WHERE id = ?", append(vals, u.I("id"))...)
		}
		return M{"user": publicUser(userByID(c.db, u.I("id")))}
	},

	"PATCH /api/me/password": func(c *Ctx) any {
		u := c.member()
		if !verifyPassword(strOf(c.body["current"]), u.S("pw_hash")) {
			panic(bad("현재 비밀번호가 맞지 않아요.", "current"))
		}
		pw := mustPassword(c.body["password"])
		c.db.Tx(func() {
			c.db.Run("UPDATE users SET pw_hash = ?, must_change = 0 WHERE id = ?", hashPassword(pw), u.I("id"))
			c.db.Run("DELETE FROM sessions WHERE user_id = ? AND token_hash != ?", u.I("id"), sha256hex(c.sid))
		})
		return M{"ok": true}
	},

	"DELETE /api/me": func(c *Ctx) any {
		u := c.need()
		if u.S("role") == "admin" {
			panic(bad("관리자 계정은 탈퇴할 수 없어요."))
		}
		if u.S("role") != "guest" && !verifyPassword(strOf(c.body["password"]), u.S("pw_hash")) {
			panic(bad("비밀번호가 맞지 않아요.", "password"))
		}
		c.db.Run("DELETE FROM users WHERE id = ?", u.I("id"))
		c.clearSession()
		return M{"ok": true}
	},
}
