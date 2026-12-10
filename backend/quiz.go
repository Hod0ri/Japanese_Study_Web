package main

// 한자 문제 만들기: 뜻·한자 고르기·읽기·단어 고르기·문장 빈칸·쓰기
import (
	"math"
	"regexp"
	"sort"
	"strings"
)

type M = map[string]any

type QOpt struct {
	Avoid string
	Key   string
	First bool
}

// KStage: 한자별 단계 { m 뜻, r 핵심 읽기 중 최저, w 틀린 수, rd 읽기별 단계 }
type KStage struct {
	M  int
	R  int
	W  int
	Rd map[string]int
}

var voice = map[rune]rune{'か': 'が', 'き': 'ぎ', 'く': 'ぐ', 'け': 'げ', 'こ': 'ご', 'さ': 'ざ', 'し': 'じ', 'す': 'ず', 'せ': 'ぜ', 'そ': 'ぞ', 'た': 'だ', 'ち': 'ぢ', 'つ': 'づ', 'て': 'で', 'と': 'ど', 'は': 'ば', 'ひ': 'び', 'ふ': 'ぶ', 'へ': 'べ', 'ほ': 'ぼ'}
var unvoice = func() map[rune]rune {
	m := map[rune]rune{}
	for a, b := range voice {
		m[b] = a
	}
	return m
}()

var reKutsuchi = regexp.MustCompile(`[くつち]`)

func containsRune(set string, r rune) bool { return strings.ContainsRune(set, r) }

/** 읽기 오답 후보 (한자 퀴즈용): 첫 글자 탁음, 촉음, 장음, 요음 */
func kReadingVariants(r string) []string {
	out := NewSet()
	rs := []rune(r)
	if len(rs) == 0 {
		return nil
	}
	if v, ok := voice[rs[0]]; ok {
		out.Add(string(v) + string(rs[1:]))
	}
	if v, ok := unvoice[rs[0]]; ok {
		out.Add(string(v) + string(rs[1:]))
	}
	if strings.Contains(r, "っ") {
		out.Add(strings.Replace(r, "っ", "く", 1))
	} else if len(rs) > 2 && reKutsuchi.MatchString(string(rs[1:len(rs)-1])) {
		// (.)[くつち](?=[か…ぽ]) 의 첫 자리 → っ
		res := r
		for i := 1; i+1 < len(rs); i++ {
			if containsRune("くつち", rs[i]) && containsRune("かきくけこさしすせそたちつてとぱぴぷぺぽ", rs[i+1]) {
				x := append([]rune{}, rs...)
				x[i] = 'っ'
				res = string(x)
				break
			}
		}
		out.Add(res)
	}
	if strings.Contains(r, "う") {
		out.Add(strings.Replace(r, "う", "", 1))
	} else {
		for i, ch := range rs {
			if containsRune("おこそとのほもよろご", ch) {
				out.Add(string(rs[:i+1]) + "う" + string(rs[i+1:]))
				break
			}
		}
	}
	if strings.Contains(r, "ゅ") {
		out.Add(strings.Replace(r, "ゅ", "ゆ", 1))
	}
	if strings.Contains(r, "ょ") {
		out.Add(strings.Replace(r, "ょ", "よ", 1))
	}
	out.Delete(r)
	return out.Values()
}

func pickOne[T any](arr []T, rng Rng) T {
	return arr[int(math.Floor(rng()*float64(len(arr))))]
}

func containsStr(a []string, x string) bool {
	for _, y := range a {
		if y == x {
			return true
		}
	}
	return false
}
func containsInt(a []int, x int) bool {
	for _, y := range a {
		if y == x {
			return true
		}
	}
	return false
}

type Quiz struct {
	content    *Content
	all        []*Kanji
	knownWords map[string]bool
	hunCache   map[int]map[string]bool
}

func makeQuiz(c *Content) *Quiz {
	q := &Quiz{content: c, all: c.Data.Kanji, knownWords: map[string]bool{}, hunCache: map[int]map[string]bool{}}
	// 내용에 나오는 단어 표기 전부: 빈칸에 오답 한자를 넣었을 때 진짜 단어가 되는지 본다
	for _, k := range q.all {
		for _, w := range k.Words {
			q.knownWords[w.T] = true
		}
		for _, x := range k.Readings {
			for _, e := range x.Ex {
				q.knownWords[e.T] = true
			}
		}
		// 훈의 뜻 부분(마지막 음을 뺀 말): '집 가' → '집'
		hw := map[string]bool{}
		for _, h := range k.Hun {
			f := strings.Fields(h)
			if len(f) > 1 {
				hw[strings.Join(f[:len(f)-1], " ")] = true
			}
		}
		q.hunCache[k.ID] = hw
	}
	for _, w := range c.Data.Words {
		q.knownWords[w.T] = true
	}
	return q
}

