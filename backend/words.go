package main

// 단어 학습 (JLPT N5·N4 …): 한자 세트와 따로 도는 '오늘의 단어 세트'
//   - 카드: m(뜻) · r(읽기, 한자가 든 단어만) · w(쓰기, 쓸 수 있는 단어만)
//   - 익힘: 뜻 2단계 이상 + 읽기 2단계 이상(가나 단어는 뜻만)
//   - 세트: ① 복습(어제 배운 단어·오답·아직 못 익힌 단어) → ② 새 단어(카드 + 확인 퀴즈) → 완료
//   - 쓰기: 새 단어 카드·확인 퀴즈는 따라 쓰기(흐린 획), 복습은 보고 쓰기(흐린 획 없음)
//   - 하루 새 단어 수: 사용자 설정 1~20 (기본 5). 다 끝내면 같은 수만큼 더 배울 수 있다.
import (
	"encoding/json"
	"math"
	"regexp"
	"sort"
	"strings"
)

const (
	wordDailyDef = 5
	wordLearned  = 2
)

var wstep = []string{"review", "learn", "done"}

type WStage struct{ M, R, W, Wrong int }

type WRevItem struct {
	W   int    `json:"w"`
	Why string `json:"why"`
	N   int    `json:"n,omitempty"`
}

func wordDaily(u Row) int {
	if n := u.I("word_daily"); n != 0 {
		return n
	}
	return wordDailyDef
}

/** 단어별 단계 */
func wordStages(db *DB, userID int) map[int]*WStage {
	m := map[int]*WStage{}
	for _, r := range db.All("SELECT word_id, kind, stage, wrong FROM wcards WHERE user_id = ?", userID) {
		id := r.I("word_id")
		e := m[id]
		if e == nil {
			e = &WStage{}
			m[id] = e
		}
		switch r.S("kind") {
		case "m":
			e.M = r.I("stage")
		case "r":
			e.R = r.I("stage")
		case "w":
			e.W = r.I("stage")
		}
		e.Wrong += r.I("wrong")
	}
	return m
}

func wIsLearned(w *Word, e *WStage) bool {
	return e != nil && e.M >= wordLearned && (w.Kana || e.R >= wordLearned)
}

func wCardKinds(w *Word, writing bool) []string {
	out := []string{"m"}
	if !w.Kana {
		out = append(out, "r")
	}
	if writing && w.Writable {
		out = append(out, "w")
	}
	return out
}

func wCreateCards(db *DB, userID int, w *Word, writing bool) {
	for _, kind := range wCardKinds(w, writing) {
		db.Run("INSERT OR IGNORE INTO wcards (user_id, word_id, kind, updated) VALUES (?, ?, ?, ?)", userID, w.ID, kind, nowMs())
	}
}

func wApplyResults(db *DB, userID int, results []Result) {
	t := nowMs()
	for _, r := range results {
		c := db.Get("SELECT * FROM wcards WHERE user_id = ? AND word_id = ? AND kind = ?", userID, r.ID, r.Card)
		stage, wrong, lw, cs := c.I("stage"), c.I("wrong"), int64(c.I("last_wrong")), c.I("cstreak")
		if r.Ok {
			stage = min(5, stage+1)
			cs++
		} else {
			stage, wrong, lw, cs = 1, wrong+1, t, 0
		}
		if c == nil {
			db.Run("INSERT INTO wcards (user_id, word_id, kind, stage, wrong, last_wrong, cstreak, updated) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", userID, r.ID, r.Card, stage, wrong, lw, cs, t)
		} else {
			db.Run("UPDATE wcards SET stage = ?, wrong = ?, last_wrong = ?, cstreak = ?, updated = ? WHERE user_id = ? AND word_id = ? AND kind = ?", stage, wrong, lw, cs, t, userID, r.ID, r.Card)
		}
	}
}

/**
 * 다음에 배울 단어: 낮은 급수부터. 같은 급수에서는
 * 익힌 한자로만 된 단어 → 쉬운 한자(학년이 낮은 한자)로 된 단어 → 흔한 단어 순
 */
