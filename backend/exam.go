package main

// 주간 시험·모의 시험: 출제, 자동 저장, 서버 채점
import (
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"
)

type section struct {
	Sec   int    `json:"sec"`
	Type  string `json:"type"`
	Label string `json:"label"`
	Jp    string `json:"jp"`
	Ko    string `json:"ko"`
}

var sections = []section{
	{1, "meaning", "뜻 고르기", "一、次の漢字の意味を選びなさい。", "다음 한자의 뜻을 고르시오."},
	{2, "reading", "읽기 고르기", "二、次の言葉の読み方を選びなさい。", "다음 단어의 읽는 법을 고르시오."},
	{3, "cloze", "문장 빈칸", "三、（　）に入る漢字を選びなさい。", "빈칸에 들어갈 한자를 고르시오."},
}

const weeklyMinutes = 15

func gradeOf(score, total int) string {
	p := 0.0
	if total > 0 {
		p = float64(score) / float64(total)
	}
	switch {
	case p >= 0.95:
		return "S"
	case p >= 0.85:
		return "A"
	case p >= 0.7:
		return "B"
	case p >= 0.55:
		return "C"
	}
	return "D"
}

var gradeOrder = []string{"D", "C", "B", "A", "S"}

func gradeIndex(g string) int {
	for i, x := range gradeOrder {
		if x == g {
			return i
		}
	}
	return -1
}

func parseItems(s string) []Row {
	var raw []map[string]any
	json.Unmarshal([]byte(s), &raw)
	out := make([]Row, len(raw))
	for i, r := range raw {
		out[i] = Row(r)
	}
	return out
}

func parseAnswers(s string) M {
	m := M{}
	json.Unmarshal([]byte(s), &m)
	return m
}

func answerOk(ans M, it Row) bool {
	v, ok := ans[itoa(it.I("no"))]
	if !ok || v == nil {
		return false
	}
	a, isNum := v.(float64)
	if !isNum {
		return false
	}
	ansIdx, _ := it["answer"].(float64)
	if x, ok := it["answer"].(int); ok {
		ansIdx = float64(x)
	}
	return a == ansIdx
}

func generate(c *Ctx, scope []int, counts []int, seed string) []M {
	rng := seededRng(seed)
	sc := []int{}
	for _, k := range scope {
		if c.content.ByID[k] != nil {
			sc = append(sc, k)
		}
	}
	items := []M{}
	no := 1
	for i, s := range sections {
		pool := []int{}
		for len(pool) < counts[i] && len(sc) > 0 {
			pool = append(pool, shuffle(sc, rng)...)
		}
		usedWord := map[int]string{}
		for j := 0; j < counts[i] && j < len(pool); j++ {
			k := pool[j]
			qn := c.quiz.Make(s.Type, k, rng, QOpt{Avoid: usedWord[k]})
			if qn == nil {
				continue
			}
			if s.Type == "reading" {
				usedWord[k] = qn["prompt"].(M)["word"].(string)
			}
			it := M{"no": no, "sec": s.Sec}
			for kk, v := range qn {
				it[kk] = v
			}
			no++
			items = append(items, it)
		}
	}
	return items
}

func splitCounts(n int) []int {
	a := int(math.Round(float64(n) * 0.4))
	b := int(math.Round(float64(n) * 0.3))
	return []int{a, b, n - a - b}
}

func loadExam(c *Ctx, u Row, id int) Row {
	ex := c.db.Get("SELECT * FROM exams WHERE id = ? AND user_id = ?", id, u.I("id"))
	if ex == nil {
		panic(httpErr(404, "시험을 찾을 수 없어요."))
	}
	if ex.S("status") == "open" && ex.I("deadline") != 0 && nowMs() > int64(ex.I("deadline"))+5000 {
		gradeExam(c, u, ex, parseAnswers(ex.S("answers")))
		return c.db.Get("SELECT * FROM exams WHERE id = ?", id)
	}
	return ex
}

