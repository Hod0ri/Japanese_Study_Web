"""보안 점검: 실행 중인 서버에 공격자처럼 요청을 보내 본다.

사용: python3 tools/security_check.py [http://localhost:8080]
  - 서버는 COOKIE_SECURE=false, ADMIN_ID=secadmin, ADMIN_PASSWORD=secadmin123 으로 띄운다
  - 계정을 여러 개 만들고 로그인 잠금을 걸어 보므로, 운영 서버에는 돌리지 않는다
결과: 항목마다 OK / FAIL, 하나라도 FAIL 이면 종료 코드 1
"""
import json
import re
import socket
import statistics
import sys
import time
import urllib.parse
import uuid

import requests

BASE = (sys.argv[1] if len(sys.argv) > 1 else "http://localhost:8080").rstrip("/")
H = {"x-requested-with": "kanji", "content-type": "application/json"}
fails = []
_ip = [0]


def fip():
    """요청마다 다른 IP 처럼 보이게 (점검 스크립트가 비율 제한에 걸리지 않게; 서버는 내부망에서 온 X-Forwarded-For 만 믿는다)"""
    _ip[0] += 1
    return f"198.51.{_ip[0] // 250 % 250}.{_ip[0] % 250 + 1}"


def hx():
    return {**H, "X-Forwarded-For": fip()}


def check(name, ok, detail=""):
    print(("OK   " if ok else "FAIL ") + name + (f"  ({detail})" if detail and not ok else ""))
    if not ok:
        fails.append(name)


def sess():
    s = requests.Session()
    s.headers.update(hx())
    return s


def signup(login, pw="testpass123", nick="닉"):
    s = sess()
    r = s.post(BASE + "/api/auth/signup", json={"login": login, "nickname": nick, "password": pw})
    assert r.ok, r.text
    return s


def uid():
    return "u" + uuid.uuid4().hex[:10]


def raw(req):
    """정리되지 않은 경로를 그대로 보낸다 (requests 는 ../ 를 정리해 버린다)"""
    u = urllib.parse.urlparse(BASE)
    with socket.create_connection((u.hostname, u.port or 80), timeout=5) as c:
        c.sendall(req.encode())
        data = b""
        while True:
            b = c.recv(65536)
            if not b:
                break
            data += b
    return data.decode("latin-1")


# ---------------- 보안 헤더 ----------------
r = requests.get(BASE + "/")
h = r.headers
check("헤더: X-Content-Type-Options nosniff", h.get("X-Content-Type-Options") == "nosniff")
check("헤더: X-Frame-Options DENY", h.get("X-Frame-Options") == "DENY")
check("헤더: Referrer-Policy", bool(h.get("Referrer-Policy")))
csp = h.get("Content-Security-Policy", "")
check("헤더: Content-Security-Policy 있음", bool(csp), "없음")
check("CSP: script-src 에 unsafe-inline/eval 없음", "script-src" in csp and "unsafe" not in csp.split("script-src", 1)[1].split(";")[0], csp)
check("CSP: frame-ancestors 'none'", "frame-ancestors 'none'" in csp)
check("헤더: Permissions-Policy", bool(h.get("Permissions-Policy")))
check("서버 종류를 드러내지 않음", "Server" not in h or "go" not in h.get("Server", "").lower())
api = requests.get(BASE + "/api/me")
check("API 응답 Cache-Control no-store", api.headers.get("Cache-Control") == "no-store")
check("CORS 허용 헤더 없음", "Access-Control-Allow-Origin" not in requests.get(BASE + "/api/content", headers={"Origin": "https://evil.example"}).headers)

# ---------------- CSRF ----------------
s = sess()
r = requests.post(BASE + "/api/auth/guest")  # x-requested-with 없음
check("CSRF: 헤더 없는 POST 거부(403)", r.status_code == 403, r.status_code)
r = requests.post(BASE + "/api/auth/guest", headers={"content-type": "text/plain", "x-requested-with": "evil"})
check("CSRF: 다른 값의 헤더 거부", r.status_code == 403, r.status_code)

