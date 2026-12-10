package main

// 콘텐츠 로드: catalog.json(상용한자 2,136자 기본 정보) + base/*.txt(기본 내용) + 패치 폴더/*.txt
// 패치 파일은 이름 순으로 읽고, 같은 한자가 여러 번 나오면 나중 줄이 이긴다. 잘못된 줄은 건너뛰고 보고서에 남긴다.
import (
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

type Theme struct {
	ID    int    `json:"id"`
	Code  string `json:"code"`
	K     string `json:"k"`
	Title string `json:"title"`
	Kanji []int  `json:"kanji"`
}

var THEMES = func() []Theme {
	raw := [][3]string{
		{"P", "人", "사람·가족"}, {"B", "体", "몸·건강"}, {"M", "心", "마음·감정"}, {"F", "食", "음식·생활"},
		{"H", "家", "집·물건"}, {"N", "天", "자연·날씨"}, {"A", "花", "동식물"}, {"L", "道", "장소·교통"},
		{"S", "学", "학교·학문"}, {"W", "業", "일·경제"}, {"G", "国", "사회·정치"}, {"R", "法", "법·규칙"},
		{"T", "時", "시간·수량"}, {"V", "動", "동작"}, {"C", "文", "말·글·문화"}, {"Q", "形", "성질·상태"},
		{"X", "神", "종교·전통·역사"},
	}
	out := make([]Theme, len(raw))
	for i, r := range raw {
		out[i] = Theme{ID: i + 1, Code: r[0], K: r[1], Title: r[2]}
	}
	return out
}()

func themeByCode(code string) *Theme {
	for i := range THEMES {
		if THEMES[i].Code == code {
			return &THEMES[i]
		}
	}
	return nil
}

// ---------- 자료형 ----------

// Seg: 예문 조각. 루비(r)가 있으면 한자 조각, k는 상용한자 id, hl은 단어 자리, blank는 빈칸
type Seg struct {
	T     string `json:"t,omitempty"`
	R     string `json:"r,omitempty"`
	K     []int  `json:"k,omitempty"`
	HL    bool   `json:"hl,omitempty"`
	Blank bool   `json:"blank,omitempty"`
}

type Sentence struct {
	Seg []Seg  `json:"seg"`
	Ko  string `json:"ko"`
}

type KWord struct {
	T    string `json:"t"`
	R    string `json:"r"`
	Ko   string `json:"ko"`
	Flag string `json:"flag,omitempty"`
	Rt   string `json:"rt"`
}

type ReadEx struct {
	T   string `json:"t"`
	R   string `json:"r"`
	Ko  string `json:"ko,omitempty"`
	Eum string `json:"eum,omitempty"`
	At  []int  `json:"at"`
}

type Reading struct {
	Key   string   `json:"key"`
	Type  string   `json:"type"`
	Tier  int      `json:"tier"`
	Okuri string   `json:"okuri,omitempty"`
	Kana  string   `json:"kana"`
	Ex    []ReadEx `json:"ex,omitempty"`
}

type Kanji struct {
	ID         int        `json:"id"`
	C          string     `json:"c"`
	Grade      int        `json:"grade"`
	Lesson     int        `json:"lesson"`
	Theme      int        `json:"theme"`
	Hun        []string   `json:"hun"`
	CoreOn     string     `json:"coreOn,omitempty"`
	CoreKun    string     `json:"coreKun,omitempty"`
	KunOkuri   string     `json:"kunOkuri,omitempty"`
	On         []string   `json:"on,omitempty"`
	Kun        []string   `json:"kun,omitempty"`
	Strokes    int        `json:"strokes"`
	Jlpt       int        `json:"jlpt"`
	Freq       int        `json:"freq"`
	Variant    string     `json:"variant,omitempty"`
	Mnemonic   string     `json:"mnemonic,omitempty"`
	Parts      []string   `json:"parts,omitempty"`
	Similar    []int      `json:"similar,omitempty"`
	Words      []KWord    `json:"words,omitempty"`
	Sentences  []Sentence `json:"sentences,omitempty"`
	Readings   []Reading  `json:"readings,omitempty"`
	Core       []string   `json:"core,omitempty"`
	Study      []string   `json:"study,omitempty"`
	ExtraWords []KWord    `json:"extraWords,omitempty"`
}

type Word struct {
	ID       int        `json:"id"`
	T        string     `json:"t"`
	R        string     `json:"r"`
	Lv       int        `json:"lv"`
	Fq       int        `json:"fq"`
	Alt      []string   `json:"alt,omitempty"`
	Aff      string     `json:"aff,omitempty"`
	Suru     bool       `json:"suru"`
	Ko       string     `json:"ko"`
	Kanji    []int      `json:"kanji"`
	Kana     bool       `json:"kana"`
	Writable bool       `json:"writable"`
	Ex       []Sentence `json:"ex,omitempty"`
}

type Lesson struct {
	ID    int    `json:"id"`
	Grade int    `json:"grade"`
	Title string `json:"title"`
	Kanji []int  `json:"kanji"`
}

type GradeInfo struct {
	Grade int `json:"grade"`
	Total int `json:"total"`
	Ready int `json:"ready"`
}

type Data struct {
	Lessons []*Lesson   `json:"lessons"`
	Kanji   []*Kanji    `json:"kanji"`
	Themes  []*Theme    `json:"themes"`
	Grades  []GradeInfo `json:"grades"`
	Words   []*Word     `json:"words"`
}

type LineErr struct {
	Line int    `json:"line"`
	C    string `json:"c"`
	Msg  string `json:"msg"`
}
type FileReport struct {
	File    string    `json:"file"`
	Source  string    `json:"source"`
	Applied int       `json:"applied"`
	Errors  []LineErr `json:"errors"`
}
type Report struct {
	Files    []*FileReport `json:"files"`
	Total    int           `json:"total"`
	Words    int           `json:"words"`
	Ready    int           `json:"ready"`
	Grades   []GradeInfo   `json:"grades"`
	LoadedAt string        `json:"loadedAt"`
}

type Content struct {
	Raw         []byte
	Gz          []byte
	Etag        string
	Data        *Data
	ByID        map[int]*Kanji
	LessonByID  map[int]*Lesson
	ThemeByID   map[int]*Theme
	Alts        map[string]*OrderedSet
	WordByID    map[int]*Word
	LessonCount int
	Report      *Report
}

type CatalogKanji struct {
	ID      int      `json:"id"`
	C       string   `json:"c"`
	Grade   int      `json:"grade"`
	Strokes int      `json:"strokes"`
	Jlpt    int      `json:"jlpt"`
	Freq    int      `json:"freq"`
	On      []string `json:"on"`
	Kun     []string `json:"kun"`
	Parts   []string `json:"parts"`
	Similar []int    `json:"similar"`
}

type rawReading struct {
	R     string `json:"r"`
	Type  string `json:"type"`
	Tier  int    `json:"tier"`
	Okuri string `json:"okuri"`
	Ex    []struct {
		T   string `json:"t"`
		R   string `json:"r"`
		Seg []int  `json:"seg"`
		Eum string `json:"eum"`
	} `json:"ex"`
}

type rawWord struct {
	ID   int      `json:"id"`
	T    string   `json:"t"`
	R    string   `json:"r"`
	Lv   int      `json:"lv"`
	Alt  []string `json:"alt"`
	Aff  string   `json:"aff"`
	Suru bool     `json:"suru"`
	Fq   int      `json:"fq"`
}

// OrderedSet: 넣은 순서를 지키는 문자열 집합 (JS Set)
type OrderedSet struct {
	keys []string
	has  map[string]bool
}

func NewSet(items ...string) *OrderedSet {
	s := &OrderedSet{has: map[string]bool{}}
	for _, x := range items {
		s.Add(x)
	}
	return s
}
func (s *OrderedSet) Add(x string) {
	if !s.has[x] {
		s.has[x] = true
		s.keys = append(s.keys, x)
	}
}
func (s *OrderedSet) Has(x string) bool {
	if s == nil {
		return false
	}
	return s.has[x]
}
func (s *OrderedSet) Size() int {
	if s == nil {
		return 0
	}
	return len(s.keys)
}
func (s *OrderedSet) Delete(x string) {
	if !s.has[x] {
		return
	}
	delete(s.has, x)
	for i, k := range s.keys {
		if k == x {
			s.keys = append(s.keys[:i], s.keys[i+1:]...)
			break
		}
	}
}
func (s *OrderedSet) Values() []string {
	if s == nil {
		return nil
	}
	return append([]string(nil), s.keys...)
}

// ---------- 문자 도구 ----------
func kata2hira(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'ァ' && r <= 'ヶ' {
			r -= 0x60
		}
		b.WriteRune(r)
	}
	return b.String()
}

