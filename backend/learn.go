package main

// 오늘의 세트(복습→본학습→예습), 결과 반영, 스트릭, 배지, 홈·경로·기록
import (
	"encoding/json"
	"math"
	"sort"
	"strings"
)

var goalCount = map[string]int{"light": 8, "normal": 12, "hard": 20}
var stepName = []string{"review", "lesson", "preview", "done"}

const (
	unlockLearned = 192
	unlockExams   = 2
	themeBase     = 1000 // 주제 레슨 번호 = 1000 + 주제 id
	setSize       = 5
)

type badgeDef struct{ id, name string }

var badgeList = []badgeDef{
	{"grade1", "1학년 한자 완료"},
	{"grade2", "2학년 한자 완료"},
	{"advanced", "응용 단계 진입"},
	{"streak7", "연속 7일"},
	{"streak30", "연속 30일"},
	{"streak100", "연속 100일"},
	{"first_s", "첫 秀"},
	{"a4", "꾸준한 수험생"},
}

func badgeName(id string) string {
	for _, b := range badgeList {
		if b.id == id {
			return b.name
		}
	}
	return ""
}
func allBadges() M {
	m := M{}
	for _, b := range badgeList {
		m[b.id] = b.name
	}
	return m
}

// RevItem: 복습 목록 한 줄 {k 한자 id, why 이유, n 틀린 수}
type RevItem struct {
	K   int    `json:"k"`
	Why string `json:"why"`
	N   int    `json:"n,omitempty"`
}

func parseReview(s string) []RevItem {
	out := []RevItem{}
	json.Unmarshal([]byte(s), &out)
	return out
}

func goalOf(u Row) int {
	if g, ok := goalCount[u.S("goal")]; ok {
		return g
	}
	return 12
}

/** 한자의 학습 대상 읽기 카드 종류 */
func readingKinds(k *Kanji) []string {
	out := []string{}
	if k == nil {
		return out
	}
	for _, key := range k.Study {
		out = append(out, "r:"+key)
	}
	return out
}

/** 카드 행 → 한자별 단계 */
func stageMap(db *DB, userID int) map[int]*KStage {
	m := map[int]*KStage{}
	for _, r := range db.All("SELECT kanji_id, kind, stage, wrong FROM cards WHERE user_id = ?", userID) {
		id := r.I("kanji_id")
		e := m[id]
		if e == nil {
			e = &KStage{Rd: map[string]int{}}
			m[id] = e
		}
		kind := r.S("kind")
		if kind == "meaning" {
			e.M = r.I("stage")
		} else if strings.HasPrefix(kind, "r:") {
			e.Rd[kind[2:]] = r.I("stage")
		}
		e.W += r.I("wrong")
	}
	for id, e := range m {
		k := gContent.ByID[id]
		if k == nil || len(k.Core) == 0 {
			e.R = 0
			continue
		}
		mn := math.MaxInt
		for _, key := range k.Core {
			mn = min(mn, e.Rd[key])
		}
		e.R = mn
	}
	return m
}

func isLearnedStage(e *KStage) bool { return e != nil && e.M >= 2 && e.R >= 2 }

func learnedSet(db *DB, userID int) map[int]bool {
	out := map[int]bool{}
	for id, e := range stageMap(db, userID) {
		if isLearnedStage(e) {
			out[id] = true
		}
	}
	return out
}

/** 한자를 배우기 시작할 때 카드 만들기: 뜻 + 학습 대상 읽기마다 하나 */
func createCards(db *DB, userID, kanjiID int) {
	k := gContent.ByID[kanjiID]
	for _, kind := range append([]string{"meaning"}, readingKinds(k)...) {
		db.Run("INSERT OR IGNORE INTO cards (user_id, kanji_id, kind, updated) VALUES (?, ?, ?, ?)", userID, kanjiID, kind, nowMs())
	}
}

/**
 * 예전 'reading' 카드(한자당 하나) → 읽기별 카드로 옮긴다.
 * 콘텐츠가 바뀌어 학습 대상 읽기가 늘어난 한자도 여기서 빠진 카드를 채운다.
 */
func migrateCards(db *DB, content *Content) {
	t := nowMs()
	db.Tx(func() {
		for _, row := range db.All("SELECT * FROM cards WHERE kind = 'reading'") {
			k := content.ByID[row.I("kanji_id")]
			first := ""
			if k != nil {
				if len(k.Core) > 0 {
					first = k.Core[0]
				} else if len(k.Study) > 0 {
					first = k.Study[0]
				}
			}
			if first != "" {
				db.Run("INSERT OR IGNORE INTO cards (user_id, kanji_id, kind, stage, wrong, last_wrong, cstreak, updated) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
					row.I("user_id"), row.I("kanji_id"), "r:"+first, row.I("stage"), row.I("wrong"), row.I("last_wrong"), row.I("cstreak"), row.I("updated"))
			}
		}
		db.Exec("DELETE FROM cards WHERE kind = 'reading'")
		for _, p := range db.All("SELECT DISTINCT user_id u, kanji_id k FROM cards WHERE kind = 'meaning'") {
			for _, kind := range readingKinds(content.ByID[p.I("k")]) {
				db.Run("INSERT OR IGNORE INTO cards (user_id, kanji_id, kind, updated) VALUES (?, ?, ?, ?)", p.I("u"), p.I("k"), kind, t)
			}
		}
	})
}

