package main

// 요청 본문(JSON) 값을 다루는 도우미: 예전 JS 서버의 Number()·!! 와 같게 해석한다
import (
	"math"
	"strconv"
	"strings"
)

// num: JS Number(v). 값이 없으면 NaN
func num(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case bool:
		if x {
			return 1
		}
		return 0
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return 0
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return math.NaN()
		}
		return f
	}
	return math.NaN()
}

func isInt(f float64) bool { return !math.IsNaN(f) && !math.IsInf(f, 0) && f == math.Trunc(f) }

// numInt: 정수가 아니면 ok=false
func numInt(v any) (int, bool) {
	f := num(v)
	if !isInt(f) {
		return 0, false
	}
	return int(f), true
}

// truthy: JS !!v
func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case float64:
		return x != 0 && !math.IsNaN(x)
	case string:
		return x != ""
	}
	return true
}

// strOf: JS String(v || ”)
func strOf(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return ""
	case float64:
		if x == 0 || math.IsNaN(x) {
			return ""
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return ""
}

func arr(v any) []any {
	if a, ok := v.([]any); ok {
		return a
	}
	return nil
}

func obj(v any) M {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return M{}
}

func firstN[T any](a []T, n int) []T {
	if len(a) > n {
		return a[:n]
	}
	return a
}

// Result: 퀴즈 결과 한 줄 (한자 또는 단어)
type Result struct {
	ID   int
	Card string
	Ok   bool
}

// parseResults: [{kanji|word, card, ok}] — 숫자로 읽을 수 없는 id 는 valid=false
func parseResult(v any, idKey string) (Result, bool) {
	m := obj(v)
	id, ok := numInt(m[idKey])
	card, _ := m["card"].(string)
	return Result{ID: id, Card: card, Ok: truthy(m["ok"])}, ok
}