var toHira = kata2hira

func isKanjiRune(r rune) bool { return (r >= '一' && r <= '鿿') || r == '々' }
func isKanjiStr(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return s != "" && isKanjiRune(r)
}
func hasKanji(s string) bool {
	for _, r := range s {
		if isKanjiRune(r) {
			return true
		}
	}
	return false
}

var (
	reKanaOnly   = regexp.MustCompile(`^[ぁ-ゖァ-ヺー]+$`)
	reKanaAny    = regexp.MustCompile(`[ぁ-ゖァ-ヺー々]`)
	reHira       = regexp.MustCompile(`[ぁ-ゖ]`)
	reParticle   = regexp.MustCompile(`[のがをにでとはもへやかねよだじ]`)
	reKanaFollow = regexp.MustCompile(`[はがをにでとものへやか。、]`)
	reRuby       = regexp.MustCompile(`\[([^|\]]+)\|([^\]]+)\]`)
	reWordSent   = regexp.MustCompile(`^([^{}]*)\{([^{}]+)\}([^{}]*)$`)
	reLesson     = regexp.MustCompile(`^@(\d+)\s+(.+)$`)
	reTilde      = regexp.MustCompile(`[～〜]`)
)

func isKana(s string) bool { return reKanaAny.MatchString(s) }

func runes(s string) []string {
	out := make([]string, 0, len(s)/3)
	for _, r := range s {
		out = append(out, string(r))
	}
	return out
}
func rlen(s string) int { return utf8.RuneCountInString(s) }

