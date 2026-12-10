package main

// 콘텐츠 패치 파일 검사: kanji check 파일.txt [파일2.txt ...]
// 서버와 같은 규칙으로 읽어서, 적용될 줄 수와 건너뛸 줄(오류)을 보여 준다.
import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func checkMain(files []string) int {
	dir := env("CONTENT_DIR", "content")
	catalog, err := readCatalog(dir)
	if err != nil {
		fmt.Println("catalog.json 을 읽을 수 없습니다:", err)
		return 2
	}
	cat := map[string]*CatalogKanji{}
	idOf := map[string]int{}
	for _, k := range catalog {
		cat[k.C] = k
		idOf[k.C] = k.ID
	}
	var words map[string]bool
	if buf, err := os.ReadFile(filepath.Join(dir, "words.json")); err == nil {
		var wf struct {
			Words []rawWord `json:"words"`
		}
		if json.Unmarshal(buf, &wf) == nil {
			words = map[string]bool{}
			for _, w := range wf.Words {
				words[w.T+"|"+w.R] = true
			}
		}
	}
	if len(files) == 0 {
		fmt.Println("사용법: kanji check 파일.txt [...]")
		return 2
	}
	badN := 0
	for _, file := range files {
		ok, empty, gl, xs, ws := 0, 0, 0, 0, 0
		errs := []string{}
		seen := map[string]int{}
		lines, err := readLines(file)
		if err != nil {
			fmt.Println(file, err)
			badN++
			continue
		}
		for i, line := range lines {
			if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "@") {
				continue
			}
			err := func() error {
				if strings.HasPrefix(line, "*") {
					x, err := parseWordSentenceLine(line, idOf)
					if err != nil {
						return err
					}
					if words != nil && !words[x.Key] {
						return fmt.Errorf("단어 목록에 없는 단어: %s", x.Key)
					}
					ws++
					return nil
				}
				if strings.HasPrefix(line, "+") {
					f := trimAll(splitFields(line[1:]))
					for len(f) < 3 {
						f = append(f, "")
					}
					c, sText, ko := f[0], f[1], f[2]
					if cat[c] == nil {
						return fmt.Errorf("상용한자가 아님: %s", c)
					}
					if sText == "" || ko == "" {
						return fmt.Errorf("추가 예문 형식: +한자|예문|번역")
					}
					seg, err := parseSentence(sText, idOf)
					if err != nil {
						return err
					}
					if !segHasKanji(seg, idOf[c]) {
						return fmt.Errorf("예문에 대상 한자가 없음: %s", sText)
					}
					xs++
					return nil
				}
				f := splitFields(line)
				if len(f) == 3 {
					f = trimAll(f)
					if f[0] == "" || !reKanaOnly.MatchString(f[1]) || f[2] == "" {
						return fmt.Errorf("단어 뜻 형식: 표기|읽기|뜻")
					}
					gl++
					return nil
				}
				e, err := parseLine(line, cat, idOf)
				if err != nil {
					return err
				}
				if e == nil {
					empty++
					return nil
				}
				if n, dup := seen[e.C]; dup {
					errs = append(errs, fmt.Sprintf("%d: %s 같은 파일 %d번째 줄과 겹침(나중 줄이 적용됨)", i+1, e.C, n))
				}
				seen[e.C] = i + 1
				if len(e.Sentences) < 2 {
					errs = append(errs, fmt.Sprintf("%d: %s 참고 — 예문이 1개", i+1, e.C))
				}
				ok++
				return nil
			}()
			if err != nil {
				errs = append(errs, fmt.Sprintf("%d: %s %s", i+1, firstRune(line), err.Error()))
				badN++
			}
		}
		fmt.Printf("%s: 적용 %d자, 단어 뜻 %d개, 추가 예문 %d개, 단어 예문 %d개, 비어 있음 %d줄, 알림 %d개\n", filepath.Base(file), ok, gl, xs, ws, empty, len(errs))
		for _, e := range errs {
			fmt.Println("  " + e)
		}
	}
	if badN > 0 {
		return 1
	}
	return 0
}