func applyResults(db *DB, userID int, results []Result, date string, logReview bool) int {
	t := nowMs()
	correct := 0
	for _, r := range results {
		kind := "meaning"
		if strings.HasPrefix(r.Card, "r:") {
			k := gContent.ByID[r.ID]
			if k == nil || !containsStr(k.Study, r.Card[2:]) {
				continue
			}
			kind = r.Card
		}
		c := db.Get("SELECT * FROM cards WHERE user_id = ? AND kanji_id = ? AND kind = ?", userID, r.ID, kind)
		stage, wrong, lw, cs := c.I("stage"), c.I("wrong"), int64(c.I("last_wrong")), c.I("cstreak")
		if r.Ok {
			stage = min(5, stage+1)
			cs++
			correct++
		} else {
			stage, wrong, lw, cs = 1, wrong+1, t, 0
		}
		if c == nil {
			db.Run("INSERT INTO cards (user_id, kanji_id, kind, stage, wrong, last_wrong, cstreak, updated) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", userID, r.ID, kind, stage, wrong, lw, cs, t)
		} else {
			db.Run("UPDATE cards SET stage = ?, wrong = ?, last_wrong = ?, cstreak = ?, updated = ? WHERE user_id = ? AND kanji_id = ? AND kind = ?", stage, wrong, lw, cs, t, userID, r.ID, kind)
		}
		if logReview {
			db.Run("INSERT INTO review_log (user_id, kanji_id, ok, date, at) VALUES (?, ?, ?, ?, ?)", userID, r.ID, r.Ok, date, t)
		}
	}
	if len(results) > 0 {
		db.Run(`INSERT INTO daily (user_id, date, answered, correct) VALUES (?, ?, ?, ?)
      ON CONFLICT(user_id, date) DO UPDATE SET answered = answered + excluded.answered, correct = correct + excluded.correct`,
			userID, date, len(results), correct)
	}
	return correct
}

func lastWeekExamWrong(db *DB, userID int, date string) []int {
	prevWeek := addDays(weekStart(date), -7)
	ex := db.Get("SELECT items, answers FROM exams WHERE user_id = ? AND kind = 'weekly' AND week = ? AND status = 'submitted'", userID, prevWeek)
	out := []int{}
	if ex == nil {
		return out
	}
	items := parseItems(ex.S("items"))
	ans := parseAnswers(ex.S("answers"))
	for _, it := range items {
		if !answerOk(ans, it) && !containsInt(out, it.I("kanji")) {
			out = append(out, it.I("kanji"))
		}
	}
	return out
}

func lessonNo(content *Content, l *Lesson) int {
	n := 0
	for _, x := range content.Data.Lessons {
		if x.Grade == l.Grade && x.ID <= l.ID {
			n++
		}
	}
	return n
}

/** 세트에 저장된 레슨(본학습 'l' / 예습 'p')을 화면용 객체로 */
func setLesson(content *Content, s Row, which byte) M {
	id := s.I("lesson")
	snap := s.S("lk")
	if which == 'p' {
		id, snap = s.I("preview"), s.S("pk")
	}
	if id == 0 {
		return nil
	}
	kanji := jsonInts(snap)
	if id < themeBase {
		l := content.LessonByID[id]
		if l == nil {
			return nil
		}
		if len(kanji) == 0 {
			kanji = l.Kanji
		}
		no := lessonNo(content, l)
		return M{"id": id, "grade": l.Grade, "title": l.Title, "no": no, "kanji": kanji, "label": sprintf("%d학년 레슨 %d · %s", l.Grade, no, l.Title)}
	}
	t := content.ThemeByID[id-themeBase]
	if t == nil || len(kanji) == 0 {
		return nil
	}
	return M{"id": id, "theme": t.ID, "title": t.Title, "kanji": kanji, "label": "주제 · " + t.Title}
}

func lessonKanji(l M) []int {
	if l == nil {
		return nil
	}
	return l["kanji"].([]int)
}

func examPassCount(db *DB, userID int) int {
	return db.Get("SELECT COUNT(*) n FROM exams WHERE user_id = ? AND kind = 'weekly' AND status = 'submitted' AND grade IN ('S','A','B')", userID).I("n")
}

func g12Count(content *Content, learned map[int]bool) int {
	n := 0
	for _, k := range content.Data.Kanji {
		if k.Grade <= 2 && learned[k.ID] {
			n++
		}
	}
	return n
}

func isUnlocked(c *Ctx, u Row) bool {
	learned := learnedSet(c.db, u.I("id"))
	return g12Count(c.content, learned) >= unlockLearned && examPassCount(c.db, u.I("id")) >= unlockExams
}

/** 주제에서 아직 시작하지 않은 한자 (난이도 순) */
func themeRest(c *Ctx, u Row, t *Theme) []int {
	started := map[int]bool{}
	for _, r := range c.db.All("SELECT DISTINCT kanji_id k FROM cards WHERE user_id = ?", u.I("id")) {
		started[r.I("k")] = true
	}
	out := []int{}
	for _, k := range t.Kanji {
		if !started[k] {
			out = append(out, k)
		}
	}
	return out
}

/** 사용자가 고른 주제(다 배웠으면 남은 것이 있는 첫 주제) */
func currentTheme(c *Ctx, u Row) *Theme {
	if chosen := c.content.ThemeByID[u.I("theme")]; chosen != nil && len(themeRest(c, u, chosen)) > 0 {
		return chosen
	}
	for _, t := range c.content.Data.Themes {
		if len(themeRest(c, u, t)) > 0 {
			return t
		}
	}
	return nil
}

func getSet(db *DB, userID int, date string) Row {
	return db.Get("SELECT * FROM sets WHERE user_id = ? AND date = ?", userID, date)
}