// rslice: 글자(룬) 단위 slice — JS의 문자열 slice (모두 BMP라 UTF-16 단위와 같다)
func rslice(s string, a, b int) string {
	r := []rune(s)
	if a < 0 {
		a = 0
	}
	if b > len(r) {
		b = len(r)
	}
	if a >= b {
		return ""
	}
	return string(r[a:b])
}

// rindex: 글자 단위 indexOf (없으면 -1)
func rindex(s, sub string) int {
	i := strings.Index(s, sub)
	if i < 0 {
		return -1
	}
	return utf8.RuneCountInString(s[:i])
}
func firstRune(s string) string {
	for _, r := range s {
		return string(r)
	}
	return ""
}
func lastRune(s string) string {
	r, _ := utf8.DecodeLastRuneInString(s)
	if s == "" {
		return ""
	}
	return string(r)
}

// ---------- 줄 해석 ----------

/** [ ] 안의 | 는 구분자가 아니다 */
func splitFields(line string) []string {
	out := []string{}
	var cur strings.Builder
	depth := 0
	for _, ch := range line {
		if ch == '[' {
			depth++
		} else if ch == ']' {
			depth--
		}
		if ch == '|' && depth == 0 {
			out = append(out, cur.String())
			cur.Reset()
		} else {
			cur.WriteRune(ch)
		}
	}
	return append(out, cur.String())
}

func trimAll(f []string) []string {
	for i := range f {
		f[i] = strings.TrimSpace(f[i])
	}
	return f
}

func parseSentence(text string, idOf map[string]int) ([]Seg, error) {
	segs := []Seg{}
	pos := 0
	for _, m := range reRuby.FindAllStringSubmatchIndex(text, -1) {
		if m[0] > pos {
			segs = append(segs, Seg{T: text[pos:m[0]]})
		}
		t, r := text[m[2]:m[3]], text[m[4]:m[5]]
		seg := Seg{T: t, R: r}
		for _, ch := range runes(t) {
			if id, ok := idOf[ch]; ok {
				seg.K = append(seg.K, id)
			}
		}
		segs = append(segs, seg)
		pos = m[1]
	}
	if pos < len(text) {
		segs = append(segs, Seg{T: text[pos:]})
	}
	for _, s := range segs {
		if s.R == "" && hasKanji(s.T) {
			return nil, errors.New("후리가나 없는 한자: " + s.T)
		}
	}
	return segs, nil
}

func segText(seg []Seg) string {
	var b strings.Builder
	for _, s := range seg {
		b.WriteString(s.T)
	}
	return b.String()
}

func segHasKanji(seg []Seg, id int) bool {
	for _, s := range seg {
		for _, k := range s.K {
			if k == id {
				return true
			}
		}
	}
	return false
}

type wordSentLine struct {
	Key string
	Seg []Seg
	Ko  string
}

/**
 * 단어 예문 줄: *표기|읽기|예문|번역 — 예문에서 단어 자리를 {}로 감싼다
 * {} 안의 글자와 읽기는 표기·읽기와 같아야 한다 (빈칸 문제의 정답이 되므로 사전형 그대로)
 */
func parseWordSentenceLine(line string, idOf map[string]int) (*wordSentLine, error) {
	f := trimAll(splitFields(line[1:]))
	for len(f) < 4 {
		f = append(f, "")
	}
	t, r, text, ko := f[0], f[1], f[2], f[3]
	if t == "" || r == "" || text == "" || ko == "" {
		return nil, errors.New("단어 예문 형식: *표기|읽기|예문|번역")
	}
	m := reWordSent.FindStringSubmatch(text)
	if m == nil {
		return nil, errors.New("예문에서 단어 자리를 {}로 한 번 감싸 주세요: " + text)
	}
	mid, err := parseSentence(m[2], idOf)
	if err != nil {
		return nil, err
	}
	var mt, mr strings.Builder
	for i := range mid {
		mid[i].HL = true
		mt.WriteString(mid[i].T)
		if mid[i].R != "" {
			mr.WriteString(mid[i].R)
		} else {
			mr.WriteString(mid[i].T)
		}
	}
	midT, midR := mt.String(), toHira(mr.String())
	if midT != reTilde.ReplaceAllString(t, "") {
		return nil, errors.New("{} 안의 글자(" + midT + ")가 표기(" + t + ")와 다름")
	}
	if midR != toHira(r) {
		return nil, errors.New("{} 안의 읽기(" + midR + ")가 읽기(" + r + ")와 다름")
	}
	seg := []Seg{}
	if m[1] != "" {
		a, err := parseSentence(m[1], idOf)
		if err != nil {
			return nil, err
		}
		seg = append(seg, a...)
	}
	seg = append(seg, mid...)
	if m[3] != "" {
		b, err := parseSentence(m[3], idOf)
		if err != nil {
			return nil, err
		}
		seg = append(seg, b...)
	}
	return &wordSentLine{Key: t + "|" + toHira(r), Seg: seg, Ko: ko}, nil
}

type entry struct {
	C, CoreOn, CoreKun, KunOkuri, Mnemonic, Variant, Theme string
	Hun                                                    []string
	Words                                                  []KWord
	Sentences                                              []Sentence
}

