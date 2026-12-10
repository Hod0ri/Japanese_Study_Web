"""획순 묶음 파일: frontend/public/strokes/<묶음>.json = {"4e00": ["획1 path d", "획2 …"], …}

글자마다 SVG 파일을 두면 2천 개가 넘어서, 획 경로(path d)만 모아 몇십 개 파일로 묶는다.
  - 가나·々·ー: kana.json
  - 한자: k00.json ~ k23.json (코드 % 24)
화면(frontend/src/lib/util.ts 의 strokePaths)과 같은 규칙이어야 한다.
획순 데이터: KanjiVG (CC BY-SA 3.0, Ulrich Apel)
"""
import json
import os

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DIR = os.path.join(ROOT, "frontend", "public", "strokes")
BUCKETS = 24
NOTE = "KanjiVG (CC BY-SA 3.0, Ulrich Apel) https://kanjivg.tagaini.net"


def bucket(cp):
    return "kana" if cp < 0x4E00 else f"k{cp % BUCKETS:02d}"


def load():
    """모든 묶음 → { 코드(16진 5자리): [path d …] }"""
    out = {}
    if os.path.isdir(DIR):
        for f in os.listdir(DIR):
            if f.endswith(".json"):
                d = json.load(open(os.path.join(DIR, f), encoding="utf-8"))
                out.update({k: v for k, v in d.items() if not k.startswith("_")})
    return out


def save(strokes):
    """{ 코드: [path d …] } → 묶음 파일들 (코드 순, 결과가 항상 같게)"""
    os.makedirs(DIR, exist_ok=True)
    packs = {}
    for k in sorted(strokes):
        packs.setdefault(bucket(int(k, 16)), {})[k] = strokes[k]
    for f in os.listdir(DIR):
        if f.endswith(".json") and f[:-5] not in packs:
            os.remove(os.path.join(DIR, f))
    for name, d in packs.items():
        with open(os.path.join(DIR, name + ".json"), "w", encoding="utf-8") as fp:
            json.dump({"_": NOTE, **d}, fp, ensure_ascii=False, separators=(",", ":"))
    return len(packs)


if __name__ == "__main__":
    # 예전 글자별 SVG(*.svg) → 묶음으로 바꾸고 SVG 는 지운다
    import re
    s = load()
    svgs = [f for f in os.listdir(DIR) if f.endswith(".svg")]
    for f in svgs:
        s[f[:-4]] = re.findall(r'<path[^>]*\sd="([^"]+)"', open(os.path.join(DIR, f), encoding="utf-8").read())
    n = save(s)
    for f in svgs:
        os.remove(os.path.join(DIR, f))
    print(f"글자 {len(s)}개 → 묶음 {n}개 (SVG {len(svgs)}개 지움)")