func buildSet(c *Ctx, u Row, date string) Row {
	db, content := c.db, c.content
	uid := u.I("id")
	if s := getSet(db, uid, date); s != nil {
		return s
	}
	goal := goalOf(u)
	review := []RevItem{}
	used := map[int]bool{}
	prev := db.Get("SELECT lesson, lk, xk FROM sets WHERE user_id = ? AND date < ? AND ((step >= 2 AND lesson > 0) OR xk != '[]') ORDER BY date DESC LIMIT 1", uid, date)
	if prev != nil {
		// 전날 본학습 + 전날 추가 학습 (추가 학습이 있으면 목표의 2/3까지)
		ks := []int{}
		if prev.I("lesson") != 0 {
			ks = append(ks, lessonKanji(setLesson(content, prev, 'l'))...)
		}
		ks = append(ks, jsonInts(prev.S("xk"))...)
		cp := max(min(5, goal), min(len(ks), goal*2/3))
		for _, k := range ks {
			if content.ByID[k] == nil {
				continue
			}
			if len(review) >= cp {
				break
			}
			if used[k] {
				continue
			}
			review = append(review, RevItem{K: k, Why: "yesterday"})
			used[k] = true
		}
	}
	wrongRows := db.All(`SELECT kanji_id k, SUM(wrong) n, MAX(last_wrong) lw FROM cards
     WHERE user_id = ? AND wrong > 0 AND cstreak < 3 GROUP BY kanji_id ORDER BY n DESC, lw DESC`, uid)
	wrongN := map[int]int{}
	order := []int{}
	for _, r := range wrongRows {
		wrongN[r.I("k")] = r.I("n")
		if content.ByID[r.I("k")] != nil {
			order = append(order, r.I("k"))
		}
	}
	if weekday(date) <= 2 {
		ex := lastWeekExamWrong(db, uid, date)
		rest := []int{}
		for _, k := range order {
			if !containsInt(ex, k) {
				rest = append(rest, k)
			}
		}
		order = append(ex, rest...)
	}
	// 오답은 남는 칸의 절반 이상을 차지하지 않게 하고, 나머지는 아직 익히지 못한 한자(오래 안 본 순)로 채운다
	left := goal - len(review)
	wrongCap := max(left-left/3, 0)
	w := 0
	for _, k := range order {
		if len(review) >= goal || w >= wrongCap {
			break
		}
		if used[k] {
			continue
		}
		n := wrongN[k]
		if n == 0 {
			n = 1
		}
		review = append(review, RevItem{K: k, Why: "wrong", N: n})
		used[k] = true
		w++
	}
	if len(review) < goal {
		st := stageMap(db, uid)
		for _, r := range db.All("SELECT kanji_id k, MAX(updated) up FROM cards WHERE user_id = ? GROUP BY kanji_id ORDER BY up ASC", uid) {
			k := r.I("k")
			if isLearnedStage(st[k]) {
				continue
			}
			if len(review) >= goal {
				break
			}
			if used[k] || content.ByID[k] == nil {
				continue
			}
			review = append(review, RevItem{K: k, Why: "due"})
			used[k] = true
		}
	}
	lesson, preview := 0, 0
	lk, pk := []int{}, []int{}
	if nl := u.I("next_lesson"); nl <= content.LessonCount {
		lesson = nl
		lk = content.LessonByID[lesson].Kanji
		if lesson+1 <= content.LessonCount {
			preview = lesson + 1
			pk = content.LessonByID[preview].Kanji
		}
	} else if isUnlocked(c, u) {
		if t := currentTheme(c, u); t != nil {
			rest := themeRest(c, u, t)
			lesson = themeBase + t.ID
			lk = firstN(rest, 5)
			if len(rest) > 5 {
				pk = rest[5:min(10, len(rest))]
			}
			if len(pk) > 0 {
				preview = lesson
			}
		}
	}
	step := 0
	if len(review) == 0 {
		if lesson != 0 {
			step = 1
		} else {
			step = 3
		}
	}
	db.Run("INSERT INTO sets (user_id, date, review, lesson, preview, step, started, lk, pk) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		uid, date, toJSON(review), lesson, preview, step, nowMs(), toJSON(lk), toJSON(pk))
	return getSet(db, uid, date)
}

func displayStreak(u Row, date string) int {
	if u.Null("last_goal_date") || u.S("last_goal_date") == "" {
		return 0
	}
	d := diffDays(date, u.S("last_goal_date"))
	if d <= 1 {
		return u.I("streak")
	}
	if d-1 <= u.I("freezes") {
		return u.I("streak")
	}
	return 0
}

func updateStreak(db *DB, u Row, date string) {
	streak, best, freezes, last := u.I("streak"), u.I("best"), u.I("freezes"), u.S("last_goal_date")
	if last == date {
		return
	}
	if last == "" {
		streak = 1
	} else {
		d := diffDays(date, last)
		if d == 1 {
			streak++
		} else if d-1 <= freezes {
			frozeDays := d - 1
			freezes -= frozeDays
			for i := 1; i <= frozeDays; i++ {
				db.Run(`INSERT INTO daily (user_id, date, freeze_used) VALUES (?, ?, 1)
          ON CONFLICT(user_id, date) DO UPDATE SET freeze_used = 1`, u.I("id"), addDays(last, i))
			}
			streak++
		} else {
			streak = 1
		}
	}
	best = max(best, streak)
	if streak%7 == 0 {
		freezes = min(2, freezes+1)
	}
	db.Run("UPDATE users SET streak = ?, best = ?, freezes = ?, last_goal_date = ? WHERE id = ?", streak, best, freezes, date, u.I("id"))
}

/** 오늘 목표 달성(한자 세트나 단어 세트 중 하나라도 끝냄) → 스트릭·배지 */
func markGoal(c *Ctx, u Row, date string) []M {
	c.db.Run(`INSERT INTO daily (user_id, date, goal_met) VALUES (?, ?, 1)
    ON CONFLICT(user_id, date) DO UPDATE SET goal_met = 1`, u.I("id"), date)
	updateStreak(c.db, userByID(c.db, u.I("id")), date)
	return checkBadges(c, u)
}

func checkBadges(c *Ctx, u Row) []M {
	db, content := c.db, c.content
	uid := u.I("id")
	have := map[string]bool{}
	for _, r := range db.All("SELECT badge FROM badges WHERE user_id = ?", uid) {
		have[r.S("badge")] = true
	}
	fresh := userByID(db, uid)
	learned := learnedSet(db, uid)
	gradeAll := func(g int) bool {
		for _, k := range content.Data.Kanji {
			if k.Grade == g && !learned[k.ID] {
				return false
			}
		}
		return true
	}
	g12 := g12Count(content, learned)
	weekly := db.All("SELECT grade FROM exams WHERE user_id = ? AND kind = 'weekly' AND status = 'submitted' ORDER BY week DESC LIMIT 4", uid)
	cond := map[string]func() bool{
		"grade1":    func() bool { return gradeAll(1) },
		"grade2":    func() bool { return gradeAll(2) },
		"advanced":  func() bool { return g12 >= unlockLearned && examPassCount(db, uid) >= unlockExams },
		"streak7":   func() bool { return fresh.I("streak") >= 7 },
		"streak30":  func() bool { return fresh.I("streak") >= 30 },
		"streak100": func() bool { return fresh.I("streak") >= 100 },
		"first_s": func() bool {
			for _, w := range weekly {
				if w.S("grade") == "S" {
					return true
				}
			}
			return false
		},
		"a4": func() bool {
			if len(weekly) != 4 {
				return false
			}
			for _, w := range weekly {
				if g := w.S("grade"); g != "S" && g != "A" {
					return false
				}
			}
			return true
		},
	}
	got := []M{}
	for _, b := range badgeList {
		if !have[b.id] && cond[b.id]() {
			db.Run("INSERT INTO badges (user_id, badge, at) VALUES (?, ?, ?)", uid, b.id, nowMs())
			got = append(got, M{"id": b.id, "name": b.name})
		}
	}
	return got
}

// withWhy: 문제에 이유(why)와 틀린 수(n)를 붙인다
func withWhy(q M, why string, n int) M {
	out := M{}
	for k, v := range q {
		out[k] = v
	}
	out["why"] = why
	out["n"] = n
	return out
}

func setPayload(c *Ctx, u Row, s Row, date string) M {
	content, quiz := c.content, c.quiz
	uid := u.I("id")
	review := parseReview(s.S("review"))
	stages := stageMap(c.db, uid)
	writing := u.Null("writing") || u.I("writing") != 0
	rng := seededRng(sprintf("%d:%s:r", uid, date))
	reviewQ := []M{}
	for _, r := range review {
		if content.ByID[r.K] == nil {
			continue
		}
		for _, x := range quiz.ReviewSet(r.K, stages[r.K], rng, isLearnedStage(stages[r.K]), writing) {
			reviewQ = append(reviewQ, withWhy(x, r.Why, r.N))
		}
	}
	lesson := setLesson(content, s, 'l')
	lrng := seededRng(sprintf("%d:%s:l", uid, date))
	lessonQ := []M{}
	if lesson != nil {
		lessonQ = quiz.LessonSet(lessonKanji(lesson), lrng)
	}
	return M{
		"date":            date,
		"step":            stepName[s.I("step")],
		"review":          review,
		"reviewQuestions": reviewQ,
		"lesson":          nilIfEmpty(lesson),
		"lessonQuiz":      lessonQ,
		"preview":         nilIfEmpty(setLesson(content, s, 'p')),
		"reviewCorrect":   s.I("review_correct"),
		"reviewTotal":     s.I("review_total"),
		"sets":            setsInfo(u, s),
	}
}

// nilIfEmpty: nil M → JSON null (map 타입 nil 도 null 로 나가지만 any 로 감싸 분명히 한다)
func nilIfEmpty(m M) any {
	if m == nil {
		return nil
	}
	return m
}

/** 오늘의 세트 수: target 목표(0 = 아직 안 정함), done 끝낸 세트(첫 세트 + 추가 레슨 5자마다 1), ask 물어볼지 */
func setsInfo(u Row, s Row) M {
	target := s.I("target")
	if target == 0 {
		target = u.I("daily_sets")
	}
	done := 0
	if s != nil && s.I("step") >= 3 {
		done = 1
	}
	if s != nil {
		done += len(jsonInts(s.S("xk"))) / setSize
	}
	return M{"target": target, "done": done, "ask": target == 0, "max": 4}
}

func summary(c *Ctx, u Row, s Row) M {
	fresh := userByID(c.db, u.I("id"))
	date := s.S("date")
	// 내일 복습 미리보기: 오늘 배운 레슨 + 오늘 틀린 한자
	tomorrow := []RevItem{}
	if s.I("lesson") != 0 {
		for _, k := range lessonKanji(setLesson(c.content, s, 'l')) {
			tomorrow = append(tomorrow, RevItem{K: k, Why: "yesterday"})
		}
	}
	for _, r := range c.db.All("SELECT DISTINCT kanji_id k FROM review_log WHERE user_id = ? AND date = ? AND ok = 0", u.I("id"), date) {
		has := false
		for _, t := range tomorrow {
			if t.K == r.I("k") {
				has = true
			}
		}
		if !has {
			tomorrow = append(tomorrow, RevItem{K: r.I("k"), Why: "wrong"})
		}
	}
	seconds := 0
	if s.I("done_at") != 0 {
		seconds = int(math.Round(float64(s.I("done_at")-s.I("started")) / 1000))
	}
	return M{
		"streak":        displayStreak(fresh, today(fresh.S("tz"))),
		"best":          fresh.I("best"),
		"freezes":       fresh.I("freezes"),
		"seconds":       seconds,
		"reviewCorrect": s.I("review_correct"),
		"reviewTotal":   s.I("review_total"),
		"lesson":        nilIfEmpty(setLesson(c.content, s, 'l')),
		"preview":       nilIfEmpty(setLesson(c.content, s, 'p')),
		"tomorrow":      firstN(tomorrow, 12),
	}
}

type chunk struct {
	ID    int
	Label string
	Kanji []int
	Basic bool
}

/** 추가 학습: 다음에 배울 5자 (기초 레슨 또는 주제) */
func nextChunk(c *Ctx, u Row) *chunk {
	if nl := u.I("next_lesson"); nl <= c.content.LessonCount {
		l := setLesson(c.content, Row{"lesson": int64(nl), "lk": "[]"}, 'l')
		if l == nil {
			return nil
		}
		return &chunk{ID: nl, Label: l["label"].(string), Kanji: lessonKanji(l), Basic: true}
	}
	if !isUnlocked(c, u) {
		return nil
	}
	t := currentTheme(c, u)
	if t == nil {
		return nil
	}
	return &chunk{ID: themeBase + t.ID, Label: "주제 · " + t.Title, Kanji: firstN(themeRest(c, u, t), 5)}
}

/** 추가 복습 대상: 오답 → 아직 못 익힘 → 오래 안 본 순 */
func extraReviewPick(c *Ctx, u Row, n int) []RevItem {
	st := stageMap(c.db, u.I("id"))
	rows := []Row{}
	for _, r := range c.db.All(`SELECT kanji_id k, SUM(wrong) w, MIN(cstreak) cs, MAX(updated) up
    FROM cards WHERE user_id = ? GROUP BY kanji_id`, u.I("id")) {
		if c.content.ByID[r.I("k")] != nil {
			rows = append(rows, r)
		}
	}
	rank := func(r Row) int {
		if r.I("w") > 0 && r.I("cs") < 3 {
			return 0
		}
		if !isLearnedStage(st[r.I("k")]) {
			return 1
		}
		return 2
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if rank(a) != rank(b) {
			return rank(a) < rank(b)
		}
		if rank(a) == 0 && a.I("w") != b.I("w") {
			return a.I("w") > b.I("w")
		}
		return a.I("up") < b.I("up")
	})
	out := []RevItem{}
	for _, r := range firstN(rows, n) {
		out = append(out, RevItem{K: r.I("k"), Why: []string{"wrong", "due", "old"}[rank(r)], N: r.I("w")})
	}
	return out
}