func gradeExam(c *Ctx, u Row, ex Row, answers M) {
	items := parseItems(ex.S("items"))
	score := 0
	type area struct {
		Sec   int    `json:"sec"`
		Label string `json:"label"`
		Score int    `json:"score"`
		Total int    `json:"total"`
	}
	areas := make([]*area, len(sections))
	for i, s := range sections {
		areas[i] = &area{Sec: s.Sec, Label: s.Label}
	}
	wrongK := []int{}
	all := []Result{}
	for _, it := range items {
		sec := it.I("sec")
		if sec < 1 || sec > len(areas) {
			continue
		}
		a := areas[sec-1]
		a.Total++
		ok := answerOk(answers, it)
		card, _ := it["card"].(string)
		all = append(all, Result{ID: it.I("kanji"), Card: card, Ok: ok})
		if ok {
			score++
			a.Score++
		} else {
			wrongK = append(wrongK, it.I("kanji"))
		}
	}
	g := gradeOf(score, len(items))
	comment := ""
	if ex.S("kind") == "weekly" {
		prev := c.db.Get("SELECT grade FROM exams WHERE user_id = ? AND kind = 'weekly' AND status = 'submitted' AND week < ? ORDER BY week DESC LIMIT 1", u.I("id"), ex.S("week"))
		if prev == nil {
			comment = "첫 주간 시험, 수고했어요!"
		} else {
			d := gradeIndex(g) - gradeIndex(prev.S("grade"))
			switch {
			case d > 0:
				comment = sprintf("지난주 %s에서 %s(으)로 올랐어요!", prev.S("grade"), g)
			case d == 0:
				comment = sprintf("지난주와 같은 %s 등급이에요.", g)
			default:
				comment = "지난주보다 조금 내려갔지만 괜찮아요."
			}
		}
	}
	if len(wrongK) == 0 {
		comment += " 모두 맞혔어요!"
	} else {
		withTotal := []*area{}
		for _, a := range areas {
			if a.Total > 0 {
				withTotal = append(withTotal, a)
			}
		}
		sort.SliceStable(withTotal, func(i, j int) bool {
			return float64(withTotal[i].Score)/float64(withTotal[i].Total) < float64(withTotal[j].Score)/float64(withTotal[j].Total)
		})
		top := []string{}
		seen := map[int]bool{}
		for _, k := range wrongK {
			if seen[k] || len(top) >= 2 {
				continue
			}
			seen[k] = true
			ch := ""
			if kk := c.content.ByID[k]; kk != nil {
				ch = kk.C
			}
			top = append(top, ch)
		}
		comment += sprintf(" %s 영역과 %s만 다시 보면 더 좋아질 거예요.", withTotal[0].Label, strings.Join(top, "·"))
	}
	c.db.Tx(func() {
		c.db.Run(`UPDATE exams SET status = 'submitted', submitted = ?, score = ?, total = ?, grade = ?, areas = ?, comment = ?, answers = ? WHERE id = ?`,
			nowMs(), score, len(items), g, toJSON(areas), strings.TrimSpace(comment), toJSON(answers), ex.I("id"))
		if ex.S("kind") == "weekly" {
			applyResults(c.db, u.I("id"), all, today(u.S("tz")), false)
		}
	})
	if ex.S("kind") == "weekly" {
		checkBadges(c, u)
	}
}

