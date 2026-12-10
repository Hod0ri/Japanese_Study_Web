package main

// 날짜(사용자 시간대), 시드 난수, 비밀번호 해시, 오류 응답
import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata" // 컨테이너에 시간대 데이터가 없어도 동작하게
)

// DEV_TIME_OFFSET_DAYS: 테스트용 시계 이동 (운영에서는 비워 둔다)
var timeOffset = func() int64 {
	v, _ := strconv.ParseFloat(os.Getenv("DEV_TIME_OFFSET_DAYS"), 64)
	return int64(v * 864e5)
}()

// nowMs: 밀리초 (JS Date.now()와 같은 단위 — DB에 이 단위로 저장되어 있다)
func nowMs() int64 { return time.Now().UnixMilli() + timeOffset }

var (
	locMu    sync.Mutex
	locCache = map[string]*time.Location{}
)

func loadLoc(tz string) (*time.Location, error) {
	locMu.Lock()
	defer locMu.Unlock()
	if l, ok := locCache[tz]; ok {
		return l, nil
	}
	l, err := time.LoadLocation(tz)
	if err != nil {
		return nil, err
	}
	locCache[tz] = l
	return l, nil
}

func validTz(tz string) bool {
	if tz == "" || tz == "Local" {
		return false
	}
	_, err := loadLoc(tz)
	return err == nil
}

// todayAt: 사용자 시간대 기준 'YYYY-MM-DD'
func todayAt(tz string, ms int64) string {
	l, err := loadLoc(tz)
	if err != nil {
		l = time.UTC
	}
	return time.UnixMilli(ms).In(l).Format("2006-01-02")
}
func today(tz string) string { return todayAt(tz, nowMs()) }

func parseDay(d string) time.Time {
	t, _ := time.Parse("2006-01-02", d)
	return t
}
func addDays(d string, n int) string { return parseDay(d).AddDate(0, 0, n).Format("2006-01-02") }
func diffDays(a, b string) int {
	return int(math.Round(parseDay(a).Sub(parseDay(b)).Hours() / 24))
}

// weekday: 0=월 … 6=일
func weekday(d string) int      { return (int(parseDay(d).Weekday()) + 6) % 7 }
func weekStart(d string) string { return addDays(d, -weekday(d)) }

// ---------- 시드 난수 (JS 버전과 같은 수열) ----------
type Rng func() float64

func imul(a, b int32) int32 { return int32(uint32(a) * uint32(b)) }

func seededRng(seed string) Rng {
	units := utf16Units(seed)
	h := int32(1779033703) ^ int32(len(units))
	for _, c := range units {
		h = imul(h^int32(c), -862048943) // 3432918353
		h = int32(uint32(h)<<13 | uint32(h)>>19)
	}
	a := int32(uint32(h))
	return func() float64 {
		a = a + 0x6d2b79f5
		t := imul(a^int32(uint32(a)>>15), 1|a)
		t = (t + imul(t^int32(uint32(t)>>7), 61|t)) ^ t
		return float64(uint32(t^int32(uint32(t)>>14))) / 4294967296
	}
}

func utf16Units(s string) []uint16 {
	out := []uint16{}
	for _, r := range s {
		if r >= 0x10000 {
			r -= 0x10000
			out = append(out, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
		} else {
			out = append(out, uint16(r))
		}
	}
	return out
}

func shuffle[T any](arr []T, rng Rng) []T {
	a := append([]T(nil), arr...)
	for i := len(a) - 1; i > 0; i-- {
		j := int(math.Floor(rng() * float64(i+1)))
		a[i], a[j] = a[j], a[i]
	}
	return a
}

// ---------- 비밀번호 (Node crypto.scrypt 와 같은 형식: scrypt$salt$hash, N=16384 r=8 p=1, 64바이트) ----------
func hashPassword(pw string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	h := scryptKey([]byte(pw), salt, 16384, 8, 1, 64)
	return "scrypt$" + base64.StdEncoding.EncodeToString(salt) + "$" + base64.StdEncoding.EncodeToString(h)
}

func verifyPassword(pw, stored string) bool {
	if !strings.HasPrefix(stored, "scrypt$") {
		return false
	}
	p := strings.Split(stored, "$")
	if len(p) != 3 {
		return false
	}
	salt, err1 := base64.StdEncoding.DecodeString(p[1])
	want, err2 := base64.StdEncoding.DecodeString(p[2])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	got := scryptKey([]byte(pw), salt, 16384, 8, 1, len(want))
	return subtle.ConstantTimeCompare(want, got) == 1
}

func tempPassword() string {
	const abc = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	rand.Read(b)
	s := make([]byte, 8)
	for i := 0; i < 8; i++ {
		s[i] = abc[int(b[i])%len(abc)]
	}
	return string(s[:4]) + "-" + string(s[4:]) + strconv.Itoa(int(b[0])%10)
}

func sha256hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func newToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// ---------- HTTP 오류 ----------
type HttpError struct {
	Status int
	Msg    string
	Code   string
}

func (e *HttpError) Error() string { return e.Msg }
func httpErr(status int, msg string, code ...string) *HttpError {
	e := &HttpError{Status: status, Msg: msg}
	if len(code) > 0 {
		e.Code = code[0]
	}
	return e
}
func bad(msg string, code ...string) *HttpError { return httpErr(400, msg, code...) }

func itoa(n int) string                 { return strconv.Itoa(n) }
func sprintf(f string, a ...any) string { return fmt.Sprintf(f, a...) }