func nextWords(c *Ctx, u Row, n int, exclude map[int]bool) []int {
	started := map[int]bool{}
	for _, r := range c.db.All("SELECT DISTINCT word_id w FROM wcards WHERE user_id = ?", u.I("id")) {
		started[r.I("w")] = true
	}
	learnedK := learnedSet(c.db, u.I("id"))
	ready := func(w *Word) int {
		if len(w.Kanji) == 0 {
			return 1
		}
		for _, k := range w.Kanji {
			if !learnedK[k] {
				return 1
			}
		}
		return 0
	}
	// 한자 난이도 묶음: 가나 단어·1~2학년 한자 0, 3~4학년 1, 5~6학년 2, 중학 3
	tier := func(w *Word) int {
		t := 0
		for _, k := range w.Kanji {
			g := 8
			if kk := c.content.ByID[k]; kk != nil && kk.Grade != 0 {
				g = kk.Grade
			}
			x := 3
			switch {
			case g <= 2:
				x = 0
			case g <= 4:
				x = 1
			case g <= 6:
				x = 2
			}
			t = max(t, x)
		}
		return t
	}
	type cand struct {
		w           *Word
		ready, tier int
	}
	list := []cand{}
	for _, w := range c.content.Data.Words {
		if !started[w.ID] && !exclude[w.ID] {
			list = append(list, cand{w, ready(w), tier(w)})
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.w.Lv != b.w.Lv {
			return a.w.Lv > b.w.Lv
		}
		if a.ready != b.ready {
			return a.ready < b.ready
		}
		if a.tier != b.tier {
			return a.tier < b.tier
		}
		if a.w.Fq != b.w.Fq {
			return a.w.Fq < b.w.Fq
		}
		return a.w.ID < b.w.ID
	})
	out := []int{}
	for _, x := range firstN(list, n) {
		out = append(out, x.w.ID)
	}
	return out
}

func getWSet(db *DB, uid int, date string) Row {
	return db.Get("SELECT * FROM wsets WHERE user_id = ? AND date = ?", uid, date)
}

func wBuildSet(c *Ctx, u Row, date string) Row {
	db, content := c.db, c.content
	uid := u.I("id")
	if s := getWSet(db, uid, date); s != nil {
		return s
	}
	daily := wordDaily(u)
	goal := min(20, max(6, daily*2))
	review := []WRevItem{}
	used := map[int]bool{}
	add := func(w int, why string, n int) {
		if len(review) < goal && !used[w] && content.WordByID[w] != nil {
			review = append(review, WRevItem{W: w, Why: why, N: n})
			used[w] = true
		}
	}
	prev := db.Get("SELECT learned FROM wsets WHERE user_id = ? AND date < ? AND learned != '[]' ORDER BY date DESC LIMIT 1", uid, date)
	if prev != nil {
		for _, w := range firstN(jsonInts(prev.S("learned")), int(math.Ceil(float64(goal)/2))) {
			add(w, "yesterday", 0)
		}
	}
	for _, r := range db.All(`SELECT word_id w, SUM(wrong) n FROM wcards WHERE user_id = ? AND wrong > 0 AND cstreak < 3
      GROUP BY word_id ORDER BY n DESC, MAX(last_wrong) DESC`, uid) {
		add(r.I("w"), "wrong", r.I("n"))
	}
	st := wordStages(db, uid)
	for _, r := range db.All("SELECT word_id w, MAX(updated) up FROM wcards WHERE user_id = ? GROUP BY word_id ORDER BY up ASC", uid) {
		if w := content.WordByID[r.I("w")]; w != nil && !wIsLearned(w, st[r.I("w")]) {
			add(r.I("w"), "due", 0)
		}
	}
	words := nextWords(c, u, daily, nil)
	step := 2
	if len(review) > 0 {
		step = 0
	} else if len(words) > 0 {
		step = 1
	}
	db.Run("INSERT INTO wsets (user_id, date, review, words, step, started) VALUES (?, ?, ?, ?, ?, ?)", uid, date, toJSON(review), toJSON(words), step, nowMs())
	return getWSet(db, uid, date)
}

// ---------------- 문제 만들기 ----------------
var (
	hiraVoice = voice
	smallKana = map[rune]rune{'や': 'ゃ', 'ゆ': 'ゅ', 'よ': 'ょ', 'ゃ': 'や', 'ゅ': 'ゆ', 'ょ': 'よ'}
	reKata    = regexp.MustCompile(`[ァ-ヺ]`)
	reParens  = regexp.MustCompile(`\([^)]*\)`)
	reSense   = regexp.MustCompile(`[,;·]`)
)

