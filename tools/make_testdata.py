"""CI·테스트용 가짜 학습 데이터 → backend/testdata/base/*.txt

실제 학습 데이터(backend/content/base/*.txt: 직접 쓴 훈음·뜻·예문)는 저장소에 올리지 않는다.
대신 저장소에 있는 공개 데이터(catalog.json, readings.json, words.json)만으로
형식이 맞는 '뜻 없는' 데이터를 만들어 시나리오 테스트·문제 점검을 돌린다.
  - 1·2학년: 5자씩 레슨 16개(80자)  - 3학년 이상: 주제마다 4자(68자)
  - 훈음은 '뜻12 일'처럼 한자 번호로, 단어 뜻·예문 번역은 '단어 뜻 12'처럼 번호로 채운다
  - JLPT 단어 뜻은 모든 단어에 번호로 채운다(단어 학습 시나리오용)
사용: python3 -I tools/make_testdata.py   (결과는 항상 같다)
"""
import json
import os
import re

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CONTENT = os.path.join(ROOT, "backend", "content")
OUT = os.path.join(ROOT, "backend", "testdata", "base")
KANA = re.compile(r"^[ぁ-ゖァ-ヺー]+$")
THEMES = "PBMFHNALSWGRTVCQX"
LESSONS = 16
PER_THEME = 4

cat = json.load(open(os.path.join(CONTENT, "catalog.json"), encoding="utf-8"))["kanji"]
readings = json.load(open(os.path.join(CONTENT, "readings.json"), encoding="utf-8"))
words = json.load(open(os.path.join(CONTENT, "words.json"), encoding="utf-8"))["words"]


def hira(s):
    return "".join(chr(ord(c) - 0x60) if "ァ" <= c <= "ヶ" else c for c in s)


def line(k):
    """한자 한 줄(12칸): 단어는 읽기 목록의 예시에서, 예문은 그 단어로"""
    ex = []
    seen = set()
    for x in readings.get(k["c"], []):
        for e in x["ex"]:
            if k["c"] in e["t"] and KANA.match(e["r"]) and e["t"] not in seen and "|" not in e["t"]:
                ex.append((e["t"], e["r"]))
                seen.add(e["t"])
    if not ex:  # 예시가 없는 한자: 한 글자 음독으로
        r = hira(k["on"][0]) if k["on"] else hira(k["kun"][0].split(".")[0].replace("-", ""))
        ex = [(k["c"], r)]
    ex = ex[:3]
    ws = ";".join(f"{t}:{r}:단어 뜻 {k['id']}-{i}" for i, (t, r) in enumerate(ex))
    t0, r0 = ex[0]
    t1, r1 = ex[-1]
    s1 = f"これは[{t0}|{r0}]です。"
    s2 = f"[{t1}|{r1}]がすきです。"
    on = k["on"][0] if k["on"] else "-"
    kun = k["kun"][0].replace("-", "") if k["kun"] else "-"
    return [k["c"], f"뜻{k['id']} 음", on, kun, ws, s1, f"예문 {k['id']}-1", s2, f"예문 {k['id']}-2", "", "", ""]


os.makedirs(OUT, exist_ok=True)
header = "# 테스트용 가짜 데이터 (tools/make_testdata.py 로 만듦). 실제 학습 데이터가 아니다\n"

# 1·2학년: 학년 → 빈도 순으로 5자씩 레슨
basic = sorted([k for k in cat if k["grade"] <= 2], key=lambda k: (k["grade"], k["freq"] or 9999, k["id"]))[: LESSONS * 5]
out = [header]
for i in range(LESSONS):
    chunk = basic[i * 5:(i + 1) * 5]
    out.append(f"\n@{chunk[0]['grade']} 테스트 {i + 1}\n")
    out += ["|".join(line(k)) + "\n" for k in chunk]
open(os.path.join(OUT, "g1-2.txt"), "w", encoding="utf-8").write("".join(out))

# 3학년 이상: 주제마다 몇 자
rest = sorted([k for k in cat if k["grade"] >= 3], key=lambda k: (k["grade"], k["freq"] or 9999, k["id"]))
out = [header]
for ti, code in enumerate(THEMES):
    for k in rest[ti * PER_THEME:(ti + 1) * PER_THEME]:
        f = line(k)
        f[11] = code
        out.append("|".join(f) + "\n")
open(os.path.join(OUT, "g3plus.txt"), "w", encoding="utf-8").write("".join(out))

# JLPT 단어 뜻: 번호로
out = [header] + [f"{w['t']}|{w['r']}|단어 {w['id']}\n" for w in words if KANA.match(w["r"])]
open(os.path.join(OUT, "words-ko.txt"), "w", encoding="utf-8").write("".join(out))
print("만듦:", sorted(os.listdir(OUT)))
