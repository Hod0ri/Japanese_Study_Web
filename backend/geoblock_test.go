package main

import (
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

const sampleDelegated = `2|apnic|20261209|5|19830613|20261208|+1000
apnic|*|ipv4|*|3|summary
apnic|CN|ipv4|1.0.1.0|256|20110414|allocated
apnic|CN|ipv4|1.0.2.0|512|20110414|allocated
apnic|CN|ipv4|36.0.0.0|768|20100406|allocated
apnic|KR|ipv4|1.11.0.0|65536|20100126|allocated
apnic|JP|ipv4|1.0.16.0|4096|20110412|allocated
apnic|HK|ipv4|1.32.0.0|1024|20100811|allocated
apnic|CN|ipv6|2001:250::|35|20000426|allocated
apnic|KR|ipv6|2001:220::|35|19990901|allocated
apnic|CN|ipv4|9.9.9.0|256|20200101|available
`

func TestGeoblockParse(t *testing.T) {
	tab, err := parseDelegated(strings.NewReader(sampleDelegated), map[string]bool{"CN": true})
	if err != nil {
		t.Fatal(err)
	}
	if len(tab.v4) != 2 { // 1.0.1.0~1.0.3.255 은 하나로 합쳐진다
		t.Fatalf("v4 구간 %d개: %v", len(tab.v4), tab.v4)
	}
	cases := map[string]bool{
		"1.0.1.0": true, "1.0.2.200": true, "1.0.3.255": true, "1.0.4.0": false, "1.0.0.255": false,
		"36.0.2.255": true, "36.0.3.0": false,
		"1.11.5.5": false, "1.0.16.1": false, "1.32.0.1": false, // KR · JP · HK
		"9.9.9.9":     false, // available 은 배정 전
		"2001:250::1": true, "2001:250:1fff:ffff::1": true, "2001:250:2000::1": false, "2001:220::1": false,
		"::ffff:1.0.1.5": true,
	}
	for ip, want := range cases {
		if got := tab.has(netip.MustParseAddr(ip)); got != want {
			t.Errorf("%s: %v, 기대 %v", ip, got, want)
		}
	}
	if _, err := parseDelegated(strings.NewReader(sampleDelegated), map[string]bool{"XX": true}); err == nil {
		t.Error("대역이 없는 나라는 오류여야 한다")
	}
}

func TestGeoblockHandler(t *testing.T) {
	tab, _ := parseDelegated(strings.NewReader(sampleDelegated), map[string]bool{"CN": true})
	geoTab.Store(tab)
	defer geoTab.Store(nil)
	try := func(remote, xff, path string) int {
		r := httptest.NewRequest("GET", path, nil)
		r.RemoteAddr = remote
		if xff != "" {
			r.Header.Set("X-Forwarded-For", xff)
		}
		w := httptest.NewRecorder()
		handler(w, r)
		return w.Code
	}
	if c := try("172.18.0.2:5000", "1.0.1.9", "/api/me"); c != 403 { // Caddy 뒤의 중국 IP
		t.Errorf("중국 IP: %d", c)
	}
	if c := try("1.0.1.9:5000", "", "/"); c != 403 { // 바로 들어온 중국 IP
		t.Errorf("중국 IP 직접: %d", c)
	}
	if c := try("1.0.1.9:5000", "1.11.0.1", "/api/me"); c != 403 { // 인터넷에서 온 XFF 는 믿지 않는다
		t.Errorf("XFF 위조: %d", c)
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "1.0.1.9:5000"
	w := httptest.NewRecorder()
	handler(w, r)
	if b := w.Body.String(); !strings.Contains(b, "mailto:minthod0ri@gmail.com") || !strings.Contains(b, "<code>1.0.1.9</code>") || !strings.Contains(w.Header().Get("Content-Type"), "text/html") {
		t.Errorf("안내 페이지가 이상하다: %.200s", b)
	}
	r = httptest.NewRequest("GET", "/api/me", nil)
	r.RemoteAddr = "1.0.1.9:5000"
	w = httptest.NewRecorder()
	handler(w, r)
	if !strings.Contains(w.Body.String(), "geo_blocked") {
		t.Errorf("API 응답: %s", w.Body.String())
	}
	if c := try("172.18.0.2:5000", "1.0.1.9", "/healthz"); c != 200 {
		t.Errorf("healthz: %d", c)
	}
	if c := try("127.0.0.1:5000", "", "/healthz"); c != 200 {
		t.Errorf("내부: %d", c)
	}
}