func examView(c *Ctx, u Row, ex Row) M {
	items := parseItems(ex.S("items"))
	answers := parseAnswers(ex.S("answers"))
	var scope any
	json.Unmarshal([]byte(ex.S("scope")), &scope)
	secs := []M{}
	for _, s := range sections {
		from, to := 0, 0
		for _, it := range items {
			if it.I("sec") == s.Sec {
				if from == 0 {
					from = it.I("no")
				}
				to = it.I("no")
			}
		}
		secs = append(secs, M{"sec": s.Sec, "type": s.Type, "label": s.Label, "jp": s.Jp, "ko": s.Ko, "from": from, "to": to})
	}
	base := M{
		"id": ex.I("id"), "kind": ex.S("kind"), "week": ex.Opt("week"), "scope": scope, "status": ex.S("status"),
		"deadline": ex.I("deadline"), "started": ex.I("started"), "serverNow": nowMs(), "total": len(items),
		"sections": secs, "answers": answers,
	}
	if ex.S("status") == "open" {
		stripped := []Row{}
		for _, it := range items {
			x := it.Copy()
			delete(x, "answer")
			stripped = append(stripped, x)
		}
		base["items"] = stripped
		return base
	}
	var prev any
	if ex.S("kind") == "weekly" {
		if p := c.db.Get("SELECT grade, score, total FROM exams WHERE user_id = ? AND kind = 'weekly' AND status = 'submitted' AND week < ? ORDER BY week DESC LIMIT 1", u.I("id"), ex.S("week")); p != nil {
			prev = p
		}
	}
	marks := []M{}
	wrong := []int{}
	for _, it := range items {
		ok := answerOk(answers, it)
		marks = append(marks, M{"no": it.I("no"), "ok": ok})
		if !ok && !containsInt(wrong, it.I("kanji")) {
			wrong = append(wrong, it.I("kanji"))
		}
	}
	var areas any
	json.Unmarshal([]byte(ex.S("areas")), &areas)
	base["items"] = items
	base["result"] = M{
		"score": ex.I("score"), "total": ex.I("total"), "grade": ex.Opt("grade"), "areas": areas, "comment": ex.Opt("comment"),
		"marks": marks, "wrong": wrong, "prev": prev,
		"seconds": int(math.Round(float64(ex.I("submitted")-ex.I("started")) / 1000)),
	}
	return base
}

func cleanAnswers(v any, ex Row) M {
	n := len(parseItems(ex.S("items")))
	out := M{}
	m, ok := v.(map[string]any)
	if !ok {
		return out
	}
	for k, val := range m {
		no, err := strconv.ParseFloat(strings.TrimSpace(k), 64)
		if err != nil || !isInt(no) {
			continue
		}
		a := num(val)
		if no >= 1 && no <= float64(n) && a >= 0 && a <= 3 {
			out[itoa(int(no))] = a
		}
	}
	return out
}

