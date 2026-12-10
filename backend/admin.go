package main

// 관리자: 회원 목록, 비밀번호 초기화, 잠금 해제, 콘텐츠 다시 읽기
import (
	"strconv"
	"strings"
)

func statusOf(u Row, ipLocked map[string]bool) string {
	if int64(u.I("locked_until")) > nowMs() || ipLocked[u.S("login")] {
		return "locked"
	}
	if u.I("must_change") != 0 {
		return "must_change"
	}
	return "ok"
}

// lockedCount: 계정 잠금 또는 어느 IP에서 잠긴 회원 수
func lockedCount(c *Ctx) int {
	n := 0
	ipLocked := map[string]bool{}
	for _, l := range lockedLogins() {
		ipLocked[l] = true
	}
	for _, u := range c.db.All("SELECT login, locked_until FROM users WHERE role != 'guest' AND login IS NOT NULL") {
		if int64(u.I("locked_until")) > nowMs() || ipLocked[u.S("login")] {
			n++
		}
	}
	return n
}

var adminRoutes = map[string]func(*Ctx) any{
	"GET /api/admin/content": func(c *Ctx) any {
		c.admin()
		return c.content.Report
	},
	"POST /api/admin/content/reload": func(c *Ctx) any {
		c.admin()
		rep, err := reloadContent()
		if err != nil {
			panic(httpErr(400, "다시 읽지 못했어요: "+err.Error()))
		}
		return rep
	},

	"GET /api/admin/users": func(c *Ctx) any {
		c.admin()
		qs := strings.ToLower(strings.TrimSpace(c.query.Get("q")))
		filter := c.query.Get("filter")
		if filter == "" {
			filter = "all"
		}
		page, _ := strconv.Atoi(c.query.Get("page"))
		if page < 1 {
			page = 1
		}
		size := 20
		where := []string{"role != 'guest'"}
		args := []any{}
		if qs != "" {
			where = append(where, "(login LIKE ? OR lower(nickname) LIKE ?)")
			args = append(args, "%"+qs+"%", "%"+qs+"%")
		}
		locked := lockedLogins()
		ipLocked := map[string]bool{}
		for _, l := range locked {
			ipLocked[l] = true
		}
		if filter == "locked" {
			// 계정 잠금 + 어느 IP에서 잠긴 아이디
			cond := "locked_until > ?"
			args = append(args, nowMs())
			if len(locked) > 0 {
				cond += " OR login IN (" + strings.TrimSuffix(strings.Repeat("?,", len(locked)), ",") + ")"
				for _, l := range locked {
					args = append(args, l)
				}
			}
			where = append(where, "("+cond+")")
		}
		if filter == "must_change" {
			where = append(where, "must_change = 1")
		}
		w := strings.Join(where, " AND ")
		total := c.db.Get("SELECT COUNT(*) n FROM users WHERE "+w, args...).I("n")
		rows := c.db.All(`SELECT u.*, (SELECT MAX(date) FROM daily d WHERE d.user_id = u.id AND d.answered > 0) last_study
      FROM users u WHERE `+w+` ORDER BY u.created_at DESC LIMIT ? OFFSET ?`, append(args, size, (page-1)*size)...)
		users := []M{}
		for _, u := range rows {
			users = append(users, M{
				"id": u.I("id"), "login": u.Opt("login"), "nickname": u.S("nickname"), "role": u.S("role"),
				"joined": todayAt("Asia/Seoul", int64(u.I("created_at"))), "lastStudy": u.Opt("last_study"), "status": statusOf(u, ipLocked),
			})
		}
		return M{"total": total, "page": page, "size": size, "users": users}
	},

	"GET /api/admin/stats": func(c *Ctx) any {
		c.admin()
		d := today("Asia/Seoul")
		n := func(q string, a ...any) int { return c.db.Get(q, a...).I("n") }
		return M{
			"members":    n("SELECT COUNT(*) n FROM users WHERE role != 'guest'"),
			"guests":     n("SELECT COUNT(*) n FROM users WHERE role = 'guest'"),
			"doneToday":  n("SELECT COUNT(*) n FROM sets WHERE date = ? AND step = 3", d),
			"locked":     lockedCount(c),
			"mustChange": n("SELECT COUNT(*) n FROM users WHERE must_change = 1"),
		}
	},

	"POST /api/admin/users/:id/reset-password": func(c *Ctx) any {
		me := c.admin()
		id, _ := strconv.Atoi(c.params["id"])
		u := c.db.Get("SELECT * FROM users WHERE id = ? AND role != 'guest'", id)
		if u == nil {
			panic(httpErr(404, "회원을 찾을 수 없어요."))
		}
		if u.S("role") == "admin" && u.I("id") != me.I("id") {
			panic(httpErr(403, "다른 관리자의 비밀번호는 초기화할 수 없어요."))
		}
		temp := tempPassword()
		c.db.Run("UPDATE users SET pw_hash = ?, must_change = 1, failed_logins = 0, locked_until = 0 WHERE id = ?", hashPassword(temp), u.I("id"))
		clearLoginLocks(u.S("login"))
		c.db.Run("DELETE FROM sessions WHERE user_id = ?", u.I("id"))
		return M{"login": u.Opt("login"), "tempPassword": temp}
	},

	"POST /api/admin/users/:id/unlock": func(c *Ctx) any {
		c.admin()
		id, _ := strconv.Atoi(c.params["id"])
		c.db.Run("UPDATE users SET locked_until = 0, failed_logins = 0 WHERE id = ?", id)
		if u := userByID(c.db, id); u != nil {
			clearLoginLocks(u.S("login"))
		}
		return M{"ok": true}
	},
}
