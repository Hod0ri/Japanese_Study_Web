"""상용한자 2,136자의 읽기(음독·훈독) 우선순위와 읽기별 예시 단어 -> backend/content/readings.json

우선순위는 JMdict 상용 단어(우선도 표시가 있는 표기+읽기 쌍)에서 그 읽기가 쓰인 빈도로 정한다.
  tier 1 핵심: 가장 많이 쓰는 읽기 + 대표 음독·훈독(충분히 쓰일 때) + 비중 15% 이상  → '익힘' 판정에 필요
  tier 2 자주: 비중 3% 이상이거나 아주 흔한 단어에 쓰이는 읽기                       → 학습·퀴즈 대상
  tier 3 참고: 그 밖에 상용 단어에 쓰이는 읽기                                       → 카드에만 표시
훈독은 어간(오쿠리가나 앞)으로 묶는다: 上がる·上げる → あ

예시 단어는 쉬운 한자로 된 흔한 단어를 고르고, 뜻(한국어)이 있는 단어를 우선한다.
뜻은 서버가 실행 중에 기본 내용·패치의 단어와 glossary.txt에서 찾는다. 순수 음독 한자어는 한국 한자음(eum)도 넣는다.

사용: python3 -I tools/build_readings.py <jamdict.db> <JmdictFurigana.txt>
  JmdictFurigana: https://github.com/Doublevil/JmdictFurigana/releases (CC BY-SA 4.0)
"""
import collections
import glob
import json
import os
import sqlite3
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DB = sys.argv[1] if len(sys.argv) > 1 else "/tmp/jd/jamdict.db"
FURI = sys.argv[2] if len(sys.argv) > 2 else "/tmp/jf/JmdictFurigana.txt"
OUT = os.path.join(ROOT, "backend", "content", "readings.json")

K2H = str.maketrans({chr(c): chr(c - 0x60) for c in range(ord("ァ"), ord("ヶ") + 1)})
VOI = dict(zip("かきくけこさしすせそたちつてとはひふへほ", "がぎぐげござじずぜぞだぢづでどばびぶべぼ"))
HAN = dict(zip("はひふへほ", "ぱぴぷぺぽ"))
UNV = {v: k for k, v in VOI.items()} | {v: k for k, v in HAN.items()}

cat = json.load(open(os.path.join(ROOT, "backend", "content", "catalog.json"), encoding="utf-8"))["kanji"]
C = {k["c"]: k for k in cat}
GR = {k["c"]: min(k["grade"], 7) for k in cat}

# ---- 뜻이 있는 단어 (기본 내용 + glossary) ----
glossed = set()
for f in glob.glob(os.path.join(ROOT, "backend", "content", "base", "*.txt")):
    for line in open(f, encoding="utf-8"):
        if not line.strip() or line[0] in "#@":
            continue
        p = line.rstrip("\n").split("|")
        if os.path.basename(f) == "glossary.txt":
            if len(p) >= 3:
                glossed.add((p[0], p[1]))
            continue
        for w in p[4].split(";"):
            a = w.split(":")
            if len(a) >= 3:
                glossed.add((a[0], a[1]))

# ---- JMdict: 표기+읽기 쌍의 우선도 ----
con = sqlite3.connect(DB)
kp, np_ = collections.defaultdict(set), collections.defaultdict(set)
for i, t, tag in con.execute("select k.idseq,k.text,p.text from Kanji k join KJP p on p.kid=k.ID"):
    kp[(i, t)].add(tag)
for i, t, tag in con.execute("select k.idseq,k.text,p.text from Kana k join KNP p on p.kid=k.ID"):
    np_[(i, t)].add(tag)
restr = collections.defaultdict(set)
for i, kana, r in con.execute("select k.idseq,k.text,r.text from Kana k join KNR r on r.kid=k.ID"):
    restr[(i, kana)].add(r)
kanas = collections.defaultdict(list)
for i, t, nok in con.execute("select idseq,text,nokanji from Kana"):
    if not nok:
        kanas[i].append(t)