/** 한 줄 → 한자 내용. 내용이 비어 있는(단어 칸이 빈) 줄은 nil */
func parseLine(line string, cat map[string]*CatalogKanji, idOf map[string]int) (*entry, error) {
	f := splitFields(line)
	if len(f) != 12 {
		return nil, errors.New("칸 수가 12가 아님(" + itoa(len(f)) + ")")
	}
	f = trimAll(f)
	c, hunF, onF, kunF, wordsF, s1, t1, s2, t2, mnemonic, variant, theme := f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7], f[8], f[9], f[10], f[11]
	base := cat[c]
	if base == nil {
		return nil, errors.New("상용한자가 아님: " + c)
	}
	if wordsF == "" {
		return nil, nil
	}
	hun := []string{}
	for _, h := range strings.Split(hunF, "/") {
		if h = strings.TrimSpace(h); h != "" {
			hun = append(hun, h)
		}
	}
	if len(hun) == 0 {
		return nil, errors.New("훈음이 비어 있음")
	}
	for _, h := range hun {
		if strings.Contains(h, "?") {
			return nil, errors.New("훈음이 비어 있음")
		}
	}
	onH := []string{}
	for _, o := range base.On {
		onH = append(onH, kata2hira(o))
	}
	stems := []string{}
	for _, k := range base.Kun {
		s := strings.ReplaceAll(strings.SplitN(k, ".", 2)[0], "-", "")
		if s != "" {
			stems = append(stems, s)
		}
	}
	words := []KWord{}
	for _, w := range strings.Split(wordsF, ";") {
		if strings.TrimSpace(w) == "" {
			continue
		}
		p := trimAll(strings.Split(w, ":"))
		for len(p) < 4 {
			p = append(p, "")
		}
		t, r, ko, flag := p[0], p[1], p[2], p[3]
		if t == "" || r == "" || ko == "" {
			return nil, errors.New("단어 형식: " + w)
		}
		if !strings.Contains(t, c) {
			return nil, errors.New("단어에 대상 한자가 없음: " + t)
		}
		if !reKanaOnly.MatchString(r) {
			return nil, errors.New("읽기는 가나로: " + r)
		}
		rt := "special"
		for _, o := range onH {
			if o != "" && (strings.Contains(r, o) || (rlen(o) > 1 && strings.Contains(r, rslice(o, 0, rlen(o)-1)+"っ"))) {
				rt = "on"
				break
			}
		}
		stemHit := false
		for _, s := range stems {
			if strings.Contains(r, s) {
				stemHit = true
				break
			}
		}
		allKanji := true
		for _, ch := range t {
			if !isKanjiRune(ch) {
				allKanji = false
			}
		}
		if stemHit && (rt == "special" || rlen(t) == 1 || !allKanji) {
			rt = "kun"
		}
		words = append(words, KWord{T: t, R: r, Ko: ko, Flag: flag, Rt: rt})
	}
	if len(words) == 0 {
		return nil, errors.New("단어가 없음")
	}
	sentences := []Sentence{}
	for _, st := range [][2]string{{s1, t1}, {s2, t2}} {
		if st[0] == "" {
			continue
		}
		if st[1] == "" {
			return nil, errors.New("예문 번역이 없음")
		}
		seg, err := parseSentence(st[0], idOf)
		if err != nil {
			return nil, err
		}
		if !segHasKanji(seg, base.ID) {
			return nil, errors.New("예문에 대상 한자가 없음: " + st[0])
		}
		sentences = append(sentences, Sentence{Seg: seg, Ko: st[1]})
	}
	if len(sentences) == 0 {
		return nil, errors.New("예문이 없음")
	}
	if theme != "" && themeByCode(theme) == nil {
		return nil, errors.New("주제 코드 오류: " + theme)
	}
	if base.Grade >= 3 && theme == "" {
		return nil, errors.New("3학년 이상은 주제 코드가 필요함")
	}
	dash := func(x string) string {
		if x == "-" {
			return ""
		}
		return x
	}
	return &entry{
		C: c, Hun: hun, CoreOn: dash(onF), CoreKun: strings.ReplaceAll(dash(kunF), ".", ""), KunOkuri: dash(kunF),
		Words: words, Sentences: sentences, Mnemonic: mnemonic, Variant: variant, Theme: theme,
	}, nil
}

// ---------- 단어 ----------
type unit struct {
	T, R string
	K    []int
}

/** 예문 조각 → 글자 단위(루비 조각은 한 덩어리) */
func sentUnits(seg []Seg) []unit {
	out := []unit{}
	for _, s := range seg {
		if s.R != "" {
			out = append(out, unit{T: s.T, R: s.R, K: s.K})
		} else {
			for _, ch := range runes(s.T) {
				out = append(out, unit{T: ch, R: ch})
			}
		}
	}
	return out
}

/** 글자 단위 → 예문 조각 (단어 자리는 hl 표시) */
func unitsToSeg(units []unit, a, b int) []Seg {
	seg := []Seg{}
	for i, u := range units {
		hl := i >= a && i < b
		n := len(seg)
		if len(u.K) == 0 && u.T == u.R && n > 0 && seg[n-1].R == "" && seg[n-1].HL == hl {
			seg[n-1].T += u.T
		} else if len(u.K) > 0 || u.T != u.R {
			seg = append(seg, Seg{T: u.T, R: u.R, K: u.K, HL: hl})
		} else {
			seg = append(seg, Seg{T: u.T, HL: hl})
		}
	}
	return seg
}

