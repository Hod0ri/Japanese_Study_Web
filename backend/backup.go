package main

// DB 백업: kanji backup 결과파일.db — 실행 중에도 안전하게 한 파일로 복사한다 (VACUUM INTO)
import (
	"database/sql"
	"fmt"
	"os"
	"strings"
)

func backupMain(args []string) int {
	if len(args) != 1 {
		fmt.Println("사용법: kanji backup 결과파일.db")
		return 2
	}
	out := args[0]
	if _, err := os.Stat(out); err == nil {
		fmt.Println("이미 있는 파일이에요:", out)
		return 1
	}
	src := env("DB_FILE", "data/kanji.db")
	db, err := sql.Open("sqlite3", "file:"+src+"?mode=ro")
	if err != nil {
		fmt.Println(err)
		return 1
	}
	defer db.Close()
	if _, err := db.Exec("VACUUM INTO '" + strings.ReplaceAll(out, "'", "''") + "'"); err != nil {
		fmt.Println("백업 실패:", err)
		return 1
	}
	fmt.Println("백업 완료:", out)
	return 0
}