# ---------------- 쿠키 ----------------
login = uid()
s = sess()
r = s.post(BASE + "/api/auth/signup", json={"login": login, "nickname": "닉", "password": "testpass123"})
ck = r.headers.get("Set-Cookie", "")
check("쿠키: HttpOnly", "HttpOnly" in ck, ck)
check("쿠키: SameSite=Lax", "SameSite=Lax" in ck, ck)
tok = s.cookies.get("sid")
check("세션 토큰 길이(32바이트 이상)", tok and len(tok) >= 43, tok)

# 로그인하면 새 세션 (세션 고정 방지), 로그아웃하면 옛 토큰 무효
old = tok
r = requests.post(BASE + "/api/auth/login", headers=hx(), cookies={"sid": old}, json={"login": login, "password": "testpass123"})
check("세션 고정: 로그인 때 새 토큰", r.ok and r.cookies.get("sid") not in (None, old))
check("세션 고정: 이전 토큰은 무효", requests.get(BASE + "/api/me", cookies={"sid": old}).json().get("user") is None)
new = r.cookies.get("sid")
requests.post(BASE + "/api/auth/logout", headers=hx(), cookies={"sid": new})
check("로그아웃: 토큰 무효", requests.get(BASE + "/api/me", cookies={"sid": new}).json().get("user") is None)
check("가짜 토큰은 로그인 아님", requests.get(BASE + "/api/me", cookies={"sid": "A" * 43}).json().get("user") is None)

# ---------------- 로그인 ----------------
victim = uid()
signup(victim)
attacker = {**H, "X-Forwarded-For": "198.18.0.1"}
codes = [requests.post(BASE + "/api/auth/login", headers=attacker, json={"login": victim, "password": "wrong" + str(i)}).status_code for i in range(6)]
check("로그인 잠금: 같은 IP에서 5번 틀리면 423", codes[5] == 423, codes)
r = requests.post(BASE + "/api/auth/login", headers=attacker, json={"login": victim, "password": "testpass123"})
check("로그인 잠금: 그 IP에서는 맞는 비밀번호도 잠김", r.status_code == 423, r.status_code)
r = sess().post(BASE + "/api/auth/login", json={"login": victim, "password": "testpass123"})
check("로그인 잠금: 남이 틀려도 내 IP에서는 로그인됨", r.status_code == 200, r.status_code)
r1 = sess().post(BASE + "/api/auth/login", json={"login": uid(), "password": "x"})
r2 = sess().post(BASE + "/api/auth/login", json={"login": login, "password": "wrongpass1"})
check("없는 아이디·틀린 비밀번호 같은 문구", r1.status_code == r2.status_code == 401 and r1.json()["error"] == r2.json()["error"])


# 응답 시간으로 아이디가 있는지 알 수 없어야 한다 (없는 아이디도 해시 계산)
def t(lg):
    a = time.perf_counter()
    sess().post(BASE + "/api/auth/login", json={"login": lg, "password": "nopenope1"})
    return time.perf_counter() - a


exist = uid()
signup(exist)
# 시간 재기는 잠금에 걸리지 않게 4번만
te = statistics.median([t(exist) for _ in range(4)])
tn = statistics.median([t(uid()) for _ in range(4)])
check("로그인 응답 시간으로 아이디 존재를 알 수 없음", tn > te * 0.5, f"있는 아이디 {te * 1000:.0f}ms, 없는 아이디 {tn * 1000:.0f}ms")

# 비밀번호 규칙
for pw, why in [("short1", "짧음"), ("abcdefghij", "숫자 없음"), ("a1" * 40, "72자 초과")]:
    r = sess().post(BASE + "/api/auth/signup", json={"login": uid(), "nickname": "n", "password": pw})
    check(f"비밀번호 규칙: {why} 거부", r.status_code == 400, r.status_code)
for lg in ["ab", "Admin!", "a" * 21, "가나다라", "x' OR '1'='1"]:
    r = sess().post(BASE + "/api/auth/signup", json={"login": lg, "nickname": "n", "password": "testpass123"})
    check(f"아이디 규칙: {lg[:12]!r} 거부", r.status_code == 400, r.status_code)
r = sess().post(BASE + "/api/auth/signup", json={"login": uid(), "nickname": "x" * 21, "password": "testpass123"})
check("닉네임 21자 거부", r.status_code == 400)
r = sess().post(BASE + "/api/auth/signup", json={"login": uid(), "nickname": "   ", "password": "testpass123"})
check("빈 닉네임 거부", r.status_code == 400)