// 뜻이 겹치는 한자는 서로 오답으로 쓰지 않는다
func (q *Quiz) meanClash(a, b *Kanji) bool {
	A := q.hunCache[a.ID]
	for w := range q.hunCache[b.ID] {
		if A[w] {
			return true
		}
	}
	return false
}

func (q *Quiz) pickOthers(k *Kanji, rng Rng, filter func(*Kanji) bool) []*Kanji {
	pool := []*Kanji{}
	seen := map[int]bool{k.ID: true}
	add := func(id int) {
		if seen[id] {
			return
		}
		o := q.content.ByID[id]
		if o == nil || (filter != nil && !filter(o)) {
			return
		}
		seen[id] = true
		pool = append(pool, o)
	}
	for _, id := range k.Similar {
		add(id)
	}
	if k.Lesson != 0 {
		if l := q.content.LessonByID[k.Lesson]; l != nil {
			for _, id := range l.Kanji {
				add(id)
			}
		}
	}
	sh := shuffle(q.all, rng)
	if len(sh) > 40 {
		sh = sh[:40]
	}
	for _, o := range sh {
		add(o.ID)
	}
	return pool
}

/** 오답 보기 n개: 겹치지 않는 값만 (부족하면 무작위 한자에서 더) */
func (q *Quiz) distinct(k *Kanji, n int, rng Rng, filter func(*Kanji) bool, val func(*Kanji) string) []string {
	out := []string{}
	seen := map[string]bool{val(k): true}
	take := func(o *Kanji) {
		v := val(o)
		if len(out) < n && !seen[v] && filter(o) {
			seen[v] = true
			out = append(out, v)
		}
	}
	for _, o := range q.pickOthers(k, rng, filter) {
		take(o)
	}
	if len(out) < n {
		for _, o := range shuffle(q.all, rng) {
			if len(out) >= n {
				break
			}
			if o.ID != k.ID {
				take(o)
			}
		}
	}
	return out
}

func finish(q M, correct string, wrongs []string, rng Rng) M {
	uniq := NewSet(wrongs...)
	uniq.Delete(correct)
	ws := uniq.Values()
	if len(ws) > 3 {
		ws = ws[:3]
	}
	choices := shuffle(append([]string{correct}, ws...), rng)
	q["choices"] = choices
	for i, c := range choices {
		if c == correct {
			q["answer"] = i
		}
	}
	return q
}

func (q *Quiz) meaning(k *Kanji, rng Rng) M {
	wrong := q.distinct(k, 3, rng, func(o *Kanji) bool { return !q.meanClash(k, o) }, func(o *Kanji) string { return o.Hun[0] })
	return finish(M{"type": "meaning", "card": "meaning", "kanji": k.ID, "prompt": M{"c": k.C}}, k.Hun[0], wrong, rng)
}

func (q *Quiz) kanjiFromMeaning(k *Kanji, rng Rng) M {
	wrong := q.distinct(k, 3, rng, func(o *Kanji) bool { return !q.meanClash(k, o) }, func(o *Kanji) string { return o.C })
	return finish(M{"type": "kanji", "card": "meaning", "kanji": k.ID, "prompt": M{"hun": k.Hun[0]}}, k.C, wrong, rng)
}

/** 다른 단어 읽기 중 정답과 모양이 비슷한 것 (오답 보충용) */
func (q *Quiz) similarReadings(k *Kanji, correct string, rng Rng) []string {
	cr := []rune(correct)
	sim := func(r string) float64 {
		rr := []rune(r)
		p := 0
		for p < len(rr) && p < len(cr) && rr[p] == cr[p] {
			p++
		}
		s := 0
		for s < len(rr) && s < len(cr) && rr[len(rr)-1-s] == cr[len(cr)-1-s] {
			s++
		}
		return float64(min(p, 2)+min(s, 2)) - math.Abs(float64(len(rr)-len(cr)))*0.7 + rng()*0.8
	}
	cands := NewSet()
	for _, o := range q.pickOthers(k, rng, nil) {
		for _, x := range o.Readings {
			for _, e := range x.Ex {
				if !strings.Contains(e.T, k.C) {
					cands.Add(e.R)
				}
			}
		}
	}
	type sc struct {
		r string
		s float64
	}
	list := []sc{}
	for _, r := range cands.Values() {
		if r != correct {
			list = append(list, sc{r, sim(r)})
		}
	}
	sort.SliceStable(list, func(a, b int) bool { return list[a].s > list[b].s })
	out := make([]string, len(list))
	for i, x := range list {
		out[i] = x.r
	}
	return out
}