pri = {}
for (i, text), tags in kp.items():
    for kana in kanas[i]:
        r = restr.get((i, kana))
        if r and text not in r:
            continue
        kt = np_.get((i, kana))
        if kt:
            pri[(text, kana)] = pri.get((text, kana), set()) | (tags & kt or tags)


def wscore(tags):
    nf = [int(x[2:]) for x in tags if x.startswith("nf")]
    s = 1.0 if tags & {"news1", "ichi1", "spec1", "spec2", "gai1", "news2", "ichi2"} else 0.3
    if nf:
        s += (49 - min(nf)) / 24
    return s + (0.5 if "ichi1" in tags else 0) + (0.3 if "news1" in tags else 0)


def variants(r):
    out = {r}
    if r[0] in VOI:
        out.add(VOI[r[0]] + r[1:])
    if r[0] in HAN:
        out.add(HAN[r[0]] + r[1:])
    if len(r) >= 2 and r[-1] in "つくちき":
        out.add(r[:-1] + "っ")
    return out


def keys_for(k):
    res = [("on", o, variants(o.translate(K2H)), "") for o in k["on"]]
    for kn in k["kun"]:
        stem, _, ok = kn.strip("-").partition(".")
        res.append(("kun", stem, variants(stem), ok))
    return res


KEYS = {c: keys_for(k) for c, k in C.items()}

# ---- 단어마다 대상 한자가 어떤 읽기로 쓰였는지 ----
stats = collections.defaultdict(lambda: collections.defaultdict(lambda: {"score": 0.0, "ex": [], "basic": False}))

# 사전(JMdict)에 조수사 등이 빠져 생기는 구멍을 메우는 수동 보정: 한자 -> {읽기: (tier, [(표기, 읽기, [앞 가나 수, 읽기 길이])])}
OVERRIDE = {
    "分": {"フン": (1, [("五分", "ごふん", [1, 2]), ("何分", "なんぷん", [2, 2]), ("一分", "いっぷん", [2, 2])])},
}
for line in open(FURI, encoding="utf-8-sig"):
    text, reading, segs = line.rstrip("\n").split("|")
    tags = pri.get((text, reading))
    if not tags or not any(ch in C for ch in text):
        continue
    sc = wscore(tags)
    parts = []
    for s in segs.split(";"):
        if ":" in s:
            idx, r = s.split(":", 1)
            a, _, b = idx.partition("-")
            parts.append((int(a), int(b or a), r))
    # 읽기를 글자 위치로 펼쳐 앞·뒤 가나를 만든다
    pos_read = {}
    for a, b, r in parts:
        pos_read[a] = (b, r)
    for a, b, r in parts:
        if a != b:
            continue
        ch = text[a]
        if ch not in C:
            continue
        best = None
        for typ, key, vs, ok in KEYS[ch]:
            if r in vs:
                cand = (2 if typ == "kun" and r == key else 1.5 if r == key.translate(K2H) else 1, key)
                if best is None or cand[0] > best[0]:
                    best = cand
        if not best:
            continue
        pre, i = "", 0
        while i < a:
            if i in pos_read:
                pre += pos_read[i][1]
                i = pos_read[i][0] + 1
            else:
                pre += text[i]
                i += 1
        post, i = "", a + 1
        while i < len(text):
            if i in pos_read:
                post += pos_read[i][1]
                i = pos_read[i][0] + 1
            else:
                post += text[i]
                i += 1
        if pre + r + post != reading:
            continue
        onkeys = []
        if all(t in C for t in text) and 2 <= len(text) <= 4 and len(parts) == len(text):
            for pa, pb, rr in parts:
                kk = next((key for typ, key, vs, _ in KEYS[text[pa]] if typ == "on" and rr in vs), None)
                if not kk:
                    onkeys = []
                    break
                onkeys.append((text[pa], kk))
        sino = bool(onkeys)
        # 이 한자 하나(+오쿠리가나)로 된 기본 어휘는 그 읽기의 대표 단어로 크게 본다: 家(いえ), 小さい, 上(うえ)
        alone = text[0] == ch and all("ぁ" <= t <= "ゖ" for t in text[1:]) and a == 0
        basic = alone and "ichi1" in tags
        sc_w = sc + (1.5 if basic else 0)
        st = stats[ch][best[1]]
        st["score"] += sc + (25 if basic else 0)
        st["raw"] = st.get("raw", 0.0) + sc
        st["basic"] = st.get("basic", False) or basic
        st["ex"].append({"t": text, "r": reading, "sc": round(sc_w, 2), "seg": [len(pre), len(r)], "sino": sino, "on": onkeys})