const oRow = "おこそとのほもよろごぞどぼぽょ"

/** 읽기 오답 후보: 탁음·촉음·장음·요음만 살짝 다른 읽기 */
func wReadingVariants(r string) []string {
	out := NewSet()
	rs := []rune(r)
	sub := func(i int, x string, skip int) string { return string(rs[:i]) + x + string(rs[min(i+skip, len(rs)):]) }
	for i, ch := range rs {
		if v, ok := hiraVoice[ch]; ok {
			out.Add(sub(i, string(v), 1))
		}
		if v, ok := unvoice[ch]; ok {
			out.Add(sub(i, string(v), 1))
		}
		if v, ok := smallKana[ch]; ok {
			out.Add(sub(i, string(v), 1))
		}
		if ch == 'っ' {
			out.Add(sub(i, "", 1))
		}
		if ch == 'う' && i > 0 && containsRune(oRow, rs[i-1]) {
			out.Add(sub(i, "", 1))
		}
		if containsRune(oRow, ch) && i < len(rs)-1 && rs[i+1] != 'う' {
			out.Add(string(rs[:i+1]) + "う" + string(rs[i+1:]))
		}
		if containsRune("かきくけこさしすせそたちつてとぱぴぷぺぽ", ch) && i > 0 && rs[i-1] != 'っ' && rs[i-1] != 'ん' {
			out.Add(string(rs[:i]) + "っ" + string(rs[i:]))
		}
	}
	out.Delete(r)
	return out.Values()
}

/** 단어의 겉모양 묶음: 동사·い형용사·한자어·가나어 (오답을 비슷한 모양에서 고른다) */
func shape(w *Word) string {
	if w.Kana {
		if reKata.MatchString(w.T) {
			return "kata"
		}
		return "kana"
	}
	last := lastRune(w.T)
	if last == "い" && rlen(w.T) >= 2 {
		return "adj"
	}
	if strings.Contains("うくぐすつぬぶむる", last) && last != "" {
		return "verb"
	}
	return "noun"
}

type WQuiz struct {
	content *Content
	W       []*Word
	byShape map[string][]*Word
	senses  map[int]map[string]bool
	readsOf map[string]map[string]bool
}

func makeWordQuiz(c *Content) *WQuiz {
	q := &WQuiz{content: c, W: c.Data.Words, byShape: map[string][]*Word{}, senses: map[int]map[string]bool{}, readsOf: map[string]map[string]bool{}}
	for _, w := range q.W {
		s := shape(w)
		q.byShape[s] = append(q.byShape[s], w)
		// 뜻의 핵심 낱말 (괄호 풀이를 빼고 쉼표로 나눔): 뜻이 겹치는 단어는 서로 오답으로 쓰지 않는다
		set := map[string]bool{}
		for _, x := range reSense.Split(reParens.ReplaceAllString(w.Ko, ""), -1) {
			if x = strings.TrimSpace(x); x != "" {
				set[x] = true
			}
		}
		q.senses[w.ID] = set
		// 같은 표기의 모든 읽기 (十: じゅう·とお)
		if q.readsOf[w.T] == nil {
			q.readsOf[w.T] = map[string]bool{}
		}
		q.readsOf[w.T][w.R] = true
	}
	return q
}

func (q *WQuiz) sameSound(w, x *Word) bool { return x.R == w.R || q.readsOf[x.T][w.R] }
func (q *WQuiz) overlap(a, b *Word) bool {
	A := q.senses[a.ID]
	for x := range q.senses[b.ID] {
		if A[x] {
			return true
		}
	}
	return false
}

