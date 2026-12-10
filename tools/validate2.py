#!/usr/bin/env python3
"""content2/*.txt 검증: 형식, 학년 목록, 단어 읽기(JMdict), 예문 루비(JMdict/KANJIDIC2), 훈음의 음(KANJIDIC2 한국 음).
사용법: python3 validate2.py <jamdict.db> <파일...>
"""
import re
import sqlite3
import sys

DB = sys.argv[1]
files = sys.argv[2:]
con = sqlite3.connect(DB)

THEMES = set("PBMFHNALSWGRTVCQX")


def kata2hira(s):
    return "".join(chr(ord(c) - 0x60) if "ァ" <= c <= "ヶ" else c for c in s)


def is_kanji(ch):
    return "一" <= ch <= "鿿" or ch == "々"


def split_fields(line):
    out, cur, depth = [], "", 0
    for ch in line:
        if ch == "[":
            depth += 1
        elif ch == "]":
            depth -= 1
        if ch == "|" and depth == 0:
            out.append(cur)
            cur = ""
        else:
            cur += ch
    out.append(cur)
    return out


_jm = {}


def jm_has(text, reading):
    key = (text, reading)
    if key not in _jm:
        r = con.execute("select 1 from Kanji k join Kana a on a.idseq=k.idseq where k.text=? and a.text=? limit 1", key).fetchone()
        _jm[key] = bool(r)
    return _jm[key]


_kd = {}


def kd(ch):
    if ch not in _kd:
        row = con.execute("select ID, grade from character where literal=?", (ch,)).fetchone()
        if not row:
            _kd[ch] = None
        else:
            on, kun, ko = [], [], []
            for t, v in con.execute("select rd.r_type, rd.value from rm_group g join reading rd on rd.gid=g.ID where g.cid=?", (row[0],)):
                if t == "ja_on":
                    on.append(kata2hira(v))
                elif t == "ja_kun":
                    kun.append(v.replace("-", ""))
                elif t == "korean_h":
                    ko.append(v)
            _kd[ch] = {"grade": row[1], "on": on, "kun": kun, "ko": ko}
    return _kd[ch]


VOICE = str.maketrans("かきくけこさしすせそたちつてとはひふへほ", "がぎぐげござじずぜぞだぢづでどばびぶべぼ")
HALF = str.maketrans("はひふへほ", "ぱぴぷぺぽ")


def variants(r):
    out = {r, r.translate(VOICE)[:1] + r[1:], r.translate(HALF)[:1] + r[1:]}
    for v in list(out):
        if len(v) > 1 and v[-1] in "つくちき":
            out.add(v[:-1] + "っ")
    return out


def single_ok(ch, r):
    d = kd(ch)
    if not d:
        return False
    cands = set()
    for o in d["on"]:
        cands |= variants(o)
    for k in d["kun"]:
        stem = k.split(".")[0]
        full = k.replace(".", "")
        cands |= variants(stem) | variants(full)
    return r in cands


def seg_ok(base, r):
    if jm_has(base, r):
        return True
    if len(base) == 1:
        return single_ok(base, r)
    # 한자 여러 개: 글자별 읽기 조합으로 맞춰 본다
    def rec(i, rest):
        if i == len(base):
            return rest == ""
        ch = base[i]
        if not is_kanji(ch):
            return rest.startswith(ch) and rec(i + 1, rest[1:])
        for n in range(1, min(5, len(rest)) + 1):
            if single_ok(ch, rest[:n]) and rec(i + 1, rest[n:]):
                return True
        return False
    return rec(0, r)


KO_INIT = {"라": "나", "랴": "야", "려": "여", "례": "예", "료": "요", "류": "유", "리": "이", "로": "노", "뢰": "뇌", "루": "누", "르": "느", "래": "내", "녀": "여", "뇨": "요", "뉴": "유", "니": "이"}


def ko_variants(e):
    out = {e}
    import unicodedata
    # 두음 법칙: 첫소리 ㄹ→ㄴ/ㅇ, ㄴ→ㅇ
    if not e:
        return out
    code = ord(e[0]) - 0xAC00
    if 0 <= code < 11172:
        cho, rest = divmod(code, 588)
        for a, b in ((5, 2), (5, 11), (2, 11)):  # ㄹ→ㄴ, ㄹ→ㅇ, ㄴ→ㅇ
            if cho == a:
                out.add(chr(0xAC00 + b * 588 + rest) + e[1:])
            if cho == b:
                out.add(chr(0xAC00 + a * 588 + rest) + e[1:])
    return out