func requireSetDone(c *Ctx, u Row) Row {
	s := getSet(c.db, u.I("id"), today(u.S("tz")))
	if s == nil || s.I("step") < 3 {
		panic(bad("오늘의 세트를 먼저 끝내 주세요."))
	}
	return s
}

func reviewQuestions(c *Ctx, u Row, pick []RevItem, rng Rng) []M {
	stages := stageMap(c.db, u.I("id"))
	writing := u.Null("writing") || u.I("writing") != 0
	out := []M{}
	for _, r := range pick {
		for _, x := range c.quiz.ReviewSet(r.K, stages[r.K], rng, isLearnedStage(stages[r.K]), writing) {
			out = append(out, withWhy(x, r.Why, r.N))
		}
	}
	return out
}

func distinctCardKanji(c *Ctx, uid int) []int {
	out := []int{}
	for _, r := range c.db.All("SELECT DISTINCT kanji_id k FROM cards WHERE user_id = ?", uid) {
		out = append(out, r.I("k"))
	}
	return out
}

var learnRoutes = map[string]func(*Ctx) any{
	/** 오늘 몇 세트 할지 정하기 (1~4) */
	"POST /api/today/target": func(c *Ctx) any {
		u := c.need()
		n, ok := numInt(c.body["n"])
		if !ok || n < 1 || n > 4 {
			panic(bad("1~4 세트 중에서 골라 주세요."))
		}
		date := today(u.S("tz"))
		s := getSet(c.db, u.I("id"), date)
		if s == nil {
			s = buildSet(c, u, date)
		}
		c.db.Run("UPDATE sets SET target = ? WHERE user_id = ? AND date = ?", n, u.I("id"), date)
		s2 := s.Copy()
		s2["target"] = int64(n)
		return M{"sets": setsInfo(u, s2)}
	},

	"GET /api/extra": func(c *Ctx) any {
		u := c.need()
		s := getSet(c.db, u.I("id"), today(u.S("tz")))
		ch := nextChunk(c, u)
		var lesson any
		if ch != nil && len(ch.Kanji) > 0 {
			lesson = M{"label": ch.Label, "kanji": ch.Kanji}
		}
		return M{
			"open":       s != nil && s.I("step") >= 3,
			"lesson":     lesson,
			"review":     len(extraReviewPick(c, u, 10)),
			"extraToday": len(jsonInts(s.S("xk"))),
			"sets":       setsInfo(u, s),
		}
	},

	"GET /api/extra/lesson": func(c *Ctx) any {
		u := c.need()
		requireSetDone(c, u)
		ch := nextChunk(c, u)
		if ch == nil || len(ch.Kanji) == 0 {
			panic(bad("더 배울 레슨이 없어요."))
		}
		rng := seededRng(sprintf("%d:%d:x", u.I("id"), nowMs()))
		return M{"lesson": M{"id": ch.ID, "label": ch.Label, "kanji": ch.Kanji}, "quiz": c.quiz.LessonSet(ch.Kanji, rng)}
	},

	"POST /api/extra/lesson": func(c *Ctx) any {
		u := c.need()
		s := requireSetDone(c, u)
		ch := nextChunk(c, u)
		sent := []int{}
		sentOk := true
		for _, v := range arr(c.body["kanji"]) {
			n, ok := numInt(v)
			if !ok {
				sentOk = false
			}
			sent = append(sent, n)
		}
		lid, _ := numInt(c.body["lesson"])
		if ch == nil || ch.ID != lid || !sentOk || intsJoin(sent) != intsJoin(ch.Kanji) {
			panic(bad("레슨이 바뀌었어요. 다시 열어 주세요."))
		}
		results := []Result{}
		for _, v := range firstN(arr(c.body["results"]), 100) {
			r, ok := parseResult(v, "kanji")
			if ok && containsInt(ch.Kanji, r.ID) {
				results = append(results, r)
			}
		}
		date := today(u.S("tz"))
		c.db.Tx(func() {
			for _, k := range ch.Kanji {
				createCards(c.db, u.I("id"), k)
			}
			applyResults(c.db, u.I("id"), results, date, false)
			if ch.Basic {
				c.db.Run("UPDATE users SET next_lesson = MAX(next_lesson, ?) WHERE id = ?", ch.ID+1, u.I("id"))
			}
			xk := jsonInts(s.S("xk"))
			for _, k := range ch.Kanji {
				if !containsInt(xk, k) {
					xk = append(xk, k)
				}
			}
			c.db.Run("UPDATE sets SET xk = ? WHERE user_id = ? AND date = ?", toJSON(xk), u.I("id"), date)
		})
		correct := 0
		for _, r := range results {
			if r.Ok {
				correct++
			}
		}
		return M{"ok": true, "learned": ch.Kanji, "correct": correct, "total": len(results)}
	},

	"GET /api/extra/review": func(c *Ctx) any {
		u := c.need()
		requireSetDone(c, u)
		pick := extraReviewPick(c, u, 10)
		if len(pick) == 0 {
			panic(bad("복습할 한자가 아직 없어요."))
		}
		rng := seededRng(sprintf("%d:%d:xr", u.I("id"), nowMs()))
		return M{"review": pick, "questions": reviewQuestions(c, u, pick, rng)}
	},

	/** 쓰기 연습: 복습 대상 8자를 뜻 단계에 따라 따라 쓰기/보고 쓰기로 (결과는 POST /api/extra/review) */
	"GET /api/extra/write": func(c *Ctx) any {
		u := c.need()
		requireSetDone(c, u)
		pick := extraReviewPick(c, u, 8)
		if len(pick) == 0 {
			panic(bad("쓰기 연습할 한자가 아직 없어요."))
		}
		stages := stageMap(c.db, u.I("id"))
		rng := seededRng(sprintf("%d:%d:xw", u.I("id"), nowMs()))
		qs := []M{}
		for _, r := range pick {
			typ := "trace"
			if st := stages[r.K]; st != nil && st.M >= 2 {
				typ = "write"
			}
			if q := c.quiz.Make(typ, r.K, rng, QOpt{}); q != nil {
				qs = append(qs, withWhy(q, r.Why, r.N))
			}
		}
		return M{"review": pick, "questions": qs}
	},

	"POST /api/extra/review": func(c *Ctx) any {
		u := c.need()
		requireSetDone(c, u)
		has := map[int]bool{}
		for _, k := range distinctCardKanji(c, u.I("id")) {
			has[k] = true
		}
		results := []Result{}
		for _, v := range firstN(arr(c.body["results"]), 60) {
			r, ok := parseResult(v, "kanji")
			if ok && has[r.ID] {
				results = append(results, r)
			}
		}
		first := map[int]bool{}
		order := []int{}
		for _, r := range results {
			if _, ok := first[r.ID]; !ok {
				first[r.ID] = r.Ok
				order = append(order, r.ID)
			}
		}
		applyResults(c.db, u.I("id"), results, today(u.S("tz")), true)
		correct := 0
		for _, ok := range first {
			if ok {
				correct++
			}
		}
		return M{"ok": true, "correct": correct, "total": len(order)}
	},

	"GET /api/content": func(c *Ctx) any {
		c.raw = true
		return nil
	},

	"GET /api/progress": func(c *Ctx) any {
		u := c.need()
		out := M{}
		for k, v := range stageMap(c.db, u.I("id")) {
			out[itoa(k)] = []any{v.M, v.R, v.W, v.Rd}
		}
		return M{"cards": out}
	},

	"GET /api/today": func(c *Ctx) any {
		u := c.need()
		date := today(u.S("tz"))
		s := buildSet(c, u, date)
		p := setPayload(c, u, s, date)
		if s.I("step") == 3 {
			p["summary"] = summary(c, u, s)
		}
		return p
	},

	"POST /api/today/step": func(c *Ctx) any {
		u := c.need()
		uid := u.I("id")
		date := today(u.S("tz"))
		s := buildSet(c, u, date)
		step, _ := c.body["step"].(string)
		if stepName[s.I("step")] != step {
			panic(bad("이미 끝났거나 아직 차례가 아닌 단계예요.", "step"))
		}
		results := []Result{}
		for _, v := range firstN(arr(c.body["results"]), 200) {
			r, ok := parseResult(v, "kanji")
			if !ok || c.content.ByID[r.ID] == nil {
				panic(bad("잘못된 결과예요."))
			}
			results = append(results, r)
		}
		var badges []M
		c.db.Tx(func() {
			switch step {
			case "review":
				// 처음 푼 결과만 정답률에 넣는다 (다시 풀기 제외)
				first := map[int]bool{}
				for _, r := range results {
					if _, ok := first[r.ID]; !ok {
						first[r.ID] = r.Ok
					}
				}
				applyResults(c.db, uid, results, date, true)
				next := 3
				if s.I("lesson") != 0 {
					next = 1
				} else if s.I("preview") != 0 {
					next = 2
				}
				correct := 0
				for _, ok := range first {
					if ok {
						correct++
					}
				}
				c.db.Run("UPDATE sets SET step = ?, review_correct = ?, review_total = ? WHERE user_id = ? AND date = ?", next, correct, len(first), uid, date)
			case "lesson":
				for _, k := range lessonKanji(setLesson(c.content, s, 'l')) {
					createCards(c.db, uid, k)
				}
				applyResults(c.db, uid, results, date, false)
				if s.I("lesson") < themeBase {
					c.db.Run("UPDATE users SET next_lesson = MAX(next_lesson, ?) WHERE id = ?", s.I("lesson")+1, uid)
				}
				next := 3
				if s.I("preview") != 0 {
					next = 2
				}
				c.db.Run("UPDATE sets SET step = ? WHERE user_id = ? AND date = ?", next, uid, date)
			case "preview":
				c.db.Run("UPDATE sets SET step = 3 WHERE user_id = ? AND date = ?", uid, date)
			}
			after := getSet(c.db, uid, date)
			if after.I("step") == 3 && after.I("done_at") == 0 {
				c.db.Run("UPDATE sets SET done_at = ? WHERE user_id = ? AND date = ?", nowMs(), uid, date)
				badges = markGoal(c, u, date)
			}
		})
		s2 := getSet(c.db, uid, date)
		var sum any
		if s2.I("step") == 3 {
			m := summary(c, u, s2)
			if badges == nil {
				badges = []M{}
			}
			m["badges"] = badges
			sum = m
		}
		return M{"step": stepName[s2.I("step")], "summary": sum}
	},

	"GET /api/home": func(c *Ctx) any {
		u := c.need()
		uid := u.I("id")
		date := today(u.S("tz"))
		s := buildSet(c, u, date)
		review := parseReview(s.S("review"))
		learned := learnedSet(c.db, uid)
		sl := setLesson(c.content, s, 'l')
		g := 0
		if sl != nil {
			if gv, ok := sl["grade"].(int); ok {
				g = gv
			}
		}
		if g == 0 {
			if u.I("next_lesson") > c.content.LessonCount {
				g = 2
			} else {
				g = c.content.LessonByID[u.I("next_lesson")].Grade
			}
		}
		gl, gt := 0, 0
		for _, k := range c.content.Data.Kanji {
			if k.Grade == g {
				gt++
				if learned[k.ID] {
					gl++
				}
			}
		}
		g12 := g12Count(c.content, learned)
		exam := examStatus(c, u, date)
		top := c.db.Get(`SELECT kanji_id k, SUM(wrong) n FROM cards WHERE user_id = ? AND wrong > 0 AND cstreak < 3 GROUP BY kanji_id ORDER BY n DESC, MAX(last_wrong) DESC LIMIT 1`, uid)
		unlocked := g12 >= unlockLearned && examPassCount(c.db, uid) >= unlockExams
		ids, ny, nw, nd := []int{}, 0, 0, 0
		for _, r := range review {
			ids = append(ids, r.K)
			switch r.Why {
			case "yesterday":
				ny++
			case "wrong":
				nw++
			case "due":
				nd++
			}
		}
		stage := "basic"
		var theme any
		if unlocked {
			stage = "advanced"
			theme = themeInfo(c, u)
		}
		var mascot any
		if top != nil {
			mascot = M{"kanji": top.I("k")}
		}
		return M{
			"date":    date,
			"weekday": weekday(date),
			"streak":  M{"n": displayStreak(u, date), "best": u.I("best"), "freezes": u.I("freezes")},
			"set": M{
				"step": stepName[s.I("step")], "review": ids,
				"reviewYesterday": ny, "reviewWrong": nw, "reviewDue": nd,
				"lesson": nilIfEmpty(sl), "preview": nilIfEmpty(setLesson(c.content, s, 'p')), "sets": setsInfo(u, s),
			},
			"exam":   exam,
			"path":   M{"stage": stage, "theme": theme, "grade": g, "learned": gl, "total": gt, "g12": g12, "need": unlockLearned},
			"mascot": mascot,
		}
	},

	"GET /api/path": func(c *Ctx) any {
		u := c.need()
		uid := u.I("id")
		learned := learnedSet(c.db, uid)
		stages := stageMap(c.db, uid)
		state := M{}
		for _, k := range c.content.Data.Kanji {
			st := "new"
			if learned[k.ID] {
				st = "learned"
			} else if stages[k.ID] != nil {
				st = "learning"
			}
			state[itoa(k.ID)] = st
		}
		grades := []M{}
		g12 := 0
		for _, g := range []int{1, 2} {
			ls := []*Lesson{}
			for _, l := range c.content.Data.Lessons {
				if l.Grade == g {
					ls = append(ls, l)
				}
			}
			ln := 0
			lessons := []M{}
			for i, l := range ls {
				for _, k := range l.Kanji {
					if learned[k] {
						ln++
					}
				}
				status := "next"
				if l.ID < u.I("next_lesson") {
					status = "done"
				} else if l.ID == u.I("next_lesson") {
					status = "current"
				}
				lessons = append(lessons, M{"id": l.ID, "no": i + 1, "title": l.Title, "kanji": l.Kanji, "status": status})
			}
			g12 += ln
			grades = append(grades, M{"grade": g, "total": len(ls) * 5, "learned": ln, "lessons": lessons})
		}
		passes := examPassCount(c.db, uid)
		themes := []M{}
		for _, t := range c.content.Data.Themes {
			n := 0
			for _, k := range t.Kanji {
				if learned[k] {
					n++
				}
			}
			themes = append(themes, M{"id": t.ID, "code": t.Code, "k": t.K, "title": t.Title, "kanji": t.Kanji, "learned": n})
		}
		cur := 0
		if t := currentTheme(c, u); t != nil {
			cur = t.ID
		}
		return M{
			"grades": grades, "state": state,
			"unlock":  M{"learned": g12, "need": unlockLearned, "passes": passes, "needPasses": unlockExams, "unlocked": g12 >= unlockLearned && passes >= unlockExams},
			"themes":  themes,
			"current": cur,
			"chosen":  u.I("theme"),
			"grades2": c.content.Data.Grades,
		}
	},

	"PUT /api/me/theme": func(c *Ctx) any {
		u := c.need()
		id, _ := numInt(c.body["theme"])
		if c.content.ThemeByID[id] == nil {
			panic(bad("주제를 찾을 수 없어요."))
		}
		c.db.Run("UPDATE users SET theme = ? WHERE id = ?", id, u.I("id"))
		// 아직 본학습 전이면 오늘 세트의 레슨을 새 주제로 바꾼다
		date := today(u.S("tz"))
		s := getSet(c.db, u.I("id"), date)
		if s != nil && s.I("step") <= 1 && s.I("lesson") >= themeBase {
			c.db.Run("DELETE FROM sets WHERE user_id = ? AND date = ?", u.I("id"), date)
		}
		return M{"ok": true}
	},

	"GET /api/records": func(c *Ctx) any {
		u := c.need()
		uid := u.I("id")
		date := today(u.S("tz"))
		from := addDays(date, -111)
		days := c.db.All("SELECT date, answered, goal_met, freeze_used FROM daily WHERE user_id = ? AND date >= ? ORDER BY date", uid, from)
		learned := learnedSet(c.db, uid)
		wrong := c.db.All("SELECT kanji_id k, SUM(wrong) n FROM cards WHERE user_id = ? AND wrong > 0 GROUP BY kanji_id ORDER BY n DESC LIMIT 40", uid)
		exams := c.db.All("SELECT id, week, score, total, grade FROM exams WHERE user_id = ? AND kind = 'weekly' AND status = 'submitted' ORDER BY week DESC LIMIT 26", uid)
		badges := []M{}
		for _, b := range c.db.All("SELECT badge, at FROM badges WHERE user_id = ? ORDER BY at", uid) {
			badges = append(badges, M{"id": b.S("badge"), "name": badgeName(b.S("badge")), "at": b.I("at")})
		}
		lg := []M{}
		for _, g := range c.content.Data.Grades {
			if g.Ready == 0 {
				continue
			}
			n := 0
			for _, k := range c.content.Data.Kanji {
				if k.Grade == g.Grade && learned[k.ID] {
					n++
				}
			}
			lg = append(lg, M{"grade": g.Grade, "n": n, "total": g.Ready})
		}
		return M{
			"date": date, "from": from, "days": days,
			"streak":  M{"n": displayStreak(u, date), "best": u.I("best"), "freezes": u.I("freezes")},
			"learned": lg, "wrong": wrong, "exams": exams, "badges": badges, "allBadges": allBadges(),
		}
	},
}