/** 비슷한 단어 n개 (같은 모양 → 같은 급수 → 글자 수 비슷) */
func (q *WQuiz) similar(w *Word, n int, rng Rng, ok func(*Word) bool) []*Word {
	if ok == nil {
		ok = func(*Word) bool { return true }
	}
	src := q.byShape[shape(w)]
	if src == nil {
		src = q.W
	}
	type sc struct {
		s float64
		x *Word
	}
	pool := []sc{}
	wl := rlen(w.T)
	for _, x := range src {
		if x.ID != w.ID && x.Ko != w.Ko && x.T != w.T && !q.sameSound(w, x) && x.Aff == "" && !q.overlap(w, x) && ok(x) {
			s := math.Abs(float64(rlen(x.T)-wl))*0.6 + rng()*1.2
			if x.Lv != w.Lv {
				s++
			}
			pool = append(pool, sc{s, x})
		}
	}
	sort.SliceStable(pool, func(i, j int) bool { return pool[i].s < pool[j].s })
	out := []*Word{}
	for _, p := range firstN(pool, n) {
		out = append(out, p.x)
	}
	if len(out) < n {
		for _, x := range shuffle(q.W, rng) {
			if len(out) >= n {
				break
			}
			in := false
			for _, y := range out {
				if y == x {
					in = true
				}
			}
			if x.ID != w.ID && x.Ko != w.Ko && !q.sameSound(w, x) && !q.overlap(w, x) && !in && ok(x) {
				out = append(out, x)
			}
		}
	}
	return out
}

func wFinish(base M, correct string, wrongs []string, rng Rng) M {
	seen := map[string]bool{correct: true}
	ws := []string{}
	for _, x := range wrongs {
		if !seen[x] && len(ws) < 3 {
			seen[x] = true
			ws = append(ws, x)
		}
	}
	choices := shuffle(append([]string{correct}, ws...), rng)
	base["choices"] = choices
	for i, c := range choices {
		if c == correct {
			base["answer"] = i
		}
	}
	return base
}

func wBase(w *Word, typ, card string) M { return M{"type": typ, "card": card, "word": w.ID} }

func kos(ws []*Word) []string {
	out := []string{}
	for _, x := range ws {
		out = append(out, x.Ko)
	}
	return out
}
func ts(ws []*Word) []string {
	out := []string{}
	for _, x := range ws {
		out = append(out, x.T)
	}
	return out
}

func (q *WQuiz) gen(typ string, w *Word, rng Rng) M {
	switch typ {
	case "wmeaning": // 단어 → 뜻
		r := w.R
		if w.Kana {
			r = ""
		}
		b := wBase(w, "wmeaning", "m")
		b["prompt"] = M{"t": w.T, "r": r}
		return wFinish(b, w.Ko, kos(q.similar(w, 6, rng, nil)), rng)
	case "wword": // 뜻 → 단어
		b := wBase(w, "wword", "m")
		b["prompt"] = M{"ko": w.Ko}
		return wFinish(b, w.T, ts(q.similar(w, 6, rng, nil)), rng)
	case "wreading": // 단어 → 읽기
		ok := NewSet(w.R)
		for _, r := range q.content.Alts[w.T].Values() {
			ok.Add(r)
		}
		wr := []string{}
		for _, v := range shuffle(wReadingVariants(w.R), rng) {
			if !ok.Has(v) {
				wr = append(wr, v)
			}
		}
		// 다른 단어의 읽기: 글자 수가 같고 가나 하나 이상을 함께 쓰는 것
		wlen := rlen(w.R)
		for _, x := range q.similar(w, 8, rng, func(x *Word) bool {
			if x.Kana || rlen(x.R) != wlen {
				return false
			}
			for _, ch := range x.R {
				if strings.ContainsRune(w.R, ch) {
					return true
				}
			}
			return false
		}) {
			if !ok.Has(x.R) {
				wr = append(wr, x.R)
			}
		}
		// 그래도 모자라면 글자 수가 비슷한 아무 단어의 읽기
		if NewSet(wr...).Size() < 3 {
			for _, x := range q.similar(w, 12, rng, func(x *Word) bool { d := rlen(x.R) - wlen; return d >= -1 && d <= 1 }) {
				if !ok.Has(x.R) {
					wr = append(wr, x.R)
				}
			}
		}
		b := wBase(w, "wreading", "r")
		b["prompt"] = M{"t": w.T, "ko": w.Ko}
		return wFinish(b, w.R, wr, rng)
	case "wcloze": // 문장 빈칸에 들어갈 단어
		// 빈칸 밖에 같은 단어가 또 보이면 답이 드러나니 그런 예문은 쓰지 않는다
		ok := []Sentence{}
		for _, e := range w.Ex {
			var b strings.Builder
			for _, s := range e.Seg {
				if !s.HL {
					b.WriteString(s.T)
				}
			}
			if !strings.Contains(b.String(), w.T) {
				ok = append(ok, e)
			}
		}
		if len(ok) == 0 {
			return nil
		}
		e := ok[int(math.Floor(rng()*float64(len(ok))))]
		seg := []Seg{}
		blanked := false
		for _, s := range e.Seg {
			if s.HL {
				if !blanked {
					seg = append(seg, Seg{Blank: true})
					blanked = true
				}
				continue
			}
			seg = append(seg, s)
		}
		b := wBase(w, "wcloze", "m")
		b["prompt"] = M{"seg": seg, "ko": e.Ko}
		return wFinish(b, w.T, ts(q.similar(w, 6, rng, nil)), rng)
	case "wtrace", "wwrite": // 따라 쓰기 / 보고 쓰기: 단어 글자를 차례로
		if !w.Writable {
			return nil
		}
		b := wBase(w, typ, "w")
		b["prompt"] = M{"ko": w.Ko, "r": w.R}
		b["chars"] = runes(w.T)
		b["choices"] = []string{}
		b["answer"] = -1
		return b
	}
	return nil
}

