package main

import (
	"encoding/hex"
	"net/http"
	"testing"
)

// X-Forwarded-For 는 내부망(프록시)에서 온 요청에서만 믿는다
func TestClientIP(t *testing.T) {
	cases := []struct{ remote, xff, want string }{
		{"203.0.113.5:1234", "", "203.0.113.5"},
		{"203.0.113.5:1234", "1.2.3.4", "203.0.113.5"},              // 인터넷에서 꾸민 헤더는 무시
		{"172.18.0.3:5555", "198.51.100.7", "198.51.100.7"},         // Caddy(도커 내부망) 뒤
		{"127.0.0.1:5555", "9.9.9.9, 198.51.100.8", "198.51.100.8"}, // 프록시가 덧붙인 마지막 값
		{"172.18.0.3:5555", "not-an-ip", "172.18.0.3"},
	}
	for _, c := range cases {
		r := &http.Request{RemoteAddr: c.remote, Header: http.Header{}}
		if c.xff != "" {
			r.Header.Set("X-Forwarded-For", c.xff)
		}
		if got := clientIP(r); got != c.want {
			t.Errorf("clientIP(%s, %q) = %s, want %s", c.remote, c.xff, got, c.want)
		}
	}
}

// RFC 7914 의 scrypt 시험 값
func TestScryptVector(t *testing.T) {
	got := hex.EncodeToString(scryptKey([]byte("password"), []byte("NaCl"), 1024, 8, 16, 64))
	want := "fdbabe1c9d3472007856e7190d01e9fe7c6ad7cbc8237830e77376634b3731622eaf30d92e22a3886ff109279d9830dac727afb94a83ee6d8360cbdfa2cc0640"
	if got != want {
		t.Fatalf("scrypt = %s", got)
	}
}

func TestPasswordHash(t *testing.T) {
	h := hashPassword("testpass123")
	if !verifyPassword("testpass123", h) || verifyPassword("testpass124", h) || verifyPassword("testpass123", "plain") {
		t.Fatal("verifyPassword")
	}
}