/** 예시 고르기: 뜻이 있는 앞쪽 예시 우선, avoid 단어는 피한다 */
func exampleOf(x *Reading, rng Rng, avoid string, first bool) ReadEx {
	if first && len(x.Ex) > 0 && x.Ex[0].T != avoid {
		return x.Ex[0]
	}
	pool := []ReadEx{}
	for i, e := range x.Ex {
		if i < 2 && e.T != avoid && (e.Ko != "" || e.Eum != "") {
			pool = append(pool, e)
		}
	}
	if len(pool) == 0 {
		for _, e := range x.Ex {
			if e.T != avoid {
				pool = append(pool, e)
			}
		}
	}
	if len(pool) == 0 {
		pool = x.Ex
	}
	return pickOne(pool, rng)
}

func exKo(e ReadEx) string {
	if e.Ko != "" {
		return e.Ko
	}
	if e.Eum != "" {
		return "한자음 " + e.Eum
	}
	return ""
}

func findReading(k *Kanji, key string) *Reading {
	for i := range k.Readings {
		if k.Readings[i].Key == key {
			return &k.Readings[i]
		}
	}
	return nil
}

/**
 * 읽기 문제: 단어의 읽는 법. 오답은 같은 한자의 '다른 읽기'로 바꿔 끼운 것을 우선한다.
 * 예) 学生(がくせい) → がくしょう, がくなま …
 */
func (q *Quiz) reading(k *Kanji, rng Rng, o QOpt) M {
	var keys []string
	if o.Key != "" && containsStr(k.Study, o.Key) {
		keys = []string{o.Key}
	} else if len(k.Study) > 0 {
		keys = k.Study
	} else {
		for _, x := range k.Readings {
			keys = append(keys, x.Key)
		}
	}
	x := findReading(k, pickOne(keys, rng))
	if x == nil {
		x = &k.Readings[0]
	}
	e := exampleOf(x, rng, o.Avoid, o.First)
	er := []rune(e.R)
	p0, ln := 0, len(er)
	if e.At != nil && len(e.At) == 2 {
		p0, ln = e.At[0], e.At[1]
	}
	pre, mid, post := rslice(e.R, 0, p0), rslice(e.R, p0, p0+ln), rslice(e.R, p0+ln, len(er))
	wrong := NewSet()
	if e.At != nil {
		others := []*Reading{}
		for i := range k.Readings {
			if k.Readings[i].Key != x.Key {
				others = append(others, &k.Readings[i])
			}
		}
		for _, y := range shuffle(others, rng) {
			cand := pre + y.Kana + post
			if cand != e.R {
				wrong.Add(cand)
			}
			if wrong.Size() >= 2 {
				break
			}
		}
	}
	for _, v := range kReadingVariants(mid) {
		if wrong.Size() < 3 {
			wrong.Add(pre + v + post)
		}
	}
	for _, v := range kReadingVariants(e.R) {
		if wrong.Size() < 3 {
			wrong.Add(v)
		}
	}
	for _, v := range q.similarReadings(k, e.R, rng) {
		if wrong.Size() >= 3 {
			break
		}
		wrong.Add(v)
	}
	wrong.Delete(e.R)
	// 같은 단어의 다른 맞는 읽기(四 し/よん 등)는 오답으로 쓰지 않는다
	ok := q.content.Alts[e.T]
	for _, r := range ok.Values() {
		wrong.Delete(r)
	}
	for _, v := range q.similarReadings(k, e.R, rng) {
		if wrong.Size() >= 3 {
			break
		}
		if !ok.Has(v) {
			wrong.Add(v)
		}
	}
	return finish(M{
		"type": "reading", "card": "r:" + x.Key, "kanji": k.ID,
		"prompt": M{"word": e.T, "ko": exKo(e), "hl": rindex(e.T, k.C), "key": x.Key, "rtype": x.Type},
	}, e.R, shuffle(wrong.Values(), rng), rng)
}