func (q *WQuiz) Make(typ string, id int, rng Rng) M {
	w := q.content.WordByID[id]
	if w == nil {
		return nil
	}
	if x := q.gen(typ, w, rng); x != nil {
		return x
	}
	return q.gen("wmeaning", w, rng)
}

/** 새 단어 확인 퀴즈: 뜻 + 읽기 + 따라 쓰기 */
func (q *WQuiz) LearnSet(ids []int, rng Rng, writing bool) []M {
	out := []M{}
	for _, id := range ids {
		w := q.content.WordByID[id]
		if w == nil {
			continue
		}
		t := "wword"
		if rng() < 0.5 {
			t = "wmeaning"
		}
		out = append(out, q.Make(t, id, rng))
		if !w.Kana {
			out = append(out, q.Make("wreading", id, rng))
		}
		if writing && w.Writable {
			out = append(out, q.Make("wtrace", id, rng))
		}
	}
	clean := []M{}
	for _, x := range out {
		if x != nil {
			clean = append(clean, x)
		}
	}
	return shuffle(clean, rng)
}

/** 복습: 단어마다 약한 카드 위주로 1~2문제 */
func (q *WQuiz) ReviewSet(id int, e *WStage, rng Rng, writing bool) []M {
	w := q.content.WordByID[id]
	if w == nil {
		return []M{}
	}
	if e == nil {
		e = &WStage{}
	}
	mType := func() string {
		if len(w.Ex) > 0 && rng() < 0.4 {
			return "wcloze"
		}
		if rng() < 0.5 {
			return "wmeaning"
		}
		return "wword"
	}
	out := []M{}
	needR := !w.Kana && e.R < wordLearned
	if e.M < wordLearned || !needR {
		out = append(out, q.Make(mType(), id, rng))
	}
	if !w.Kana && (needR || rng() < 0.5) {
		out = append(out, q.Make("wreading", id, rng))
	}
	// 복습의 쓰기는 시험처럼 흐린 획 없이 (따라 쓰기는 새 단어를 배울 때만)
	if writing && w.Writable && e.M >= 1 && len(out) < 2 && rng() < 0.5 {
		out = append(out, q.Make("wwrite", id, rng))
	}
	if len(out) == 0 {
		out = append(out, q.Make(mType(), id, rng))
	}
	clean := []M{}
	for _, x := range out {
		if x != nil {
			clean = append(clean, x)
		}
	}
	return clean
}

// ---------------- 화면용 ----------------
func parseWReview(s string) []WRevItem {
	out := []WRevItem{}
	json.Unmarshal([]byte(s), &out)
	return out
}

func wSetInfo(c *Ctx, u Row, s Row, date string) M {
	more := false
	if s.I("step") == 2 {
		more = len(nextWords(c, u, 1, nil)) > 0
	}
	return M{"date": date, "step": wstep[s.I("step")], "review": parseWReview(s.S("review")), "words": jsonInts(s.S("words")),
		"learned": jsonInts(s.S("learned")), "daily": wordDaily(u), "more": more}
}