// 주간 시험 상태 (홈·시험 탭에서 사용)
func examStatus(c *Ctx, u Row, date string) M {
	week := weekStart(date)
	wd := weekday(date)
	uid := u.I("id")
	ex := c.db.Get("SELECT id, status, score, total, grade, deadline FROM exams WHERE user_id = ? AND kind = 'weekly' AND week = ?", uid, week)
	all, learned, _ := weekScope(c, u, date, 0)
	last := c.db.Get("SELECT grade, week FROM exams WHERE user_id = ? AND kind = 'weekly' AND status = 'submitted' AND week < ? ORDER BY week DESC LIMIT 1", uid, week)
	state := "open"
	switch {
	case ex != nil && ex.S("status") == "submitted":
		state = "done"
	case ex != nil:
		state = "running"
	case wd < 5:
		state = "closed"
	case u.S("role") == "guest":
		state = "guest"
	case len(learned) < 10:
		state = "ineligible"
	}
	dday := 0
	if wd < 5 {
		dday = 5 - wd
	}
	out := M{
		"state": state, "week": week, "dday": dday, "scopeCount": len(all), "learnedCount": len(learned),
		"examId": nil, "grade": nil, "score": nil, "total": nil, "lastGrade": nil,
	}
	if ex != nil {
		out["examId"] = ex.I("id")
		out["grade"] = ex.Opt("grade")
		out["score"] = ex.I("score")
		out["total"] = ex.I("total")
	}
	if last != nil {
		out["lastGrade"] = last.Opt("grade")
	}
	return out
}