/** 읽기로 단어 고르기: 「生」을 セイ로 읽는 단어는? (같은 한자의 다른 읽기 단어가 오답) */
func (q *Quiz) pick(k *Kanji, rng Rng, o QOpt) M {
	keys := k.Study
	if o.Key != "" && containsStr(k.Study, o.Key) {
		keys = []string{o.Key}
	}
	if len(keys) == 0 {
		return q.reading(k, rng, o)
	}
	x := findReading(k, pickOne(keys, rng))
	if x == nil {
		return q.reading(k, rng, o)
	}
	e := exampleOf(x, rng, "", false)
	own := map[string]bool{}
	for _, z := range x.Ex {
		own[z.T] = true
	}
	wrong := []ReadEx{}
	others := []*Reading{}
	for i := range k.Readings {
		if k.Readings[i].Key != x.Key {
			others = append(others, &k.Readings[i])
		}
	}
	// 읽기가 여러 개인 단어(四: し/よん)는 오답으로 쓰지 않는다: 물어보는 읽기로도 읽힐 수 있어서
	for _, y := range shuffle(others, rng) {
		for _, z := range y.Ex {
			if own[z.T] || q.content.Alts[z.T].Size() > 1 {
				continue
			}
			dup := false
			for _, w := range wrong {
				if w.T == z.T {
					dup = true
				}
			}
			if dup {
				continue
			}
			wrong = append(wrong, z)
			break
		}
		if len(wrong) >= 3 {
			break
		}
	}
	if len(wrong) < 2 {
		return q.reading(k, rng, o)
	}
	ans := map[string]ReadEx{e.T: e}
	wt := []string{}
	for _, w := range wrong {
		ans[w.T] = w
		wt = append(wt, w.T)
	}
	res := finish(M{
		"type": "pick", "card": "r:" + x.Key, "kanji": k.ID,
		"prompt": M{"c": k.C, "key": x.Key, "rtype": x.Type, "okuri": x.Okuri},
	}, e.T, wt, rng)
	// 풀이용: 각 보기의 읽기와 뜻
	notes := []M{}
	for _, t := range res["choices"].([]string) {
		notes = append(notes, M{"r": ans[t].R, "ko": exKo(ans[t])})
	}
	res["notes"] = notes
	return res
}

/** 문장 빈칸: 대상 한자가 한 번만 나오는 예문에서, 빈칸에 넣어도 단어가 되지 않는 한자만 오답으로 */
func (q *Quiz) cloze(k *Kanji, rng Rng) M {
	count := func(s Sentence) int { return strings.Count(segText(s.Seg), k.C) }
	pool := []Sentence{}
	for _, s := range k.Sentences {
		if count(s) == 1 {
			pool = append(pool, s)
		}
	}
	if len(pool) == 0 {
		return q.meaning(k, rng)
	}
	sent := pool[int(math.Floor(rng()*float64(len(pool))))]
	seg := []Seg{}
	for _, s := range sent.Seg {
		i := strings.Index(s.T, k.C)
		if i >= 0 {
			pre, post := s.T[:i], s.T[i+len(k.C):]
			if pre != "" {
				seg = append(seg, Seg{T: pre})
			}
			seg = append(seg, Seg{Blank: true})
			if post != "" {
				seg = append(seg, Seg{T: post})
			}
		} else {
			seg = append(seg, s)
		}
	}
	// 빈칸 앞뒤로 이어지는 글자
	flat := segText(sent.Seg)
	at := rindex(flat, k.C)
	before, after := rslice(flat, max(0, at-3), at), rslice(flat, at+1, at+4)
	br, ar := []rune(before), []rune(after)
	makesWord := func(ch string) bool {
		for a := 0; a <= len(br); a++ {
			for b := 0; b <= len(ar); b++ {
				if a+b == 0 {
					continue
				}
				if q.knownWords[string(br[len(br)-a:])+ch+string(ar[:b])] {
					return true
				}
			}
		}
		return false
	}
	wrong := q.distinct(k, 3, rng, func(o *Kanji) bool { return !makesWord(o.C) && !q.meanClash(k, o) }, func(o *Kanji) string { return o.C })
	return finish(M{"type": "cloze", "card": "meaning", "kanji": k.ID, "prompt": M{"seg": seg, "ko": sent.Ko}}, k.C, wrong, rng)
}