type orderedSent struct {
	keys []string
	m    map[string]Sentence
}

func (o *orderedSent) set(k string, s Sentence) {
	if _, ok := o.m[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.m[k] = s
}
func (o *orderedSent) values() []Sentence {
	out := []Sentence{}
	for _, k := range o.keys {
		out = append(out, o.m[k])
	}
	return out
}

/**
 * JLPT 단어 (words.json) + 뜻(용어집과 같은 사전) + 한자 예문 중 그 단어가 들어간 문장(최대 2개)
 * 가나 단어는 세 글자 이상만 문장에서 찾는다 (짧은 가나는 다른 말의 일부와 헷갈림)
 */
func buildWords(contentDir string, kanji []*Kanji, gloss map[string]string, idOf map[string]int, wordSent map[string]*orderedSent) ([]*Word, error) {
	file := filepath.Join(contentDir, "words.json")
	buf, err := os.ReadFile(file)
	if err != nil {
		if os.IsNotExist(err) {
			return []*Word{}, nil
		}
		return nil, err
	}
	var wf struct {
		Words []rawWord `json:"words"`
	}
	if err := json.Unmarshal(buf, &wf); err != nil {
		return nil, err
	}
	raw := wf.Words
	type sent struct {
		units []unit
		ko    string
		len   int
	}
	sents := []sent{}
	seen := map[string]bool{}
	for _, k := range kanji {
		for _, s := range k.Sentences {
			key := segText(s.Seg)
			if seen[key] {
				continue
			}
			seen[key] = true
			sents = append(sents, sent{units: sentUnits(s.Seg), ko: s.Ko, len: rlen(key)})
		}
	}
	sort.SliceStable(sents, func(a, b int) bool { return sents[a].len < sents[b].len })
	// 첫 글자 → [문장 번호, 위치] (짧은 문장 순): 단어마다 모든 문장을 훑지 않게
	index := map[string][][2]int{}
	for si, s := range sents {
		for ui, u := range s.units {
			ch := firstRune(u.T)
			index[ch] = append(index[ch], [2]int{si, ui})
		}
	}
	// 단어 표기의 모든 앞부분 (青 뒤에 い가 오면 青い의 일부인지 보려고)
	prefixes := map[string]bool{}
	for _, w := range raw {
		rs := []rune(w.T)
		for i := 1; i <= len(rs); i++ {
			prefixes[string(rs[:i])] = true
		}
	}
	out := []*Word{}
	for _, w := range raw {
		ko := gloss[w.T+"|"+w.R]
		if ko == "" {
			for _, a := range w.Alt {
				if g := gloss[a+"|"+w.R]; g != "" {
					ko = g
					break
				}
			}
		}
		if ko == "" {
			continue
		}
		chars := runes(reTilde.ReplaceAllString(w.T, ""))
		kanjiIDs := []int{}
		kana := true
		writable := w.Aff == ""
		for _, ch := range chars {
			if id, ok := idOf[ch]; ok {
				dup := false
				for _, x := range kanjiIDs {
					if x == id {
						dup = true
					}
				}
				if !dup {
					kanjiIDs = append(kanjiIDs, id)
				}
			}
			if isKanjiStr(ch) {
				kana = false
			}
			// 쓰기: 상용한자와 가나로만 된 단어
			if _, ok := idOf[ch]; !ok && !isKana(ch) {
				writable = false
			}
		}
		// 직접 쓴 단어 예문(*줄)을 먼저, 모자라면 한자 예문에서 찾는다
		ex := []Sentence{}
		if ws := wordSent[w.T+"|"+w.R]; ws != nil {
			ex = ws.values()
			if len(ex) > 2 {
				ex = ex[:2]
			}
		}
		usedSent := map[int]bool{}
		if w.Aff == "" && (!kana || len(chars) >= 3) {
			for _, p := range index[firstRune(w.T)] {
				si, i := p[0], p[1]
				if len(ex) >= 2 {
					break
				}
				if usedSent[si] {
					continue
				}
				u := sents[si].units
				t, r, j := "", "", i
				for j < len(u) && len(t) < len(w.T) && strings.HasPrefix(w.T, t+u[j].T) {
					t += u[j].T
					r += u[j].R
					j++
				}
				if t != w.T || toHira(r) != w.R {
					continue
				}
				// 더 긴 단어의 일부(青 ← 青い)면 뺀다
				if j < len(u) && len(u[j].K) == 0 && prefixes[w.T+u[j].T] {
					continue
				}
				// 한자로 끝나는 단어 뒤에 조사가 아닌 히라가나가 붙으면 활용형(青く 등)이니 뺀다
				if isKanjiStr(lastRune(w.T)) && j < len(u) && len(u[j].K) == 0 && reHira.MatchString(u[j].T) && !reParticle.MatchString(u[j].T) {
					continue
				}
				// 가나 단어는 앞뒤가 가나로 이어지면 다른 말의 일부일 수 있으니 뺀다
				if kana && ((i > 0 && isKana(u[i-1].T) && len(u[i-1].K) == 0) || (j < len(u) && isKana(u[j].T) && !reKanaFollow.MatchString(u[j].T))) {
					continue
				}
				ex = append(ex, Sentence{Seg: unitsToSeg(u, i, j), Ko: sents[si].ko})
				usedSent[si] = true
			}
		}
		out = append(out, &Word{ID: w.ID, T: w.T, R: w.R, Lv: w.Lv, Fq: w.Fq, Alt: w.Alt, Aff: w.Aff, Suru: w.Suru, Ko: ko, Kanji: kanjiIDs, Kana: kana, Writable: writable, Ex: ex})
	}
	return out, nil
}

/**
 * 읽기 목록(우선순위 순) + 예시 단어 뜻 붙이기.
 * study: 학습·퀴즈 대상 읽기 키(핵심 전부 + 자주 일부, 최대 4) / core: '익힘' 판정에 필요한 핵심 읽기 키
 */
func buildReadings(k *Kanji, list []rawReading, words []KWord, gloss map[string]string, e *entry) {
	anyEx := false
	for _, x := range list {
		if len(x.Ex) > 0 {
			anyEx = true
		}
	}
	type rex struct {
		T, R, Eum string
		Seg       []int
	}
	type rr struct {
		R, Type, Okuri string
		Tier           int
		Ex             []rex
	}
	items := []rr{}
	if !anyEx && len(words) > 0 {
		// 상용 단어 예시가 없는 한자(지명 등): 내용에 적힌 단어를 대표 읽기의 예시로 쓴다
		key, typ := e.CoreOn, "on"
		if key == "" {
			key, typ = e.CoreKun, "kun"
		}
		if key == "" {
			key = "?"
		}
		x := rr{R: key, Type: typ, Tier: 1}
		for _, w := range words {
			x.Ex = append(x.Ex, rex{T: w.T, R: w.R})
		}
		items = append(items, x)
	} else {
		for _, x := range list {
			y := rr{R: x.R, Type: x.Type, Tier: x.Tier, Okuri: x.Okuri}
			for _, ex := range x.Ex {
				y.Ex = append(y.Ex, rex{T: ex.T, R: ex.R, Eum: ex.Eum, Seg: ex.Seg})
			}
			items = append(items, y)
		}
	}
	readings := []Reading{}
	for _, x := range items {
		kana := x.R
		if x.Type == "on" {
			kana = toHira(x.R)
		}
		ex := []ReadEx{}
		for _, e := range x.Ex {
			ex = append(ex, ReadEx{T: e.T, R: e.R, Ko: gloss[e.T+"|"+e.R], Eum: e.Eum, At: e.Seg})
		}
		// 뜻이 있는 예시를 앞으로
		sort.SliceStable(ex, func(a, b int) bool { return ex[a].Ko != "" && ex[b].Ko == "" })
		readings = append(readings, Reading{Key: x.R, Type: x.Type, Tier: x.Tier, Okuri: x.Okuri, Kana: kana, Ex: ex})
	}
	core, tier2 := []string{}, []string{}
	for _, x := range readings {
		if len(x.Ex) == 0 || x.Tier > 2 {
			continue
		}
		if x.Tier == 1 {
			core = append(core, x.Key)
		} else if x.Tier == 2 {
			tier2 = append(tier2, x.Key)
		}
	}
	study := append(append([]string{}, core...), tier2...)
	if n := max(4, len(core)); len(study) > n {
		study = study[:n]
	}
	if len(core) == 0 && len(study) > 0 {
		core = append(core, study[0])
	}
	inEx := map[string]bool{}
	for _, x := range readings {
		for _, e := range x.Ex {
			inEx[e.T+"|"+e.R] = true
		}
	}
	extra := []KWord{}
	for _, w := range words {
		if !inEx[w.T+"|"+w.R] {
			extra = append(extra, w)
		}
	}
	k.Readings, k.Core, k.Study, k.ExtraWords = readings, core, study, extra
}

func readDir(dir string) []string {
	if dir == "" {
		return nil
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := []string{}
	for _, e := range ents {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".txt") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	out := []string{}
	for _, n := range names {
		out = append(out, filepath.Join(dir, n))
	}
	return out
}

func readLines(file string) ([]string, error) {
	buf, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	s := strings.TrimPrefix(string(buf), "\ufeff")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Split(s, "\n"), nil
}

func readCatalog(contentDir string) ([]*CatalogKanji, error) {
	buf, err := os.ReadFile(filepath.Join(contentDir, "catalog.json"))
	if err != nil {
		return nil, err
	}
	var c struct {
		Kanji []*CatalogKanji `json:"kanji"`
	}
	if err := json.Unmarshal(buf, &c); err != nil {
		return nil, err
	}
	return c.Kanji, nil
}

func loadContent(contentDir, baseDir, patchDir string) (*Content, error) {
	catalog, err := readCatalog(contentDir)
	if err != nil {
		return nil, err
	}
	cat := map[string]*CatalogKanji{}
	idOf := map[string]int{}
	for _, k := range catalog {
		cat[k.C] = k
		idOf[k.C] = k.ID
	}
	var readingsAll map[string][]rawReading
	buf, err := os.ReadFile(filepath.Join(contentDir, "readings.json"))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(buf, &readingsAll); err != nil {
		return nil, err
	}
	entries := map[string]*entry{}
	entryOrder := []string{}
	gloss := map[string]string{}
	glossOrder := []string{}
	setGloss := func(k, v string) {
		if _, ok := gloss[k]; !ok {
			glossOrder = append(glossOrder, k)
		}
		gloss[k] = v
	}
	extraSent := map[string]*orderedSent{}
	wordSent := map[string]*orderedSent{}
	lessons := []*Lesson{}
	report := &Report{Files: []*FileReport{}, Total: len(catalog)}

	read := func(file string, isBase bool) error {
		src := "patch"
		if isBase {
			src = "base"
		}
		r := &FileReport{File: filepath.Base(file), Source: src, Errors: []LineErr{}}
		lines, err := readLines(file)
		if err != nil {
			return err
		}
		for i, line := range lines {
			if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if strings.HasPrefix(line, "@") {
				if !isBase {
					continue
				}
				if m := reLesson.FindStringSubmatch(line); m != nil {
					g := 0
					for _, d := range m[1] {
						g = g*10 + int(d-'0')
					}
					lessons = append(lessons, &Lesson{ID: len(lessons) + 1, Grade: g, Title: strings.TrimSpace(m[2]), Kanji: []int{}})
				}
				continue
			}
			err := func() error {
				if strings.HasPrefix(line, "*") {
					ws, err := parseWordSentenceLine(line, idOf)
					if err != nil {
						return err
					}
					if wordSent[ws.Key] == nil {
						wordSent[ws.Key] = &orderedSent{m: map[string]Sentence{}}
					}
					wordSent[ws.Key].set(segText(ws.Seg), Sentence{Seg: ws.Seg, Ko: ws.Ko})
					r.Applied++
					return nil
				}
				if strings.HasPrefix(line, "+") {
					// 추가 예문: +한자|예문|번역 (같은 문장이 이미 있으면 무시)
					f := trimAll(splitFields(line[1:]))
					for len(f) < 3 {
						f = append(f, "")
					}
					c, sText, ko := f[0], f[1], f[2]
					if cat[c] == nil {
						return errors.New("상용한자가 아님: " + c)
					}
					if sText == "" || ko == "" {
						return errors.New("추가 예문 형식: +한자|예문|번역")
					}
					seg, err := parseSentence(sText, idOf)
					if err != nil {
						return err
					}
					if !segHasKanji(seg, idOf[c]) {
						return errors.New("예문에 대상 한자가 없음: " + sText)
					}
					if extraSent[c] == nil {
						extraSent[c] = &orderedSent{m: map[string]Sentence{}}
					}
					extraSent[c].set(sText, Sentence{Seg: seg, Ko: ko})
					r.Applied++
					return nil
				}
				f := splitFields(line)
				if len(f) == 3 {
					// 단어 뜻: 표기|읽기|뜻
					f = trimAll(f)
					if f[0] == "" || !reKanaOnly.MatchString(f[1]) || f[2] == "" {
						return errors.New("단어 뜻 형식: 표기|읽기|뜻")
					}
					setGloss(f[0]+"|"+f[1], f[2])
					r.Applied++
					return nil
				}
				e, err := parseLine(line, cat, idOf)
				if err != nil {
					return err
				}
				c0 := firstRune(line)
				if isBase && len(lessons) > 0 && cat[c0] != nil && cat[c0].Grade <= 2 {
					l := lessons[len(lessons)-1]
					id := idOf[c0]
					has := false
					for _, x := range l.Kanji {
						if x == id {
							has = true
						}
					}
					if !has {
						l.Kanji = append(l.Kanji, id)
					}
				}
				if e == nil {
					return nil
				}
				if _, ok := entries[e.C]; !ok {
					entryOrder = append(entryOrder, e.C)
				}
				entries[e.C] = e
				r.Applied++
				return nil
			}()
			if err != nil && len(r.Errors) < 200 {
				r.Errors = append(r.Errors, LineErr{Line: i + 1, C: firstRune(line), Msg: err.Error()})
			}
		}
		report.Files = append(report.Files, r)
		return nil
	}
	for _, f := range readDir(baseDir) {
		if err := read(f, true); err != nil {
			return nil, err
		}
	}
	for _, f := range readDir(patchDir) {
		if err := read(f, false); err != nil {
			return nil, err
		}
	}

	// 추가 예문은 한자 줄의 예문 뒤에 붙인다 (한자 줄을 패치로 바꿔도 유지)
	for c, m := range extraSent {
		e := entries[c]
		if e == nil {
			continue
		}
		have := map[string]bool{}
		for _, x := range e.Sentences {
			have[segText(x.Seg)] = true
		}
		for _, x := range m.values() {
			if !have[segText(x.Seg)] {
				e.Sentences = append(e.Sentences, x)
			}
		}
	}
	// 내용에 적힌 단어는 뜻 사전에도 넣는다 (glossary가 우선)
	for _, c := range entryOrder {
		for _, w := range entries[c].Words {
			if _, ok := gloss[w.T+"|"+w.R]; !ok {
				setGloss(w.T+"|"+w.R, w.Ko)
			}
		}
	}
	basicIDs := map[int]bool{}
	lessonOf := map[int]int{}
	for _, l := range lessons {
		for _, k := range l.Kanji {
			basicIDs[k] = true
			lessonOf[k] = l.ID
		}
	}
	kanji := []*Kanji{}
	for _, b := range catalog {
		e := entries[b.C]
		if e == nil {
			continue
		}
		if b.Grade <= 2 && !basicIDs[b.ID] {
			continue
		}
		theme := 0
		if b.Grade >= 3 {
			theme = themeByCode(e.Theme).ID
		}
		k := &Kanji{
			ID: b.ID, C: b.C, Grade: b.Grade, Lesson: lessonOf[b.ID], Theme: theme,
			Hun: e.Hun, CoreOn: e.CoreOn, CoreKun: e.CoreKun, KunOkuri: e.KunOkuri,
			On: b.On, Kun: b.Kun, Strokes: b.Strokes, Jlpt: b.Jlpt, Freq: b.Freq,
			Variant: e.Variant, Mnemonic: e.Mnemonic, Parts: b.Parts, Similar: b.Similar,
			Words: e.Words, Sentences: e.Sentences,
		}
		buildReadings(k, readingsAll[b.C], e.Words, gloss, e)
		kanji = append(kanji, k)
	}
	ready := map[int]bool{}
	for _, k := range kanji {
		ready[k.ID] = true
	}
	for _, k := range kanji {
		sim := []int{}
		for _, id := range k.Similar {
			if ready[id] {
				sim = append(sim, id)
			}
		}
		k.Similar = sim
	}
	freqOr := func(f int) int {
		if f == 0 {
			return 9999
		}
		return f
	}
	themes := []*Theme{}
	for _, t := range THEMES {
		tt := t
		ks := []*Kanji{}
		for _, k := range kanji {
			if k.Theme == t.ID {
				ks = append(ks, k)
			}
		}
		sort.SliceStable(ks, func(a, b int) bool {
			x, y := ks[a], ks[b]
			if x.Grade != y.Grade {
				return x.Grade < y.Grade
			}
			if freqOr(x.Freq) != freqOr(y.Freq) {
				return freqOr(x.Freq) < freqOr(y.Freq)
			}
			return x.ID < y.ID
		})
		tt.Kanji = []int{}
		for _, k := range ks {
			tt.Kanji = append(tt.Kanji, k.ID)
		}
		themes = append(themes, &tt)
	}
	grades := []GradeInfo{}
	gi := map[int]int{}
	for _, b := range catalog {
		i, ok := gi[b.Grade]
		if !ok {
			i = len(grades)
			gi[b.Grade] = i
			grades = append(grades, GradeInfo{Grade: b.Grade})
		}
		grades[i].Total++
		if ready[b.ID] {
			grades[i].Ready++
		}
	}
	// JS의 Object.values(정수 키) 순서: 키 오름차순
	sort.SliceStable(grades, func(a, b int) bool { return grades[a].Grade < grades[b].Grade })
	for _, l := range lessons {
		ks := []int{}
		for _, id := range l.Kanji {
			if ready[id] {
				ks = append(ks, id)
			}
		}
		l.Kanji = ks
	}
	words, err := buildWords(contentDir, kanji, gloss, idOf, wordSent)
	if err != nil {
		return nil, err
	}
	data := &Data{Lessons: lessons, Kanji: kanji, Themes: themes, Grades: grades, Words: words}
	report.Words = len(words)
	report.Ready = len(kanji)
	report.Grades = grades
	report.LoadedAt = time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	raw, err := jsonMarshal(data)
	if err != nil {
		return nil, err
	}
	sum := sha1.Sum(raw)
	etag := `"` + base64.RawURLEncoding.EncodeToString(sum[:])[:16] + `"`
	c := &Content{Raw: raw, Etag: etag, Data: data, Report: report, LessonCount: len(lessons),
		ByID: map[int]*Kanji{}, LessonByID: map[int]*Lesson{}, ThemeByID: map[int]*Theme{}, Alts: map[string]*OrderedSet{}, WordByID: map[int]*Word{}}
	for _, k := range kanji {
		c.ByID[k.ID] = k
	}
	for _, l := range lessons {
		c.LessonByID[l.ID] = l
	}
	for _, t := range themes {
		c.ThemeByID[t.ID] = t
	}
	// 단어 → 맞는 읽기 전부 (JMdict alts.json + 내용에 실린 예시·용어집). 읽기 퀴즈 오답에서 뺀다
	addAlt := func(t, r string) {
		if c.Alts[t] == nil {
			c.Alts[t] = NewSet()
		}
		c.Alts[t].Add(r)
	}
	if buf, err := os.ReadFile(filepath.Join(contentDir, "alts.json")); err == nil {
		var alts map[string][]string
		if err := json.Unmarshal(buf, &alts); err == nil {
			for t, rs := range alts {
				for _, r := range rs {
					addAlt(t, r)
				}
			}
		}
	}
	for _, key := range glossOrder {
		p := strings.SplitN(key, "|", 2)
		addAlt(p[0], p[1])
	}
	for _, k := range kanji {
		for _, x := range k.Readings {
			for _, e := range x.Ex {
				addAlt(e.T, e.R)
			}
		}
	}
	for _, w := range words {
		c.WordByID[w.ID] = w
	}
	return c, nil
}

// jsonMarshal: HTML 이스케이프 없이 (JS JSON.stringify와 같게)
func jsonMarshal(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}