# ---------------- 권한 (다른 사람 것 / 관리자) ----------------
a = signup(uid())
b = signup(uid())
g = sess()
g.post(BASE + "/api/auth/guest")
ex = a.post(BASE + "/api/exam/mock/start", json={"scope": "all", "count": 10})
# 배운 한자가 없으면 모의 시험을 못 만든다 → 세트를 진행해 한자를 배운다
if not ex.ok:
    t0 = a.get(BASE + "/api/today").json()
    res = [{"kanji": q["kanji"], "card": q["card"], "ok": True} for q in t0["lessonQuiz"]]
    a.post(BASE + "/api/today/step", json={"step": "lesson", "results": res})
    ex = a.post(BASE + "/api/exam/mock/start", json={"scope": "all", "count": 10})
eid = ex.json().get("id")
check("모의 시험 만들기 (권한 점검 준비)", bool(eid), ex.text[:100])
if eid:
    v = a.get(f"{BASE}/api/exam/{eid}").json()
    check("응시 중 시험지에 정답 없음", all("answer" not in it for it in v["items"]))
    check("다른 사람 시험 보기 404", b.get(f"{BASE}/api/exam/{eid}").status_code == 404)
    check("다른 사람 시험 답 저장 404", b.put(f"{BASE}/api/exam/{eid}/answers", json={"answers": {"1": 0}}).status_code == 404)
    check("다른 사람 시험 제출 404", b.post(f"{BASE}/api/exam/{eid}/submit", json={}).status_code == 404)
    check("손님도 다른 사람 시험 404", g.get(f"{BASE}/api/exam/{eid}").status_code == 404)
    check("로그인 없이 시험 401", requests.get(f"{BASE}/api/exam/{eid}").status_code == 401)
    # 이상한 답: 범위 밖 번호·보기, 문자열, 아주 큰 수
    r = a.put(f"{BASE}/api/exam/{eid}/answers", json={"answers": {"0": 1, "999": 1, "1": 9, "2": "x", "3": 1e308, "__proto__": 1, "4": 2}})
    check("답 저장: 이상한 값은 버림", r.ok and r.json().get("saved") == 1, r.text[:100])
for path in ["/api/admin/users", "/api/admin/stats", "/api/admin/content"]:
    check(f"일반 회원 {path} 403", a.get(BASE + path).status_code == 403)
    check(f"손님 {path} 403", g.get(BASE + path).status_code == 403)
    check(f"비로그인 {path} 401", requests.get(BASE + path).status_code == 401)
check("일반 회원 비밀번호 초기화 403", a.post(BASE + "/api/admin/users/1/reset-password").status_code == 403)
check("일반 회원 콘텐츠 다시 읽기 403", a.post(BASE + "/api/admin/content/reload").status_code == 403)
check("손님은 주간 시험 시작 불가", g.post(BASE + "/api/exam/weekly/start").status_code == 403)
check("손님은 비밀번호 변경 불가", g.patch(BASE + "/api/me/password", json={"current": "", "password": "testpass123"}).status_code == 403)

# 관리자: 검색에 SQL 넣어 보기
adm = sess()
r = adm.post(BASE + "/api/auth/login", json={"login": "secadmin", "password": "secadmin123"})
if r.ok and not r.json()["user"]["mustChange"]:
    for q in ["' OR '1'='1", "%", "_", "\\", "'; DROP TABLE users;--"]:
        r = adm.get(BASE + "/api/admin/users", params={"q": q})
        check(f"관리자 검색 SQL 주입 {q[:14]!r}", r.ok and (q in ("%", "_") or r.json()["total"] == 0), r.text[:80])
    check("관리자 검색 뒤에도 회원 표 멀쩡함", adm.get(BASE + "/api/admin/stats").json()["members"] > 0)
    r = adm.get(BASE + "/api/admin/users", params={"page": "-5"})
    check("관리자 목록 음수 페이지", r.ok)
else:
    check("관리자 로그인 (ADMIN_ID=secadmin ADMIN_PASSWORD=secadmin123 으로 서버를 띄워야 함)", False, r.text[:80])