def dueum(word):
    """첫 글자 두음법칙 (旅行 려행 -> 여행)"""
    c = ord(word[0]) - 0xAC00
    if not (0 <= c < 11172):
        return word
    ini, med, fin = c // 588, (c % 588) // 28, c % 28
    if ini == 5:  # ㄹ
        ini = 11 if med in (2, 6, 7, 12, 17, 20) else 2
    elif ini == 2 and med in (6, 7, 12, 17, 20):  # ㄴ + ㅕ ㅖ ㅛ ㅠ ㅣ
        ini = 11
    return chr(0xAC00 + ini * 588 + med * 28 + fin) + word[1:]


def difficulty(text):
    g = 0
    for c in text:
        if c == "々" or not ("一" <= c <= "鿿"):
            continue
        if c not in GR:
            return 99
        g = max(g, GR[c])
    return g


def top_on(c):
    ons = [(v["score"], k) for k, v in stats.get(c, {}).items() if "ァ" <= k[0] <= "ヺ"]
    return max(ons)[1] if ons else None


TOP_ON = {c: top_on(c) for c in C}


def build(ch):
    d = {}
    for key, v in stats.get(ch, {}).items():
        base = key
        # 탁음·반탁음 변형은 단어 첫머리에 한 번도 안 나올 때만 (연탁일 때만) 기본 읽기로 합친다: 三百 ビャク → ヒャク, 分 ブン은 따로
        initial = any(e["seg"][0] == 0 for e in v["ex"])
        if "ァ" <= key[0] <= "ヺ":
            h = key.translate(K2H)
            if h[0] in UNV and not initial:
                cand = chr(ord(UNV[h[0]]) + 0x60) + key[1:]
                if cand in stats[ch]:
                    base = cand
        elif key[0] in UNV and not initial and UNV[key[0]] + key[1:] in stats[ch]:
            base = UNV[key[0]] + key[1:]
        elif key.endswith("っ") and key[:-1] in stats[ch]:
            base = key[:-1]
        elif key.endswith("っ"):
            # 훈독으로 잡혔지만 실은 음독의 촉음형: 鬱陶しい うっ → ウツ
            for o in stats[ch]:
                if "ァ" <= o[0] <= "ヺ" and len(o) >= 2 and o.translate(K2H)[:-1] + "っ" == key:
                    base = o
                    break
        o = d.setdefault(base, {"score": 0.0, "ex": [], "basic": False})
        o["score"] += v["score"]
        o["ex"] += v["ex"]
        o["basic"] = o["basic"] or v.get("basic", False)
        o["raw"] = o.get("raw", 0.0) + v.get("raw", 0.0)
    tot = sum(v["score"] for v in d.values()) or 1
    rs = [(r, v, v["score"] / tot) for r, v in sorted(d.items(), key=lambda x: -x[1]["score"])
          if v["score"] / tot >= 0.005 and v["score"] >= 1.5]
    if not rs:
        return []
    is_on = lambda r: "ァ" <= r[0] <= "ヺ"
    best = lambda v: max(e["sc"] for e in v["ex"])
    t1 = [rs[0][0]]
    ons = [x for x in rs if is_on(x[0])]
    kuns = [x for x in rs if not is_on(x[0])]
    if ons and ons[0][0] not in t1 and ons[0][2] >= 0.05:
        t1.append(ons[0][0])
    if kuns and kuns[0][0] not in t1 and kuns[0][2] >= 0.05:
        t1.append(kuns[0][0])
    for r, v, s in rs:  # 비중 순
        if r not in t1 and len(t1) < 4 and (s >= 0.15 or (v["basic"] and s >= 0.05)):
            t1.append(r)
    lim = max(GR[ch], 2)
    out = []
    n3 = 0
    for r, v, s in rs:
        tier = 1 if r in t1 else 2 if (s >= 0.03 or v["basic"]) else 3
        if tier == 3:
            n3 += 1
            if n3 > 2:
                continue
        seen, cands = set(), []
        for e in v["ex"]:
            if (e["t"], e["r"]) in seen:
                continue
            seen.add((e["t"], e["r"]))
            dif = difficulty(e["t"])
            if dif == 99:
                continue
            g = (e["t"], e["r"]) in glossed
            alone = e["t"][0] == ch and all("ぁ" <= t <= "ゖ" for t in e["t"][1:])
            val = e["sc"] + (5 if g else 2 if e["sino"] else 0) + (4 if alone and not is_on(r) else 0) - max(0, dif - lim) * 1.5 - max(0, len(e["t"]) - 3) * 0.8
            cands.append((val, e))
        cands.sort(key=lambda x: -x[0])
        ex = []
        for _, e in cands[: {1: 5, 2: 4, 3: 1}[tier]]:
            x = {"t": e["t"], "r": e["r"], "seg": e["seg"]}
            if e["sino"] and all(len(C[c]["eum"]) == 1 and TOP_ON[c] == kk for c, kk in e["on"]):
                x["eum"] = dueum("".join(C[c]["eum"][0] for c in e["t"]))
            ex.append(x)
        if not ex:
            continue
        # 훈독 오쿠리가나 대표형 (예시 단어에서 가장 흔한 것)
        okuri = ""
        if not is_on(r):
            cnt = collections.Counter()
            for e in v["ex"]:
                tail = e["t"][e["t"].index(ch) + 1:] if ch in e["t"] else ""
                m = ""
                for t in tail:
                    if "ぁ" <= t <= "ゖ":
                        m += t
                    else:
                        break
                kun_ok = [k.split(".", 1)[1] for k in C[ch]["kun"] if "." in k and k.strip("-").split(".")[0] == r]
                for ok in kun_ok:
                    if m.startswith(ok) or (m and ok.startswith(m[:1])):
                        cnt[ok] += e["sc"]
            okuri = "·".join(o for o, _ in cnt.most_common(2))
        out.append({"r": r, "type": "on" if is_on(r) else "kun", "tier": tier, "share": round(s, 3), "okuri": okuri, "ex": ex, "_raw": v.get("raw", 0)})
    out.sort(key=lambda x: (x["tier"], -x["_raw"]))
    for x in out:
        del x["_raw"]
    return out