/** 쓰기 문제: 뜻·핵심 읽기를 보고 쓴다. 채점은 클라이언트의 쓰기 패드가 한다 */
func writeQ(typ string, k *Kanji) M {
	reads := k.Core
	if len(reads) > 3 {
		reads = reads[:3]
	}
	if reads == nil {
		reads = []string{}
	}
	return M{"type": typ, "card": "meaning", "kanji": k.ID, "prompt": M{"hun": k.Hun[0], "reads": reads}, "choices": []string{}, "answer": -1}
}

func (q *Quiz) Make(typ string, kanjiID int, rng Rng, o QOpt) M {
	k := q.content.ByID[kanjiID]
	if k == nil {
		return nil
	}
	switch typ {
	case "meaning":
		return q.meaning(k, rng)
	case "kanji":
		return q.kanjiFromMeaning(k, rng)
	case "reading":
		return q.reading(k, rng, o)
	case "pick":
		return q.pick(k, rng, o)
	case "cloze":
		return q.cloze(k, rng)
	case "trace", "write":
		return writeQ(typ, k)
	}
	return nil
}

/**
 * 익힘 단계에 맞춰 문제를 고른다. 읽기 위주:
 * 가장 약한 학습 대상 읽기를 골라 읽기/단어 고르기 문제로 낸다. 뜻이 더 약하고 3단계 미만이면 뜻 문제.
 */
func (q *Quiz) ForStage(kanjiID int, st *KStage, rng Rng, exclude string, writing bool) M {
	k := q.content.ByID[kanjiID]
	if k == nil {
		return nil
	}
	m := 0
	rd := map[string]int{}
	if st != nil {
		m = st.M
		if st.Rd != nil {
			rd = st.Rd
		}
	}
	// 쓰기 문제(설정에서 켠 경우): 복습은 시험처럼 흐린 획 없이 보고 쓰기만
	if writing && exclude != "meaning" {
		if m >= 2 && rng() < 0.18 {
			return q.Make("write", kanjiID, rng, QOpt{})
		}
		if m == 1 && rng() < 0.12 {
			return q.Make("write", kanjiID, rng, QOpt{})
		}
	}
	keys := []string{}
	for _, key := range k.Study {
		if "r:"+key != exclude {
			keys = append(keys, key)
		}
	}
	weakest, ws := "", 99.0
	for _, key := range shuffle(keys, rng) {
		score := float64(rd[key])
		if !containsStr(k.Core, key) {
			score += 0.5
		}
		if score < ws {
			ws, weakest = score, key
		}
	}
	meaningOk := exclude != "meaning"
	if weakest == "" || (meaningOk && m < 2 && float64(m) < ws && rng() < 0.8) {
		if meaningOk || weakest == "" {
			return q.Make(pickOne([]string{"meaning", "kanji", "cloze"}, rng), kanjiID, rng, QOpt{})
		}
	}
	typ := "reading"
	if len(keys) >= 2 && rd[weakest] >= 1 && rng() < 0.35 {
		typ = "pick"
	}
	return q.Make(typ, kanjiID, rng, QOpt{Key: weakest})
}

/** 복습 문제: 아직 다 못 익힌 한자는 서로 다른 카드로 2문제(약한 읽기 우선), 익힌 한자는 1문제 */
func (q *Quiz) ReviewSet(kanjiID int, st *KStage, rng Rng, learned bool, writing bool) []M {
	q1 := q.ForStage(kanjiID, st, rng, "", writing)
	if q1 == nil {
		return []M{}
	}
	if learned {
		return []M{q1}
	}
	k := q.content.ByID[kanjiID]
	rd := map[string]int{}
	m := 0
	if st != nil {
		m = st.M
		if st.Rd != nil {
			rd = st.Rd
		}
	}
	weak := 0
	for _, key := range k.Study {
		if rd[key] < 2 {
			weak++
		}
	}
	if m < 2 {
		weak++
	}
	if weak < 2 {
		return []M{q1}
	}
	q2 := q.ForStage(kanjiID, st, rng, q1["card"].(string), writing)
	if q2 != nil && q2["card"] != q1["card"] {
		return []M{q1, q2}
	}
	return []M{q1}
}

/** 본학습 확인 퀴즈: 뜻 1문제 + 핵심 읽기마다 읽기 문제 */
func (q *Quiz) LessonSet(ids []int, rng Rng) []M {
	out := []M{}
	for _, id := range ids {
		k := q.content.ByID[id]
		if k == nil {
			continue
		}
		out = append(out, q.Make("meaning", id, rng, QOpt{}))
		for _, key := range k.Core {
			out = append(out, q.Make("reading", id, rng, QOpt{Key: key, First: true}))
		}
	}
	return out
}
