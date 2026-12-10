"""KANJIDIC2(jamdict.db) + KanjiVG -> backend/content/catalog.json, frontend/public/strokes/*.json (획순 묶음)

상용한자 2,136자 전체의 기본 정보(id, 학년, 획수, 음·훈 읽기, 부품, 닮은 한자)를 만든다.
학습 내용(훈음, 단어, 예문)은 backend/content/base/*.txt 와 /data/content/*.txt 에서 서버가 읽는다.

id 규칙: 1~240은 기초(1·2학년) 파일 순서, 그 뒤는 학년 → 빈도 순. 한 번 정한 id는 바꾸지 않는다
(사용자 학습 기록이 id로 저장되므로). 기존 catalog.json이 있으면 그 id를 그대로 이어받는다.

사용: python3 -I tools/build_catalog.py /tmp/jd/jamdict.db /tmp/kvg/kanji
"""
import json
import os
import sqlite3
import sys
import xml.etree.ElementTree as ET

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import strokes_pack  # noqa: E402

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DB = sys.argv[1] if len(sys.argv) > 1 else "/tmp/jd/jamdict.db"
KVG_DIR = sys.argv[2] if len(sys.argv) > 2 else "/tmp/kvg/kanji"
BASIC = os.path.join(ROOT, "backend", "content", "base", "g1-2.txt")
OUT = os.path.join(ROOT, "backend", "content", "catalog.json")
SVG_NS = "{http://www.w3.org/2000/svg}"
KVG_NS = "{http://kanjivg.tagaini.net}"

con = sqlite3.connect(DB)
rows = con.execute(
    "select ID, literal, grade, stroke_count, jlpt, freq from character where grade in ('1','2','3','4','5','6','8')"
).fetchall()
assert len(rows) == 2136, len(rows)
info = {r[1]: r for r in rows}

# ---- id 배정 ----
ids = {}
if os.path.exists(OUT):
    for k in json.load(open(OUT, encoding="utf-8"))["kanji"]:
        ids[k["c"]] = k["id"]
if not ids:
    n = 0
    for line in open(BASIC, encoding="utf-8"):
        if line.strip() and not line.startswith(("#", "@")):
            n += 1
            ids[line.split("|", 1)[0]] = n
    assert n == 240, n
    rest = sorted(
        (c for c in info if c not in ids),
        key=lambda c: (int(info[c][2]), int(info[c][5]) if info[c][5] else 9999, c),
    )
    for c in rest:
        n += 1
        ids[c] = n
assert set(ids) == set(info), "catalog.json의 한자 목록이 KANJIDIC과 다름"


def readings(cid):
    on, kun, ko = [], [], []
    for t, v in con.execute(
        "select rd.r_type, rd.value from rm_group g join reading rd on rd.gid=g.ID where g.cid=?", (cid,)
    ):
        lst = {"ja_on": on, "ja_kun": kun, "korean_h": ko}.get(t)
        if lst is not None and v not in lst:
            lst.append(v)
    return on, kun, ko


def kvg(ch):
    root = ET.parse(os.path.join(KVG_DIR, f"{ord(ch):05x}.svg")).getroot()
    strokes = [p.get("d") for p in root.iter(SVG_NS + "path") if p.get("d")]
    top = next((g for g in root.iter(SVG_NS + "g") if g.get(KVG_NS + "element") == ch), None)
    parts, allel = [], set()

    def walk(g, depth):
        for c in g:
            if c.tag != SVG_NS + "g":
                continue
            el = c.get(KVG_NS + "element")
            if el and el != ch:
                allel.add(el)
                if depth == 0:
                    parts.append(el)
                walk(c, depth + 1)
            else:
                walk(c, depth)

    if top is not None:
        walk(top, 0)
    return strokes, parts, allel


stroke_data = strokes_pack.load()
cat = []
for c, cid in sorted(ids.items(), key=lambda x: x[1]):
    rid, _, grade, strokes, jlpt, freq = info[c]
    on, kun, ko = readings(rid)
    paths, parts, allel = kvg(c)
    stroke_data[f"{ord(c):05x}"] = paths
    cat.append({
        "id": cid, "c": c, "grade": int(grade), "strokes": int(strokes),
        "jlpt": {"4": 5, "3": 4, "2": 3, "1": 1}.get(str(jlpt or ""), 0),
        "freq": int(freq) if freq else 0, "on": on, "kun": kun, "eum": ko,
        "parts": parts, "_el": allel,
    })

# ---- 닮은 한자 (부품 자카드 + 획수) ----
inv = {}
for k in cat:
    k["_a"] = k["_el"] | set(k["parts"])
    for e in k["_a"]:
        inv.setdefault(e, []).append(k)
byid = {k["id"]: k for k in cat}
for k in cat:
    cand = {o["id"] for e in k["_a"] for o in inv[e]} - {k["id"]}
    if len(cand) < 12:
        near = sorted(cat, key=lambda o: abs(o["strokes"] - k["strokes"]))[:40]
        cand |= {o["id"] for o in near} - {k["id"]}
    scored = []
    for oid in cand:
        o = byid[oid]
        u = k["_a"] | o["_a"]
        j = len(k["_a"] & o["_a"]) / len(u) if u else 0
        s = j * 2 + max(0, 1 - abs(o["strokes"] - k["strokes"]) / 8) * 0.6 + (0.15 if o["grade"] == k["grade"] else 0)
        scored.append((s, -oid, oid))
    scored.sort(reverse=True)
    k["similar"] = [x[2] for x in scored[:6]]
for k in cat:
    del k["_el"], k["_a"]

with open(OUT, "w", encoding="utf-8") as f:
    json.dump({"kanji": cat}, f, ensure_ascii=False, separators=(",", ":"))
strokes_pack.save(stroke_data)
print(f"catalog {len(cat)}자 -> {OUT}, 획순 묶음 -> {strokes_pack.DIR}")