// weekScope: 그 주에 배운 한자 + 틀린 한자 → (전체, 배운 것, 틀린 것)
func weekScope(c *Ctx, u Row, date string, weekOffset int) (all, learned, wrong []int) {
	ws := addDays(weekStart(date), weekOffset*7)
	we := addDays(ws, 6)
	learned, wrong = []int{}, []int{}
	for _, s := range c.db.All(`SELECT lesson, lk, xk FROM sets WHERE user_id = ? AND date BETWEEN ? AND ? AND (step >= 2 OR xk != '[]') ORDER BY date`, u.I("id"), ws, we) {
		ks := []int{}
		if s.I("lesson") != 0 {
			ks = append(ks, lessonKanji(setLesson(c.content, s, 'l'))...)
		}
		ks = append(ks, jsonInts(s.S("xk"))...)
		for _, k := range ks {
			if c.content.ByID[k] != nil && !containsInt(learned, k) {
				learned = append(learned, k)
			}
		}
	}
	for _, r := range c.db.All("SELECT DISTINCT kanji_id k FROM review_log WHERE user_id = ? AND date BETWEEN ? AND ? AND ok = 0", u.I("id"), ws, we) {
		if c.content.ByID[r.I("k")] != nil {
			wrong = append(wrong, r.I("k"))
		}
	}
	all = append([]int{}, learned...)
	for _, k := range wrong {
		if !containsInt(learned, k) {
			all = append(all, k)
		}
	}
	return all, learned, wrong
}

func themeInfo(c *Ctx, u Row) any {
	t := currentTheme(c, u)
	if t == nil {
		return nil
	}
	learned := learnedSet(c.db, u.I("id"))
	n := 0
	for _, k := range t.Kanji {
		if learned[k] {
			n++
		}
	}
	return M{"id": t.ID, "k": t.K, "title": t.Title, "learned": n, "total": len(t.Kanji)}
}