errors, warns, seen = [], [], set()
count = 0
for fn in files:
    for ln, line in enumerate(open(fn, encoding="utf-8"), 1):
        line = line.rstrip("\n")
        if not line or line.startswith("#") or line.startswith("@"):
            continue
        where = f"{fn.split('/')[-1]}:{ln}"
        if line.startswith("*"):
            # 단어 예문: *표기|읽기|예문|번역 ({}는 단어 자리)
            f = split_fields(line[1:])
            if len(f) != 4 or not all(f):
                errors.append(f"{where} 단어 예문 형식: {line[:40]}")
                continue
            count += 1
            s = f[2].replace("{", "").replace("}", "")
            plain = re.sub(r"\[[^|\]]+\|[^\]]+\]", "", s)
            if any(is_kanji(c) for c in plain):
                errors.append(f"{where} 후리가나 없는 한자: {s}")
            for b, r in re.findall(r"\[([^|\]]+)\|([^\]]+)\]", s):
                if not seg_ok(b, r):
                    warns.append(f"{where} 루비 확인 [{b}|{r}]")
            continue
        if line.startswith("+"):
            # 추가 예문: +한자|예문|번역
            f = split_fields(line[1:])
            if len(f) != 3 or not f[1] or not f[2]:
                errors.append(f"{where} 추가 예문 형식: {line[:40]}")
                continue
            ch, s, t = f
            count += 1
            plain = re.sub(r"\[[^|\]]+\|[^\]]+\]", "", s)
            if any(is_kanji(c) for c in plain):
                errors.append(f"{where} 후리가나 없는 한자: {s}")
            segs = re.findall(r"\[([^|\]]+)\|([^\]]+)\]", s)
            if not any(ch in b for b, _ in segs):
                errors.append(f"{where} 예문에 {ch} 없음: {s}")
            for b, r in segs:
                if not seg_ok(b, r):
                    warns.append(f"{where} 루비 확인 [{b}|{r}]")
            continue
        f = split_fields(line)
        if len(f) == 3:
            # 단어 뜻: 표기|읽기|뜻
            count += 1
            if not all(x.strip() for x in f):
                errors.append(f"{where} 단어 뜻 형식: {line[:40]}")
            elif not jm_has(f[0], f[1]) and not seg_ok(f[0], f[1]):
                warns.append(f"{where} 단어 읽기 확인 {f[0]}={f[1]}")
            continue
        if len(f) != 12:
            errors.append(f"{where} 필드 수 {len(f)}: {line[:40]}")
            continue
        ch, hun, on, kun, words, s1, t1, s2, t2, mn, var, theme = f
        count += 1
        if ch in seen:
            errors.append(f"{where} 중복 {ch}")
        seen.add(ch)
        d = kd(ch)
        if not d:
            errors.append(f"{where} KANJIDIC2에 없음 {ch}")
            continue
        if theme and theme not in THEMES:
            errors.append(f"{where} 주제 코드 오류 {theme}")
        # 훈음의 음
        for h in hun.split("/"):
            eum = h.strip().split(" ")[-1]
            if d["ko"] and not any(v in d["ko"] for v in ko_variants(eum)):
                warns.append(f"{where} {ch} 음 '{eum}' ↔ 사전 {d['ko']}")
        if on not in ("-", "") and kata2hira(on) not in d["on"]:
            warns.append(f"{where} {ch} 대표 음독 {on} 이 사전에 없음 {d['on']}")
        if kun not in ("-", "") and kun not in d["kun"] and kun.replace(".", "") not in [k.replace(".", "") for k in d["kun"]]:
            warns.append(f"{where} {ch} 대표 훈독 {kun} 이 사전에 없음")
        ws = [w for w in words.split(";") if w]
        if len(ws) < 2:
            errors.append(f"{where} {ch} 단어가 2개 미만")
        for w in ws:
            p = w.split(":")
            if len(p) < 3:
                errors.append(f"{where} 단어 형식 {w}")
                continue
            if ch not in p[0]:
                errors.append(f"{where} 단어 {p[0]} 에 {ch} 없음")
            if not jm_has(p[0], p[1]) and not seg_ok(p[0], p[1]):
                warns.append(f"{where} 단어 읽기 확인 {p[0]}={p[1]}")
        for s in (s1, s2):
            if not s:
                errors.append(f"{where} {ch} 예문 없음")
                continue
            plain = re.sub(r"\[[^|\]]+\|[^\]]+\]", "", s)
            if any(is_kanji(c) for c in plain):
                errors.append(f"{where} 후리가나 없는 한자: {s}")
            segs = re.findall(r"\[([^|\]]+)\|([^\]]+)\]", s)
            if not any(ch in b for b, _ in segs):
                errors.append(f"{where} 예문에 {ch} 없음: {s}")
            for b, r in segs:
                if not seg_ok(b, r):
                    warns.append(f"{where} 루비 확인 [{b}|{r}]")
        if not t1 or not t2:
            errors.append(f"{where} {ch} 번역 없음")

print(f"{count}자 검사, 오류 {len(errors)}, 확인 필요 {len(warns)}")
for e in errors:
    print("오류", e)
for w in warns:
    print("확인", w)
