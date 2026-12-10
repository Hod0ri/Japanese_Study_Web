package main

// SQLite 연결과 스키마. 연결은 하나만 쓰고, API 처리는 전역 잠금으로 한 번에 하나씩 한다
// (예전 Node 서버의 동기식 DB 접근과 같은 동작 — 작은 서비스에는 이것이 가장 단순하고 안전하다).
import (
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

type Row map[string]any

func (r Row) I(k string) int {
	if r == nil {
		return 0
	}
	switch v := r[k].(type) {
	case int64:
		return int(v)
	case float64:
		return int(v)
	case int:
		return v
	case string:
		n, _ := strconv.Atoi(v)
		return n
	}
	return 0
}
func (r Row) S(k string) string {
	if r == nil {
		return ""
	}
	switch v := r[k].(type) {
	case string:
		return v
	case []byte:
		return string(v)
	case nil:
		return ""
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}
func (r Row) Null(k string) bool { return r == nil || r[k] == nil }

// Opt: 값이 없으면 nil (JSON null)
func (r Row) Opt(k string) any {
	if r == nil {
		return nil
	}
	return r[k]
}
func (r Row) Copy() Row {
	out := Row{}
	for k, v := range r {
		out[k] = v
	}
	return out
}

type DB struct {
	conn    *sql.Conn
	sqlDB   *sql.DB
	txDepth int
}

var ctxBg = context.Background()

const schema = `
PRAGMA journal_mode = WAL;
PRAGMA synchronous = NORMAL;
PRAGMA foreign_keys = ON;
PRAGMA busy_timeout = 5000;

CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY,
  login TEXT UNIQUE,
  nickname TEXT NOT NULL,
  pw_hash TEXT,
  role TEXT NOT NULL DEFAULT 'user',
  must_change INTEGER NOT NULL DEFAULT 0,
  tz TEXT NOT NULL DEFAULT 'Asia/Seoul',
  goal TEXT NOT NULL DEFAULT 'normal',
  furigana TEXT NOT NULL DEFAULT 'all',
  autoplay INTEGER NOT NULL DEFAULT 0,
  streak INTEGER NOT NULL DEFAULT 0,
  best INTEGER NOT NULL DEFAULT 0,
  last_goal_date TEXT,
  freezes INTEGER NOT NULL DEFAULT 0,
  next_lesson INTEGER NOT NULL DEFAULT 1,
  failed_logins INTEGER NOT NULL DEFAULT 0,
  locked_until INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  last_active INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
  token_hash TEXT PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id);
CREATE TABLE IF NOT EXISTS cards (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kanji_id INTEGER NOT NULL,
  kind TEXT NOT NULL,
  stage INTEGER NOT NULL DEFAULT 0,
  wrong INTEGER NOT NULL DEFAULT 0,
  last_wrong INTEGER NOT NULL DEFAULT 0,
  cstreak INTEGER NOT NULL DEFAULT 0,
  updated INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, kanji_id, kind)
);
CREATE TABLE IF NOT EXISTS sets (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  date TEXT NOT NULL,
  review TEXT NOT NULL,
  lesson INTEGER NOT NULL DEFAULT 0,
  preview INTEGER NOT NULL DEFAULT 0,
  step INTEGER NOT NULL DEFAULT 0,
  review_correct INTEGER NOT NULL DEFAULT 0,
  review_total INTEGER NOT NULL DEFAULT 0,
  started INTEGER NOT NULL,
  done_at INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, date)
);
CREATE TABLE IF NOT EXISTS daily (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  date TEXT NOT NULL,
  answered INTEGER NOT NULL DEFAULT 0,
  correct INTEGER NOT NULL DEFAULT 0,
  goal_met INTEGER NOT NULL DEFAULT 0,
  freeze_used INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, date)
);
CREATE TABLE IF NOT EXISTS review_log (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kanji_id INTEGER NOT NULL,
  ok INTEGER NOT NULL,
  date TEXT NOT NULL,
  at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_review_log ON review_log(user_id, date);
CREATE TABLE IF NOT EXISTS exams (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  week TEXT,
  scope TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'open',
  started INTEGER NOT NULL,
  deadline INTEGER NOT NULL DEFAULT 0,
  submitted INTEGER NOT NULL DEFAULT 0,
  score INTEGER NOT NULL DEFAULT 0,
  total INTEGER NOT NULL DEFAULT 0,
  grade TEXT,
  areas TEXT,
  comment TEXT,
  items TEXT NOT NULL,
  answers TEXT NOT NULL DEFAULT '{}'
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_exam_week ON exams(user_id, week) WHERE kind = 'weekly';
CREATE INDEX IF NOT EXISTS idx_exam_user ON exams(user_id, kind, started);
CREATE TABLE IF NOT EXISTS badges (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  badge TEXT NOT NULL,
  at INTEGER NOT NULL,
  PRIMARY KEY (user_id, badge)
);
CREATE TABLE IF NOT EXISTS wcards (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  word_id INTEGER NOT NULL,
  kind TEXT NOT NULL,
  stage INTEGER NOT NULL DEFAULT 0,
  wrong INTEGER NOT NULL DEFAULT 0,
  last_wrong INTEGER NOT NULL DEFAULT 0,
  cstreak INTEGER NOT NULL DEFAULT 0,
  updated INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, word_id, kind)
);
CREATE TABLE IF NOT EXISTS wsets (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  date TEXT NOT NULL,
  review TEXT NOT NULL,
  words TEXT NOT NULL,
  learned TEXT NOT NULL DEFAULT '[]',
  step INTEGER NOT NULL DEFAULT 0,
  review_correct INTEGER NOT NULL DEFAULT 0,
  review_total INTEGER NOT NULL DEFAULT 0,
  started INTEGER NOT NULL,
  done_at INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, date)
);
`

// 나중에 더한 열 (예전 DB 호환)
var addedColumns = []struct{ table, col, def string }{
	{"users", "daily_sets", "INTEGER NOT NULL DEFAULT 0"}, // 하루 세트 수: 0 = 매일 묻기
	{"sets", "target", "INTEGER NOT NULL DEFAULT 0"},      // 오늘 하기로 한 세트 수
	{"users", "writing", "INTEGER NOT NULL DEFAULT 1"},    // 복습에 쓰기 문제
	{"users", "on_kana", "TEXT NOT NULL DEFAULT 'kata'"},  // 음독 표기: kata | hira
	{"users", "theme", "INTEGER NOT NULL DEFAULT 0"},
	{"sets", "lk", "TEXT NOT NULL DEFAULT '[]'"}, // 본학습 한자 id 스냅숏
	{"sets", "pk", "TEXT NOT NULL DEFAULT '[]'"}, // 예습 한자 id 스냅숏
	{"sets", "xk", "TEXT NOT NULL DEFAULT '[]'"}, // 추가 학습으로 배운 한자 id
	{"users", "word_daily", "INTEGER NOT NULL DEFAULT 5"},
}

func openDB(file string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return nil, err
	}
	sdb, err := sql.Open("sqlite3", "file:"+file+"?_txlock=deferred")
	if err != nil {
		return nil, err
	}
	sdb.SetMaxOpenConns(1)
	conn, err := sdb.Conn(ctxBg)
	if err != nil {
		return nil, err
	}
	d := &DB{conn: conn, sqlDB: sdb}
	if _, err := conn.ExecContext(ctxBg, schema); err != nil {
		return nil, err
	}
	for _, a := range addedColumns {
		has := false
		for _, r := range d.All("PRAGMA table_info(" + a.table + ")") {
			if r.S("name") == a.col {
				has = true
			}
		}
		if !has {
			d.Exec("ALTER TABLE " + a.table + " ADD COLUMN " + a.col + " " + a.def)
		}
	}
	return d, nil
}

func (d *DB) Close() {
	d.conn.Close()
	d.sqlDB.Close()
}

func normArgs(args []any) []any {
	for i, a := range args {
		if b, ok := a.(bool); ok {
			if b {
				args[i] = 1
			} else {
				args[i] = 0
			}
		}
	}
	return args
}

func (d *DB) All(q string, args ...any) []Row {
	rows, err := d.conn.QueryContext(ctxBg, q, normArgs(args)...)
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	out := []Row{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			panic(err)
		}
		r := Row{}
		for i, c := range cols {
			v := vals[i]
			if b, ok := v.([]byte); ok {
				v = string(b)
			}
			if f, ok := v.(float64); ok && f == math.Trunc(f) && math.Abs(f) < 1e15 {
				v = int64(f)
			}
			r[c] = v
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		panic(err)
	}
	return out
}

func (d *DB) Get(q string, args ...any) Row {
	rows := d.All(q, args...)
	if len(rows) == 0 {
		return nil
	}
	return rows[0]
}

// Run: 바꾼 뒤 마지막 rowid
func (d *DB) Run(q string, args ...any) int64 {
	res, err := d.conn.ExecContext(ctxBg, q, normArgs(args)...)
	if err != nil {
		panic(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func (d *DB) Exec(q string) {
	if _, err := d.conn.ExecContext(ctxBg, q); err != nil {
		panic(err)
	}
}

// Tx: BEGIN IMMEDIATE … COMMIT (안에서 panic 하면 ROLLBACK). 겹쳐 부르면 바깥 것 하나만 쓴다
func (d *DB) Tx(fn func()) {
	if d.txDepth > 0 {
		fn()
		return
	}
	d.Exec("BEGIN IMMEDIATE")
	d.txDepth++
	ok := false
	defer func() {
		d.txDepth--
		if !ok {
			d.conn.ExecContext(ctxBg, "ROLLBACK")
		}
	}()
	fn()
	d.Exec("COMMIT")
	ok = true
}

// ---------- JSON 열 도우미 ----------
func jsonInts(s string) []int {
	out := []int{}
	if s == "" {
		return out
	}
	var raw []any
	if json.Unmarshal([]byte(s), &raw) != nil {
		return out
	}
	for _, v := range raw {
		if f, ok := v.(float64); ok {
			out = append(out, int(f))
		}
	}
	return out
}

func toJSON(v any) string {
	b, err := jsonMarshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func intsJoin(a []int) string {
	s := make([]string, len(a))
	for i, x := range a {
		s[i] = strconv.Itoa(x)
	}
	return strings.Join(s, ",")
}
