"""헤드리스 크롬으로 주요 화면을 실제로 눌러 보고 스크린샷을 남긴다. (개발용)"""
import os
import subprocess
import sys
import time

from playwright.sync_api import sync_playwright

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = "/tmp/ui"
os.makedirs(OUT, exist_ok=True)
PORT = 8130
DB = "/tmp/ui/k.db"
for f in (DB, DB + "-wal", DB + "-shm"):
    if os.path.exists(f):
        os.remove(f)


# 오늘 이후 가장 가까운 목요일(서울 시간)을 0일째로 잡는다: 2일째가 토요일(주간 시험 열림)
import datetime as _dt
BASE = (3 - (_dt.datetime.utcnow() + _dt.timedelta(hours=9)).weekday()) % 7


def server(offset):
    env = dict(os.environ, WEB_DIR=os.path.join(ROOT, "frontend", "dist"), CONTENT_DIR=os.path.join(ROOT, "backend", "content"), PORT=str(PORT), DB_FILE=DB, COOKIE_SECURE="false", ADMIN_ID="admin",
               ADMIN_PASSWORD="admin1234", DEV_TIME_OFFSET_DAYS=str(offset + BASE))
    p = subprocess.Popen([os.path.join(ROOT, "backend", "kanji")], cwd=ROOT, env=env,
                         stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    time.sleep(1.2)
    return p


errors = []


def attach(page, label):
    page.on("console", lambda m: m.type == "error" and errors.append(f"[{label}] console: {m.text}"))
    page.on("pageerror", lambda e: errors.append(f"[{label}] pageerror: {e}"))


def shot(page, name):
    page.wait_for_timeout(500)
    page.screenshot(path=f"{OUT}/{name}.png", full_page=True)


def do_set(page, name_prefix=None):
    page.goto(f"http://localhost:{PORT}/#/set")
    page.wait_for_timeout(800)
    for _ in range(80):
        if page.locator("text=오늘의 세트 완료").count() and page.locator("h1:has-text('오늘의 세트 완료')").count():
            break
        if page.locator("button.choice:not([disabled])").count():
            page.locator("button.choice").first.click()
            page.locator(".feedback .btn:not(.ghost)").click()
            continue
        btn = page.locator("button:has-text('다음 한자'), button:has-text('확인 퀴즈 풀기'), button:has-text('오늘의 세트 완료')")
        if btn.count():
            if name_prefix and page.locator(".kcard").count() and not os.path.exists(f"{OUT}/{name_prefix}-card.png"):
                shot(page, f"{name_prefix}-card")
            btn.first.click()
            page.wait_for_timeout(300)
            continue
        page.wait_for_timeout(300)


with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path="/usr/bin/google-chrome", args=["--no-sandbox"])
    # ---- 1일차: 손님 → 세트 → 가입 (모바일)
    s = server(0)
    try:
        m = browser.new_context(viewport={"width": 390, "height": 844}, device_scale_factor=1, locale="ko-KR")
        page = m.new_page()
        attach(page, "mobile")
        page.goto(f"http://localhost:{PORT}/")
        page.wait_for_selector("text=로그인 없이 시작하기")
        shot(page, "m01-login")
        page.click("text=로그인 없이 시작하기")
        page.wait_for_selector("text=오늘의 한 세트")
        # 이 점검은 보기 버튼으로만 답하므로 복습 쓰기 문제를 끈다 (쓰기는 별도 점검)
        page.evaluate("fetch('/api/me/settings',{method:'PATCH',headers:{'content-type':'application/json','x-requested-with':'kanji'},body:JSON.stringify({writing:false})})")
        shot(page, "m02-home-day1")
        do_set(page, "m03")
        shot(page, "m04-done")
        page.goto(f"http://localhost:{PORT}/#/login")
        page.wait_for_selector("text=가입하고 시작하기")
        page.fill("input[autocomplete=username]", "hanako01")
        page.fill("input[autocomplete=nickname]", "하나코")
        page.locator("input[autocomplete=new-password]").nth(0).fill("abcd1234")
        page.locator("input[autocomplete=new-password]").nth(1).fill("abcd1234")
        page.wait_for_timeout(600)
        shot(page, "m05-signup")
        page.click("button:has-text('가입하고 시작하기')")
        page.wait_for_selector("text=오늘의 한 세트")
        page.context.storage_state(path="/tmp/ui/state.json")
    finally:
        s.terminate()
    # ---- 2, 3일차 (복습 생김), 3일차는 토요일
    for off in (1, 2):
        s = server(off)
        try:
            ctx = browser.new_context(viewport={"width": 390, "height": 844}, storage_state="/tmp/ui/state.json", locale="ko-KR")
            page = ctx.new_page()
            attach(page, f"mobile-d{off}")
            page.goto(f"http://localhost:{PORT}/")
            page.wait_for_selector("text=오늘의 한 세트")
            if off == 2:
                shot(page, "m06-home-sat")
                page.goto(f"http://localhost:{PORT}/#/set")
                page.wait_for_selector("button.choice")
                shot(page, "m07-review")
                page.locator("button.choice").nth(1).click()
                shot(page, "m08-review-feedback")
            do_set(page)
            ctx.storage_state(path="/tmp/ui/state.json")
            if off == 2:
                page.goto(f"http://localhost:{PORT}/#/exam")
                page.wait_for_selector("text=모의 주간 시험")
                shot(page, "m09-exam-hub")
                page.click("button:has-text('응시하기')")
                page.wait_for_selector(".paper")
                page.locator(".bub").nth(0).click()
                page.locator(".bub").nth(5).click()
                shot(page, "m10-paper")
                page.on("dialog", lambda d: d.accept())
                page.click("header.exam-bar button:has-text('제출')")
                page.wait_for_selector(".grade-stamp")
                shot(page, "m11-result")
                page.goto(f"http://localhost:{PORT}/#/path")
                page.wait_for_selector("text=학습 경로")
                shot(page, "m12-path")
                page.goto(f"http://localhost:{PORT}/#/records")
                page.wait_for_selector("text=학습 달력")
                shot(page, "m13-records")
        finally:
            s.terminate()
    # ---- PC 화면들
    s = server(2)
    try:
        ctx = browser.new_context(viewport={"width": 1280, "height": 800}, storage_state="/tmp/ui/state.json", locale="ko-KR")
        page = ctx.new_page()
        attach(page, "pc")
        page.goto(f"http://localhost:{PORT}/")
        page.wait_for_selector("text=오늘의 한 세트")
        shot(page, "p01-home")
        page.goto(f"http://localhost:{PORT}/#/kanji/39")
        page.wait_for_selector(".kcard")
        page.click("button:has-text('획순')")
        page.wait_for_timeout(2500)
        page.click("button:has-text('드물게 쓰는 읽기')")
        shot(page, "p02-kanji")
        page.goto(f"http://localhost:{PORT}/#/path/1")
        page.wait_for_selector(".kgrid")
        shot(page, "p03-grade")
        page.goto(f"http://localhost:{PORT}/#/exam")
        page.wait_for_selector("text=모의 주간 시험")
        page.click("button:has-text('10문항')")
        page.click("button:has-text('모의 시험 시작')")
        page.wait_for_selector(".paper")
        shot(page, "p04-mock-paper")
        page.goto(f"http://localhost:{PORT}/#/settings")
        page.wait_for_selector("text=데이터 출처")
        shot(page, "p05-settings")
        page.click("button:has-text('로그아웃')")
        page.wait_for_selector("text=로그인 없이 시작하기")
        page.fill("input[autocomplete=username]", "admin")
        page.fill("input[autocomplete=current-password]", "admin1234")
        page.click("form button:has-text('로그인')")
        page.wait_for_selector("text=오늘의 한 세트")
        page.goto(f"http://localhost:{PORT}/#/admin")
        page.wait_for_selector("text=회원 관리")
        shot(page, "p06-admin")
        page.locator("button:has-text('비밀번호 초기화')").first.click()
        page.click(".modal button:has-text('초기화')")
        page.wait_for_selector("text=임시 비밀번호예요")
        shot(page, "p07-admin-reset")
    finally:
        s.terminate()
    browser.close()

print("\n".join(errors) if errors else "콘솔 오류 없음")
print("screenshots:", sorted(os.listdir(OUT)))