func wPayload(c *Ctx, u Row, s Row, date string) M {
	info := wSetInfo(c, u, s, date)
	uid := u.I("id")
	st := wordStages(c.db, uid)
	writing := u.Null("writing") || u.I("writing") != 0
	rng := seededRng(sprintf("%d:%s:wr", uid, date))
	rq := []M{}
	for _, r := range info["review"].([]WRevItem) {
		for _, x := range c.wquiz.ReviewSet(r.W, st[r.W], rng, writing) {
			rq = append(rq, withWhy(x, r.Why, r.N))
		}
	}
	info["reviewQuestions"] = rq
	learned := info["learned"].([]int)
	todo := []int{}
	for _, id := range info["words"].([]int) {
		if !containsInt(learned, id) {
			todo = append(todo, id)
		}
	}
	info["todo"] = todo
	info["learnQuiz"] = c.wquiz.LearnSet(todo, seededRng(sprintf("%d:%s:wl:%d", uid, date, len(learned))), writing)
	if s.I("step") == 2 {
		seconds := 0
		if s.I("done_at") != 0 {
			seconds = int(math.Round(float64(s.I("done_at")-s.I("started")) / 1000))
		}
		info["summary"] = M{"reviewCorrect": s.I("review_correct"), "reviewTotal": s.I("review_total"), "learned": learned, "seconds": seconds}
	} else {
		info["summary"] = nil
	}
	return info
}

func levelStats(c *Ctx, u Row) []M {
	st := wordStages(c.db, u.I("id"))
	type lv struct{ lv, total, learned, learning int }
	m := map[int]*lv{}
	for _, w := range c.content.Data.Words {
		o := m[w.Lv]
		if o == nil {
			o = &lv{lv: w.Lv}
			m[w.Lv] = o
		}
		o.total++
		e := st[w.ID]
		if wIsLearned(w, e) {
			o.learned++
		} else if e != nil {
			o.learning++
		}
	}
	list := []*lv{}
	for _, o := range m {
		list = append(list, o)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].lv > list[j].lv })
	out := []M{}
	for _, o := range list {
		out = append(out, M{"lv": o.lv, "total": o.total, "learned": o.learned, "learning": o.learning})
	}
	return out
}

