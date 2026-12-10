"""예시 단어마다 JMdict에 실린 '맞는 읽기'를 모두 모아 alts.json으로 만든다.
읽기 퀴즈에서 다른 정답(四 し/よん, 今日 きょう/こんにち …)이 오답 보기로 나오지 않게 쓰인다.
사용: python3 tools/build_alts.py /tmp/jd/jamdict.db"""
import json, os, sqlite3, sys
here = os.path.dirname(os.path.abspath(__file__))
cdir = os.path.join(here, '..', 'backend', 'content')
db = sqlite3.connect(sys.argv[1] if len(sys.argv) > 1 else '/tmp/jd/jamdict.db')
words = set()
for lst in json.load(open(os.path.join(cdir, 'readings.json'), encoding='utf-8')).values():
    for x in lst:
        for e in x['ex']: words.add(e['t'])
for line in open(os.path.join(cdir, 'base', 'glossary.txt'), encoding='utf-8'):
    if '|' in line and not line.startswith('#'): words.add(line.split('|')[0].strip())
kata = lambda s: ''.join(chr(ord(ch) - 0x60) if 'ァ' <= ch <= 'ヶ' else ch for ch in s)
out = {}
for w in sorted(words):
    rs = set()
    for kid, seq in db.execute('select ID, idseq from Kanji where text=?', (w,)):
        for nid, r in db.execute('select ID, text from Kana where idseq=? and nokanji=0', (seq,)):
            restr = [t for (t,) in db.execute('select text from KNR where kid=?', (nid,))]
            if not restr or w in restr: rs.add(kata(r))
    if len(rs) > 1: out[w] = sorted(rs)
json.dump(out, open(os.path.join(cdir, 'alts.json'), 'w', encoding='utf-8'), ensure_ascii=False, separators=(',', ':'))
print(len(words), 'words,', len(out), 'with several readings')
