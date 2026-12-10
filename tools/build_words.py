#!/usr/bin/env python3
"""JLPT 단어 목록(CSV) → backend/content/words.json (+ 가나 획순 → frontend/public/strokes/kana.json)

사용: python3 -I tools/build_words.py <jamdict.db> <open-anki-jlpt-decks/src> <kanjivg/kanji> [레벨...]
  레벨 기본값: n5 n4  (예: n5 n4 n3)
- 원본: open-anki-jlpt-decks (MIT, tanos.co.uk 목록 기반)
- 표기 정리: 여러 표기(;)는 첫 표기를 대표로, 나머지는 alt로. 「～」 접사, 「する」 동사, 괄호 표기 정리.
- JMdict에 없는 표기/읽기 짝은 같은 읽기의 비슷한 표기로 고치고, 못 고치면 보고만 한다.
- 단어 번호는 한 번 정해지면 바뀌지 않는다: 이미 words.json에 있는 단어는 번호를 그대로 쓴다.
"""
import csv, json, os, re, sqlite3, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import strokes_pack  # noqa: E402

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.join(HERE, "..")
OUT = os.path.join(ROOT, "backend", "content", "words.json")

db = sqlite3.connect(sys.argv[1] if len(sys.argv) > 1 else "/tmp/jd/jamdict.db")
SRC = sys.argv[2] if len(sys.argv) > 2 else "/tmp/jlpt/open-anki-jlpt-decks/src"
KVG = sys.argv[3] if len(sys.argv) > 3 else "/tmp/kvg/kanji"
LEVELS = sys.argv[4:] or ["n5", "n4"]

def hira(s):
    return "".join(chr(ord(c) - 0x60) if "ァ" <= c <= "ヶ" else c for c in s)

def is_kanji(c):
    return "一" <= c <= "鿿" or c == "々"

# 손으로 고치는 항목: (원래 표기, 원래 읽기) → (표기, 읽기, 다른 표기들, 접사)
OVERRIDE = {
    ("堅; 硬; 固い", "かたい"): ("固い", "かたい", ["硬い", "堅い"], ""),
    ("～(て) しまう", "～(て) しまう"): ("てしまう", "てしまう", [], "suf"),
    ("～(に) よると", "～(に) よると"): ("によると", "によると", [], "suf"),
    ("～(に) ついて", "～(に) ついて"): ("について", "について", [], "suf"),
    ("パート (タイム)", "パート (タイム)"): ("パート", "ぱーと", ["パートタイム"], ""),
    ("スーパー (マーケット)", "スーパー (マーケット)"): ("スーパー", "すーぱー", ["スーパーマーケット"], ""),
    ("十", "(〜を) とお"): ("十", "とお", [], ""),
    ("いくら～ても", "いくら～ても"): ("いくら～ても", "いくらても", [], "mid"),
    ("建て", "～だて"): ("建て", "だて", [], "suf"),
    ("伯父; 叔父さん", "おじさん"): ("伯父さん", "おじさん", ["叔父さん"], ""),
    ("伯母さん; 叔母さん", "おばさん"): ("伯母さん", "おばさん", ["叔母さん"], ""),
    ("お金持ち", "かねもち; おかねもち"): ("お金持ち", "おかねもち", ["金持ち"], ""),
    ("回る、回す", "まわる、まわす"): ("回る", "まわる", [], ""),
    ("高校; 高等学校", "こうこう; こうとうがっこう"): ("高校", "こうこう", ["高等学校"], ""),
    ("ラジオカセ", "ラジオカセ"): ("ラジカセ", "らじかせ", [], ""),
    ("いただく", "頂く"): ("頂く", "いただく", [], ""),
}

# 요즘 표기로 바꿀 것 (원래 표기는 alt에 남긴다)
MODERN = {"終る": "終わる", "曲る": "曲がる", "朝御飯": "朝ご飯", "昼御飯": "昼ご飯", "晩御飯": "晩ご飯", "御飯": "ご飯",
          "答": "答え", "落す": "落とす", "さ来年": "再来年"}


def jm_has(t, r):
    if any(is_kanji(c) for c in t):
        return bool(db.execute("select 1 from Kanji k join Kana a on a.idseq=k.idseq where k.text=? and a.text=? limit 1", (t, r)).fetchone())
    return bool(db.execute("select 1 from Kana where text=? or text=? limit 1", (t, r)).fetchone())

def modern(t, r):
    """JMdict에서 '불규칙 오쿠리가나'·'옛 한자' 표기로 표시된 것은 그 항목의 대표 표기로 바꾼다 (終る→終わる)"""
    for kid, seq in db.execute("select k.ID, k.idseq from Kanji k join Kana a on a.idseq=k.idseq where k.text=? and a.text=?", (t, r)).fetchall():
        tags = {x for (x,) in db.execute("select text from KJI where kid=?", (kid,))}
        if tags & {"irregular okurigana usage", "word containing out-dated kanji", "word containing irregular kanji usage"}:
            first = db.execute("select text from Kanji where idseq=? order by ID limit 1", (seq,)).fetchone()
            if first and first[0] != t:
                return first[0]
    return None