func mergeAnswers(a, b M) M {
	out := M{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

var examRoutes = map[string]func(*Ctx) any{
	"GET /api/exam": func(c *Ctx) any {
		u := c.need()
		uid := u.I("id")
		date := today(u.S("tz"))
		c.db.Run("DELETE FROM exams WHERE user_id = ? AND kind = 'mock' AND started < ?", uid, nowMs()-7*864e5)
		weekly := examStatus(c, u, date)
		learned := len(distinctCardKanji(c, uid))
		wrong := c.db.Get("SELECT COUNT(DISTINCT kanji_id) n FROM cards WHERE user_id = ? AND wrong > 0", uid).I("n")
		history := c.db.All("SELECT id, week, score, total, grade FROM exams WHERE user_id = ? AND kind = 'weekly' AND status = 'submitted' ORDER BY week DESC LIMIT 6", uid)
		running := c.db.Get("SELECT id FROM exams WHERE user_id = ? AND kind = 'mock' AND status = 'open' AND (deadline = 0 OR deadline > ?) ORDER BY started DESC LIMIT 1", uid, nowMs())
		var runningID any
		if running != nil {
			runningID = running.I("id")
		}
		thisAll, _, _ := weekScope(c, u, date, 0)
		lastAll, _, _ := weekScope(c, u, date, -1)
		return M{
			"weekly": weekly, "history": history, "runningMock": runningID,
			"scopes": M{"thisweek": len(thisAll), "lastweek": len(lastAll), "all": learned, "wrong": wrong},
		}
	},

	"POST /api/exam/weekly/start": func(c *Ctx) any {
		u := c.member()
		date := today(u.S("tz"))
		st := examStatus(c, u, date)
		if st["state"] == "running" || st["state"] == "done" {
			return M{"id": st["examId"]}
		}
		if st["state"] != "open" {
			panic(bad("지금은 주간 시험을 볼 수 없어요."))
		}
		scope, _, _ := weekScope(c, u, date, 0)
		week := st["week"].(string)
		items := generate(c, scope, []int{20, 15, 15}, sprintf("%d:%s:weekly", u.I("id"), week))
		t := nowMs()
		id := c.db.Run(`INSERT INTO exams (user_id, kind, week, scope, started, deadline, items) VALUES (?, 'weekly', ?, ?, ?, ?, ?)`,
			u.I("id"), week, toJSON(M{"type": "week", "count": len(scope)}), t, t+weeklyMinutes*60e3, toJSON(items))
		return M{"id": id}
	},

	"POST /api/exam/mock/start": func(c *Ctx) any {
		u := c.need()
		uid := u.I("id")
		date := today(u.S("tz"))
		typ, _ := c.body["scope"].(string)
		count := 20
		if n, ok := numInt(c.body["count"]); ok && (n == 10 || n == 20 || n == 50) {
			count = n
		}
		var scope []int
		switch typ {
		case "thisweek":
			scope, _, _ = weekScope(c, u, date, 0)
		case "lastweek":
			scope, _, _ = weekScope(c, u, date, -1)
		case "all":
			scope = distinctCardKanji(c, uid)
		case "wrong":
			for _, r := range c.db.All("SELECT kanji_id k FROM cards WHERE user_id = ? AND wrong > 0 GROUP BY kanji_id ORDER BY SUM(wrong) DESC", uid) {
				scope = append(scope, r.I("k"))
			}
		default:
			panic(bad("범위를 골라 주세요."))
		}
		if len(scope) < 3 {
			panic(bad("이 범위에는 아직 한자가 부족해요. 세트를 조금 더 진행해 주세요."))
		}
		items := generate(c, scope, splitCounts(count), sprintf("%d:%d:mock", uid, nowMs()))
		t := nowMs()
		minutes := 0
		if truthy(c.body["timer"]) {
			minutes = max(3, int(math.Round(float64(count)*0.3)))
		}
		deadline := int64(0)
		if minutes > 0 {
			deadline = t + int64(minutes)*60e3
		}
		id := c.db.Run(`INSERT INTO exams (user_id, kind, scope, started, deadline, items) VALUES (?, 'mock', ?, ?, ?, ?)`,
			uid, toJSON(M{"type": typ, "count": len(scope)}), t, deadline, toJSON(items))
		return M{"id": id}
	},

	"GET /api/exam/:id": func(c *Ctx) any {
		u := c.need()
		id, _ := strconv.Atoi(c.params["id"])
		return examView(c, u, loadExam(c, u, id))
	},

	"PUT /api/exam/:id/answers": func(c *Ctx) any {
		u := c.need()
		id, _ := strconv.Atoi(c.params["id"])
		ex := loadExam(c, u, id)
		if ex.S("status") != "open" {
			return M{"status": ex.S("status")}
		}
		merged := mergeAnswers(parseAnswers(ex.S("answers")), cleanAnswers(c.body["answers"], ex))
		c.db.Run("UPDATE exams SET answers = ? WHERE id = ?", toJSON(merged), ex.I("id"))
		return M{"status": "open", "saved": len(merged)}
	},

	"POST /api/exam/:id/submit": func(c *Ctx) any {
		u := c.need()
		id, _ := strconv.Atoi(c.params["id"])
		ex := loadExam(c, u, id)
		if ex.S("status") == "open" {
			gradeExam(c, u, ex, mergeAnswers(parseAnswers(ex.S("answers")), cleanAnswers(c.body["answers"], ex)))
		}
		return examView(c, u, c.db.Get("SELECT * FROM exams WHERE id = ?", ex.I("id")))
	},
}