def apply_override(c, lst):
    for key, (tier, exs) in OVERRIDE.get(c, {}).items():
        x = next((y for y in lst if y["r"] == key), None)
        if not x:
            x = {"r": key, "type": "on" if "ァ" <= key[0] <= "ヺ" else "kun", "tier": tier, "share": 0, "okuri": "", "ex": []}
            lst.append(x)
        x["tier"] = tier
        x["ex"] = [{"t": t, "r": rd, "seg": seg} for t, rd, seg in exs] + [e for e in x["ex"] if e["t"] not in {t for t, _, _ in exs}][:1]
    lst.sort(key=lambda y: (y["tier"], -y["share"]))
    return lst


res = {}
empty = []
for c in C:
    res[c] = apply_override(c, build(c))
    if not res[c]:
        empty.append(c)
# 상용 단어가 없는 한자(지명용 등): KANJIDIC의 첫 음독·훈독을 핵심으로만 표시
for c in empty:
    k = C[c]
    lst = []
    if k["on"]:
        lst.append({"r": k["on"][0], "type": "on", "tier": 1, "share": 0, "okuri": "", "ex": []})
    if k["kun"]:
        stem, _, ok = k["kun"][0].strip("-").partition(".")
        lst.append({"r": stem, "type": "kun", "tier": 1 if not lst else 2, "share": 0, "okuri": ok, "ex": []})
    res[c] = lst
with open(OUT, "w", encoding="utf-8") as f:
    json.dump(res, f, ensure_ascii=False, separators=(",", ":"))
t = collections.Counter(x["tier"] for l in res.values() for x in l)
print(f"readings {len(res)}자, 읽기 {sum(t.values())}개 {dict(t)}, 예시 없음 {len(empty)}자 -> {OUT}")