def freq(t, r):
    """빈도 순위 1(흔함)~60(드묾): JMdict nfXX(신문 빈도 500단어 묶음) 또는 ichi1·news1·spec1"""
    tags = set()
    if any(is_kanji(c) for c in t):
        for (kid,) in db.execute("select k.ID from Kanji k join Kana a on a.idseq=k.idseq where k.text=? and a.text=?", (t, r)):
            tags |= {x for (x,) in db.execute("select text from KJP where kid=?", (kid,))}
    else:
        for (kid,) in db.execute("select ID from Kana where text=? or text=?", (t, r)):
            tags |= {x for (x,) in db.execute("select text from KNP where kid=?", (kid,))}
    nf = [int(x[2:]) for x in tags if x.startswith("nf")]
    if nf:
        return min(nf)
    return 25 if tags & {"ichi1", "news1", "spec1", "gai1"} else 40 if tags else 60


def jm_fix(t, r):
    """같은 읽기를 가진 JMdict 표기 중 첫 한자가 같고 길이가 비슷한 것"""
    rows = db.execute("select distinct k.text from Kanji k join Kana a on a.idseq=k.idseq where a.text=?", (r,)).fetchall()
    cands = [x for (x,) in rows if x[0] == t[0] and abs(len(x) - len(t)) <= 1]
    return cands[0] if cands else None

def norm(t0, r0):
    if (t0, r0) in OVERRIDE:
        t, r, alt, aff = OVERRIDE[(t0, r0)]
        return t, hira(r), alt, aff, False
    t, r = t0.strip(), r0.strip()
    suru = False
    r = r.replace(" (する)", "").replace("(する)", "")
    if "(する)" in r0:
        suru = True
    if r.endswith("する") and not t.endswith("する"):
        r, suru = r[:-2], True
    if t.endswith("する") and len(t) > 2:
        t, r, suru = t[:-2], r[:-2] if r.endswith("する") else r, True
    ts = [x.strip() for x in re.split(r"[;、]", t) if x.strip()]
    rs = [x.strip() for x in re.split(r"[;、]", r) if x.strip()]
    aff = ""
    def strip_aff(x):
        nonlocal aff
        if x.startswith(("～", "〜")):
            aff = aff or "suf"
            x = x[1:]
        if x.endswith(("～", "〜")):
            aff = aff or "pre"
            x = x[:-1]
        return x
    ts = [strip_aff(x) for x in ts]
    rs = [strip_aff(x) for x in rs]
    t, alt = ts[0], ts[1:]
    r = hira(rs[0] if rs else t)  # 가나 단어는 읽기 칸이 비어 있기도 함
    # 표기가 여러 개인데 읽기도 여러 개면(いい; よい) 첫 짝만
    return t, r, alt, aff, suru

def main():
    old = {}
    if os.path.exists(OUT):
        for w in json.load(open(OUT, encoding="utf-8"))["words"]:
            old[(w["t"], w["r"])] = w["id"]
    next_id = max(old.values(), default=0) + 1
    seen, words, fixed, unknown = set(), [], [], []
    for lv in LEVELS:
        for x in csv.DictReader(open(os.path.join(SRC, f"{lv}.csv"), encoding="utf-8")):
            t, r, alt, aff, suru = norm(x["expression"], x["reading"])
            kana_r = r
            if not aff and not jm_has(t, kana_r) and any(is_kanji(c) for c in t):
                f = jm_fix(t, kana_r)
                if f:
                    fixed.append(f"{t}→{f}({kana_r})")
                    t = f
                else:
                    unknown.append(f"{lv} {t}={kana_r}")
            if t in MODERN:
                alt = [t] + alt
                t = MODERN[t]
            if not aff and any(is_kanji(c) for c in t):
                m = modern(t, kana_r)
                if m:
                    fixed.append(f"{t}→{m}({kana_r})")
                    alt = [t] + alt
                    t = m
            key = (t, r)
            if key in seen:
                continue
            seen.add(key)
            wid = old.get(key)
            if wid is None:
                wid = next_id
                next_id += 1
            words.append({"id": wid, "t": t, "r": r, "lv": int(lv[1]), "alt": alt, "aff": aff, "suru": suru, "fq": freq(t, r) + (15 if aff else 0), "en": x["meaning"].strip()})
    words.sort(key=lambda w: w["id"])
    json.dump({"source": "open-anki-jlpt-decks (MIT, tanos.co.uk 기반)", "words": words},
              open(OUT, "w", encoding="utf-8"), ensure_ascii=False, separators=(",", ":"))
    # 가나·々·ー 획순 (KanjiVG) → 획순 묶음 kana.json
    n = 0
    stroke_data = strokes_pack.load()
    for cp in list(range(0x3041, 0x3097)) + list(range(0x30A1, 0x30FB)) + [0x30FC, 0x3005]:
        src = os.path.join(KVG, f"{cp:05x}.svg")
        if not os.path.exists(src) or f"{cp:05x}" in stroke_data:
            continue
        stroke_data[f"{cp:05x}"] = re.findall(r'<path[^>]*\sd="([^"]+)"', open(src, encoding="utf-8").read())
        n += 1
    strokes_pack.save(stroke_data)
    print(f"단어 {len(words)}개 ({', '.join(LEVELS)}), 표기 고침 {len(fixed)}, 확인 필요 {len(unknown)}, 가나 획순 {n}개 추가")
    for f in fixed:
        print("  고침", f)
    for u in unknown:
        print("  확인", u)

main()