# ---------------- 입력 ----------------
r = a.post(BASE + "/api/today/step", data="{" * 10, headers=hx())
check("깨진 JSON 400", r.status_code == 400, r.status_code)
r = a.post(BASE + "/api/today/step", data="x" * (300 * 1024), headers=hx())
check("너무 큰 본문 413", r.status_code == 413, r.status_code)
r = a.post(BASE + "/api/today/step", json=[1, 2, 3])
check("JSON 배열 본문도 500 아님", r.status_code < 500, r.status_code)
r = a.post(BASE + "/api/today/step", json={"step": "review", "results": [{"kanji": "1 OR 1=1", "ok": True}]})
check("결과에 이상한 한자 id 400", r.status_code == 400, r.status_code)
r = a.post(BASE + "/api/today/step", json={"step": "review", "results": "x"})
check("결과가 배열이 아니어도 500 아님", r.status_code < 500, r.status_code)
r = a.patch(BASE + "/api/me/settings", json={"tz": "../../etc/passwd"})
check("시간대에 경로 넣기 거부", r.status_code == 400, r.status_code)
r = a.patch(BASE + "/api/me/settings", json={"tz": "Local"})
check("시간대 'Local' 거부", r.status_code == 400, r.status_code)
r = a.patch(BASE + "/api/me/settings", json={"wordDaily": 1e9})
check("하루 단어 수 범위 밖 거부", r.status_code == 400)
r = a.patch(BASE + "/api/me/settings", json={"nickname": "<img src=x>"})
check("닉네임 HTML 은 글자 그대로 저장(화면에서 이스케이프)", r.ok and r.json()["user"]["nickname"].startswith("<img"))
r = a.get(BASE + "/api/exam/99999999999999999999999")
check("아주 큰 시험 번호 404", r.status_code == 404, r.status_code)
r = a.get(BASE + "/api/exam/%2e%2e%2fadmin")
check("시험 번호에 경로 넣기 404", r.status_code == 404, r.status_code)
for m in ["PUT", "DELETE", "PATCH"]:
    r = requests.request(m, BASE + "/", headers=hx())
    check(f"정적 파일 {m} 거부", r.status_code in (404, 405), r.status_code)

# ---------------- 경로 탐색 (정적 파일) ----------------
for p in ["/../backend/server.go", "/..%2f..%2fetc%2fpasswd", "/strokes/..%2f..%2f..%2fetc%2fpasswd", "/%2e%2e/%2e%2e/etc/passwd", "/strokes/../../go.mod", "/index.html%00.js"]:
    resp = raw(f"GET {p} HTTP/1.1\r\nHost: x\r\nConnection: close\r\n\r\n")
    status = resp.split(" ", 2)[1] if resp else "?"
    body = resp.split("\r\n\r\n", 1)[-1]
    leaked = "root:" in body or "package main" in body or "module kanji" in body
    check(f"경로 탐색 {p}", not leaked and status in ("200", "301", "400", "403", "404"), status)
r = requests.get(BASE + "/.env")
check("/.env 없음", ".env" not in r.text or "<!doctype html" in r.text.lower())

# ---------------- 비율 제한 ----------------
codes = [requests.post(BASE + "/api/auth/login", headers={**H, "X-Forwarded-For": "203.0.113.9"}, json={"login": uid(), "password": "x"}).status_code for _ in range(35)]
check("인증 요청 1분 30회 제한(429)", 429 in codes, codes[-5:])
codes = [requests.get(BASE + "/api/auth/check-id", params={"login": uid()}, headers={"X-Forwarded-For": "203.0.113.10"}).status_code for _ in range(130)]
check("아이디 확인도 제한(아이디 목록 긁어 가기 방지)", 429 in codes, codes[-3:])

# 바깥(공인 IP)에서 꾸민 X-Forwarded-For 는 믿지 않는다 → 서버 코드의 clientIP 단위 테스트로 확인 (go test)

# ---------------- 무거운 요청 ----------------
c = signup(uid())
a0 = time.perf_counter()
c.get(BASE + "/api/today")
t_today = time.perf_counter() - a0
check("오늘의 세트 응답 1초 이내", t_today < 1, f"{t_today:.2f}s")

print()
print(f"실패 {len(fails)}개" if fails else "모두 통과")
sys.exit(1 if fails else 0)