var wordRoutes = map[string]func(*Ctx) any{
	"GET /api/words/today": func(c *Ctx) any {
		u := c.need()
		date := today(u.S("tz"))
		return wPayload(c, u, wBuildSet(c, u, date), date)
	},

	"POST /api/words/step": func(c *Ctx) any {
		u := c.need()
		uid := u.I("id")
		date := today(u.S("tz"))
		s := wBuildSet(c, u, date)
		step, _ := c.body["step"].(string)
		if wstep[s.I("step")] != step {
			panic(bad("이미 끝났거나 아직 차례가 아닌 단계예요.", "step"))
		}
		results := []Result{}
		for _, v := range firstN(arr(c.body["results"]), 300) {
			r, ok := parseResult(v, "word")
			w := c.content.WordByID[r.ID]
			if !ok || w == nil || (r.Card != "m" && r.Card != "r" && r.Card != "w") {
				panic(bad("잘못된 결과예요."))
			}
			if (r.Card == "r" && w.Kana) || (r.Card == "w" && !w.Writable) {
				continue
			}
			results = append(results, r)
		}
		writing := u.Null("writing") || u.I("writing") != 0
		c.db.Tx(func() {
			switch step {
			case "review":
				first := map[int]bool{}
				for _, r := range results {
					if _, ok := first[r.ID]; !ok {
						first[r.ID] = r.Ok
					}
				}
				inReview := map[int]bool{}
				for _, x := range parseWReview(s.S("review")) {
					inReview[x.W] = true
				}
				rs := []Result{}
				for _, r := range results {
					if inReview[r.ID] {
						rs = append(rs, r)
					}
				}
				wApplyResults(c.db, uid, rs)
				learned := jsonInts(s.S("learned"))
				todo := 0
				for _, id := range jsonInts(s.S("words")) {
					if !containsInt(learned, id) {
						todo++
					}
				}
				next := 2
				if todo > 0 {
					next = 1
				}
				correct := 0
				for _, ok := range first {
					if ok {
						correct++
					}
				}
				c.db.Run("UPDATE wsets SET step = ?, review_correct = ?, review_total = ? WHERE user_id = ? AND date = ?", next, correct, len(first), uid, date)
			case "learn":
				learned := jsonInts(s.S("learned"))
				todo := []int{}
				for _, id := range jsonInts(s.S("words")) {
					if !containsInt(learned, id) {
						todo = append(todo, id)
					}
				}
				sentStr := intsJoin(todo)
				if v, has := c.body["words"]; has {
					a, isArr := v.([]any)
					if isArr {
						parts := []string{}
						for _, x := range a {
							n, ok := numInt(x)
							if !ok {
								parts = append(parts, "NaN")
							} else {
								parts = append(parts, itoa(n))
							}
						}
						sentStr = strings.Join(parts, ",")
					}
				}
				if sentStr != intsJoin(todo) {
					panic(bad("단어 목록이 바뀌었어요. 다시 열어 주세요."))
				}
				for _, id := range todo {
					wCreateCards(c.db, uid, c.content.WordByID[id], writing)
				}
				rs := []Result{}
				for _, r := range results {
					if containsInt(todo, r.ID) {
						rs = append(rs, r)
					}
				}
				wApplyResults(c.db, uid, rs)
				c.db.Run("UPDATE wsets SET step = 2, learned = ? WHERE user_id = ? AND date = ?", toJSON(append(learned, todo...)), uid, date)
			}
			after := getWSet(c.db, uid, date)
			if after.I("step") == 2 && after.I("done_at") == 0 {
				c.db.Run("UPDATE wsets SET done_at = ? WHERE user_id = ? AND date = ?", nowMs(), uid, date)
				markGoal(c, u, date)
			}
		})
		if len(results) > 0 {
			correct := 0
			for _, r := range results {
				if r.Ok {
					correct++
				}
			}
			c.db.Run(`INSERT INTO daily (user_id, date, answered, correct) VALUES (?, ?, ?, ?)
        ON CONFLICT(user_id, date) DO UPDATE SET answered = answered + excluded.answered, correct = correct + excluded.correct`,
				uid, date, len(results), correct)
		}
		return wPayload(c, u, getWSet(c.db, uid, date), date)
	},

	/** 오늘 세트를 끝낸 뒤 새 단어 더 배우기 (하루 설정 수만큼) */
	"POST /api/words/more": func(c *Ctx) any {
		u := c.need()
		uid := u.I("id")
		date := today(u.S("tz"))
		s := wBuildSet(c, u, date)
		if s.I("step") != 2 {
			panic(bad("오늘의 단어 세트를 먼저 끝내 주세요."))
		}
		words := jsonInts(s.S("words"))
		if len(words) >= 100 {
			panic(bad("오늘은 충분히 배웠어요. 내일 또 해요."))
		}
		ex := map[int]bool{}
		for _, w := range words {
			ex[w] = true
		}
		more := nextWords(c, u, wordDaily(u), ex)
		if len(more) == 0 {
			panic(bad("더 배울 단어가 없어요."))
		}
		c.db.Run("UPDATE wsets SET words = ?, step = 1 WHERE user_id = ? AND date = ?", toJSON(append(words, more...)), uid, date)
		return wPayload(c, u, getWSet(c.db, uid, date), date)
	},

	/** 홈 카드용 요약 */
	"GET /api/words/home": func(c *Ctx) any {
		u := c.need()
		date := today(u.S("tz"))
		info := wSetInfo(c, u, wBuildSet(c, u, date), date)
		info["levels"] = levelStats(c, u)
		return info
	},

	/** 단어 목록(급수별)과 진행 상태 */
	"GET /api/words/progress": func(c *Ctx) any {
		u := c.need()
		out := M{}
		for id, e := range wordStages(c.db, u.I("id")) {
			if w := c.content.WordByID[id]; w != nil {
				l := 0
				if wIsLearned(w, e) {
					l = 1
				}
				out[itoa(id)] = []int{e.M, e.R, e.W, e.Wrong, l}
			}
		}
		return M{"cards": out, "levels": levelStats(c, u)}
	},
}
