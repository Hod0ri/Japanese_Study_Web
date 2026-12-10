"""단어 학습 화면 점검: 손님으로 들어가 홈 → 단어 세트(카드·퀴즈·쓰기) → 완료 → 단어 목록·상세 → 설정
사용: python3 tools/words_ui.py  (스크린샷: /tmp/kanji-wui/*.png)"""
import asyncio, os, shutil, subprocess, time
from playwright.async_api import async_playwright

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = "/tmp/kanji-wui"
shutil.rmtree(OUT, ignore_errors=True)
os.makedirs(OUT)
PORT = 8131
env = dict(os.environ, WEB_DIR=os.path.join(ROOT, "frontend", "dist"), CONTENT_DIR=os.path.join(ROOT, "backend", "content"), PORT=str(PORT), DB_FILE=f"{OUT}/k.db", COOKIE_SECURE="false", ADMIN_ID="admin", ADMIN_PASSWORD="admin1234")
srv = subprocess.Popen([os.path.join(ROOT, "backend", "kanji")], env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
time.sleep(1.5)
URL = f"http://localhost:{PORT}/"


async def answer_quiz(pg, shots, prefix):
    """퀴즈를 끝까지: 선택형은 첫 보기, 쓰기는 '모르겠어요'"""
    for i in range(80):
        await pg.wait_for_timeout(150)
        if await pg.locator("text=저장하는 중").count():
            await pg.wait_for_timeout(600)
        nxt = pg.locator("button.btn.block:has-text('다음'), button.btn.block:has-text('마치기')")
        if await nxt.count():
            await nxt.first.click()
            continue
        give = pg.locator("button:has-text('모르겠어요')")
        if await give.count():
            if f"{prefix}-write" not in shots:
                shots.add(f"{prefix}-write")
                await pg.screenshot(path=f"{OUT}/{prefix}-write.png", full_page=True)
            await give.first.click()
            await pg.wait_for_timeout(200)
            if f"{prefix}-write-fb" not in shots:
                shots.add(f"{prefix}-write-fb")
                await pg.screenshot(path=f"{OUT}/{prefix}-write-fb.png", full_page=True)
            continue
        ch = pg.locator("button.choice")
        if await ch.count():
            t = await pg.locator(".qcard").inner_text()
            kind = "cloze" if "빈칸" in t else "reading" if "읽는 법" in t else "meaning" if "뜻은" in t else "word" if "맞는 단어" in t else "q"
            if f"{prefix}-{kind}" not in shots:
                shots.add(f"{prefix}-{kind}")
                await pg.screenshot(path=f"{OUT}/{prefix}-{kind}.png", full_page=True)
            await ch.first.click()
            continue
        return i
    return -1


async def main():
    errors = []
    async with async_playwright() as p:
        b = await p.chromium.launch()
        pg = await b.new_page(viewport={"width": 420, "height": 860})
        pg.on("console", lambda m: m.type == "error" and errors.append(m.text))
        pg.on("pageerror", lambda e: errors.append(str(e)))
        await pg.goto(URL)
        await pg.wait_for_timeout(800)
        await pg.click("text=로그인 없이 시작")
        await pg.wait_for_timeout(1200)
        await pg.screenshot(path=f"{OUT}/01-home.png", full_page=True)
        await pg.goto(URL + "#/wset")
        await pg.wait_for_timeout(1000)
        await pg.screenshot(path=f"{OUT}/02-card1.png", full_page=True)
        for i in range(10):
            btn = pg.locator("button.btn:has-text('다음 단어')")
            if not await btn.count():
                break
            await btn.click()
            await pg.wait_for_timeout(300)
            if i == 1:
                await pg.screenshot(path=f"{OUT}/03-card3.png", full_page=True)
        await pg.click("text=확인 퀴즈 풀기")
        shots = set()
        await answer_quiz(pg, shots, "04-learn")
        await pg.wait_for_timeout(1000)
        await pg.screenshot(path=f"{OUT}/05-done.png", full_page=True)
        # 다음 날: 복습 (서버 시간을 옮길 수 없으니 '더 배우기'로 한 번 더)
        more = pg.locator("button:has-text('더 배우기')")
        if await more.count():
            await more.click()
            await pg.wait_for_timeout(800)
            await pg.click("text=확인 퀴즈 풀기") if not await pg.locator("button:has-text('다음 단어')").count() else None
            for _ in range(25):
                btn = pg.locator("button.btn:has-text('다음 단어'), button.btn:has-text('확인 퀴즈 풀기')")
                if not await btn.count():
                    break
                await btn.first.click()
                await pg.wait_for_timeout(200)
            await answer_quiz(pg, shots, "06-more")
            await pg.wait_for_timeout(800)
        await pg.goto(URL + "#/")
        await pg.wait_for_timeout(1000)
        await pg.screenshot(path=f"{OUT}/07-home-after.png", full_page=True)
        await pg.goto(URL + "#/words")
        await pg.wait_for_timeout(1000)
        await pg.screenshot(path=f"{OUT}/08-words.png")
        await pg.click("button.opt:has-text('학습 중')")
        await pg.wait_for_timeout(300)
        await pg.screenshot(path=f"{OUT}/09-words-learning.png")
        await pg.goto(URL + "#/word/2")
        await pg.wait_for_timeout(800)
        await pg.screenshot(path=f"{OUT}/10-word.png", full_page=True)
        await pg.goto(URL + "#/path")
        await pg.wait_for_timeout(800)
        await pg.screenshot(path=f"{OUT}/11-path.png")
        await pg.goto(URL + "#/settings")
        await pg.wait_for_timeout(800)
        sel = pg.locator("label.field:has-text('하루 새 단어 수') select")
        await sel.select_option("12")
        await pg.wait_for_timeout(500)
        await pg.screenshot(path=f"{OUT}/12-settings.png", full_page=True)
        await pg.set_viewport_size({"width": 1280, "height": 860})
        await pg.goto(URL + "#/")
        await pg.wait_for_timeout(1000)
        await pg.screenshot(path=f"{OUT}/13-home-pc.png", full_page=True)
        await b.close()
    print("콘솔 오류 없음" if not errors else "콘솔 오류:\n" + "\n".join(errors))
    print(sorted(os.listdir(OUT)))


try:
    asyncio.run(main())
finally:
    srv.terminate()
    out = srv.stdout.read().decode() if srv.stdout else ""
    if "Error" in out:
        print(out)
