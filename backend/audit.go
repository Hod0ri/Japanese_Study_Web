package main

// 문제 점검: kanji audit — 모든 한자·단어로 문제를 만들어 빈칸 여러 개, 겹치는 보기, 정답이 둘인 보기 등을 찾는다.
import (
	"fmt"
	"path/filepath"
	"strings"
)

func auditMain() int {
	dir := env("CONTENT_DIR", "content")
	c, err := loadContent(dir, env("BASE_DIR", filepath.Join(dir, "base")), "")
	if err != nil {
		fmt.Println(err)
		return 2
	}
	Q, WQ := makeQuiz(c), makeWordQuiz(c)
	seed := int64(13)
	rng := func() float64 { seed = seed * 16807 % 2147483647; return float64(seed) / 2147483647 }
	issues := map[string][]string{}
	order := []string{}
	add := func(k, v string) {
		if _, ok := issues[k]; !ok {
			order = append(order, k)
		}
		issues[k] = append(issues[k], v)
	}
	plain := func(seg []Seg) string {
		var b strings.Builder
		for _, s := range seg {
			if s.Blank {
				b.WriteString("（　）")
			} else {
				b.WriteString(s.T)
			}
		}
		return b.String()
	}
	mw := func(h string) string {
		f := strings.Fields(h)
		if len(f) == 0 {
			return ""
		}
		return strings.Join(f[:len(f)-1], " ")
	}
	byChar := map[string]*Kanji{}
	for _, k := range c.Data.Kanji {
		byChar[k.C] = k
	}
	wordByT := map[string]*Word{}
	for _, w := range c.Data.Words {
		if wordByT[w.T] == nil {
			wordByT[w.T] = w
		}
	}
	n := 0
	for _, k := range c.Data.Kanji {
		for _, t := range []string{"meaning", "kanji", "reading", "pick", "cloze"} {
			for i := 0; i < 3; i++ {
				q := Q.Make(t, k.ID, rng, QOpt{})
				if q == nil {
					continue
				}
				n++
				ch := q["choices"].([]string)
				ans := q["answer"].(int)
				if NewSet(ch...).Size() != len(ch) {
					add("dup:"+t, k.C+" "+strings.Join(ch, ","))
				}
				if len(ch) < 4 {
					add("short:"+q["type"].(string), k.C+" "+strings.Join(ch, ","))
				}
				if q["type"] == "pick" {
					for j, x := range ch {
						if j != ans && c.Alts[x].Size() > 1 {
							add("pick-ambiguous", k.C+" "+strings.Join(ch, ","))
						}
					}
				}
				if q["type"] == "cloze" {
					seg := q["prompt"].(M)["seg"].([]Seg)
					blanks, bi := 0, -1
					for i, s := range seg {
						if s.Blank {
							blanks++
							if bi < 0 {
								bi = i
							}
						}
					}
					if blanks > 1 {
						add("cloze-multi-blank", k.C+" "+plain(seg))
					}
					pre, post := "", ""
					if bi > 0 {
						pre = seg[bi-1].T
					}
					if bi+1 < len(seg) {
						post = seg[bi+1].T
					}
					pr, po := []rune(pre), []rune(post)
					for j, x := range ch {
						if j == ans {
							continue
						}
					outer:
						for a := 0; a <= min(2, len(pr)); a++ {
							for b := 0; b <= min(2, len(po)); b++ {
								w := string(pr[len(pr)-a:]) + x + string(po[:b])
								if rlen(w) >= 2 && Q.knownWords[w] {
									add("cloze-wrong-is-word", k.C+" "+plain(seg)+" → "+x+" ("+w+")")
									break outer
								}
							}
						}
					}
				}
				if q["type"] == "meaning" {
					for j, x := range ch {
						if j != ans && mw(x) == mw(ch[ans]) {
							add("meaning-same-key", k.C+" "+strings.Join(ch, ","))
						}
					}
				}
				if q["type"] == "kanji" {
					for j, x := range ch {
						if j == ans {
							continue
						}
						if o := byChar[x]; o != nil {
						hit:
							for _, h := range o.Hun {
								for _, g := range k.Hun {
									if mw(g) != "" && mw(h) == mw(g) {
										add("kanji-same-meaning", k.Hun[0]+" "+strings.Join(ch, ","))
										break hit
									}
								}
							}
						}
					}
				}
			}
		}
	}
	for _, w := range c.Data.Words {
		for _, t := range []string{"wmeaning", "wword", "wreading", "wcloze"} {
			for i := 0; i < 3; i++ {
				q := WQ.Make(t, w.ID, rng)
				if q == nil || q["type"] != t {
					continue
				}
				n++
				ch := q["choices"].([]string)
				ans := q["answer"].(int)
				if NewSet(ch...).Size() != len(ch) {
					add("dup:"+t, w.T+" "+strings.Join(ch, ","))
				}
				if t == "wcloze" {
					cnt := 0
					for _, s := range q["prompt"].(M)["seg"].([]Seg) {
						if s.Blank {
							cnt++
						}
					}
					if cnt != 1 {
						add("wcloze-blanks", w.T)
					}
				}
				if t == "wword" || t == "wcloze" {
					for j, x := range ch {
						if o := wordByT[x]; j != ans && o != nil && o.R == w.R {
							add("w-same-reading", w.T+" vs "+x)
						}
					}
				}
			}
		}
	}
	fmt.Println("questions", n)
	for _, k := range order {
		v := NewSet(issues[k]...).Values()
		fmt.Printf("%s %d\n   %s\n", k, len(issues[k]), strings.Join(firstN(v, 8), "\n   "))
	}
	return 0
}
