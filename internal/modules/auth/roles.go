package auth

import (
	"database/sql"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

type Permission struct{ Key, Title string }

var permissions = []Permission{
	{"users.manage", "مدیریت کاربران و عضویت"},
	{"pages.manage", "مدیریت صفحات و پیام‌ها"},
	{"projects.manage", "مدیریت پروژه‌ها"},
	{"posts.manage", "مدیریت مقالات"},
	{"events.manage", "مدیریت رویدادها"},
	{"settings.manage", "تنظیمات پیامک"},
	{"audit.read", "مشاهده سوابق مدیریت"},
}
var roleSlug = regexp.MustCompile("^[a-z][a-z0-9-]{2,31}$")

type Role struct {
	ID          int64
	Slug, Title string
	Builtin     int
	Permissions map[string]bool
}
type RoleUser struct {
	ID       int64
	Username string
	Assigned map[int64]bool
}
type RolesData struct {
	Roles       []*Role
	Users       []*RoleUser
	Permissions []Permission
}

var rolesView = web.NewView(views, "views/roles.html")

func (h Handler) registerRoles(m *http.ServeMux) {
	m.HandleFunc("GET /admin/roles", web.Admin(h.roles))
	m.HandleFunc("POST /admin/roles", web.Admin(h.saveRole))
	m.HandleFunc("POST /admin/roles/{id}", web.Admin(h.saveRole))
	m.HandleFunc("POST /admin/roles/{id}/delete", web.Admin(h.deleteRole))
	m.HandleFunc("POST /admin/users/{id}/roles", web.Admin(h.assignRoles))
}
func (h Handler) roles(w http.ResponseWriter, r *http.Request) {
	d := RolesData{Permissions: permissions}
	roleMap := map[int64]*Role{}
	rows, err := h.Service.DB.QueryContext(r.Context(), "SELECT id,slug,title,builtin FROM roles ORDER BY id")
	if err != nil {
		web.Error(w, err)
		return
	}
	for rows.Next() {
		v := &Role{Permissions: map[string]bool{}}
		if err = rows.Scan(&v.ID, &v.Slug, &v.Title, &v.Builtin); err != nil {
			rows.Close()
			web.Error(w, err)
			return
		}
		d.Roles = append(d.Roles, v)
		roleMap[v.ID] = v
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		web.Error(w, err)
		return
	}
	rows, err = h.Service.DB.QueryContext(r.Context(), "SELECT role_id,permission FROM role_permissions")
	if err != nil {
		web.Error(w, err)
		return
	}
	for rows.Next() {
		var id int64
		var p string
		if err = rows.Scan(&id, &p); err != nil {
			rows.Close()
			web.Error(w, err)
			return
		}
		if v := roleMap[id]; v != nil {
			v.Permissions[p] = true
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		web.Error(w, err)
		return
	}
	users := map[int64]*RoleUser{}
	rows, err = h.Service.DB.QueryContext(r.Context(), "SELECT id,username FROM users WHERE role!='admin' ORDER BY id DESC LIMIT 200")
	if err != nil {
		web.Error(w, err)
		return
	}
	for rows.Next() {
		u := &RoleUser{Assigned: map[int64]bool{}}
		if err = rows.Scan(&u.ID, &u.Username); err != nil {
			rows.Close()
			web.Error(w, err)
			return
		}
		d.Users = append(d.Users, u)
		users[u.ID] = u
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		web.Error(w, err)
		return
	}
	rows, err = h.Service.DB.QueryContext(r.Context(), "SELECT user_id,role_id FROM user_roles")
	if err != nil {
		web.Error(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var u, role int64
		if err = rows.Scan(&u, &role); err != nil {
			web.Error(w, err)
			return
		}
		if user := users[u]; user != nil {
			user.Assigned[role] = true
		}
	}
	if err = rows.Err(); err != nil {
		web.Error(w, err)
		return
	}
	rolesView.Render(w, r, 200, "نقش‌ها و مجوزها", "admin", d, "")
}
func (h Handler) saveRole(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PostForm.Get("slug"))
	title := strings.TrimSpace(r.PostForm.Get("title"))
	if !roleSlug.MatchString(slug) || !web.Text(title, 160, true) {
		http.Error(w, "نام نقش معتبر نیست", 400)
		return
	}
	allowed := map[string]bool{}
	for _, p := range permissions {
		allowed[p.Key] = true
	}
	selected := map[string]bool{}
	for _, p := range r.PostForm["permission"] {
		if !allowed[p] {
			http.Error(w, "مجوز نامعتبر", 400)
			return
		}
		selected[p] = true
	}
	var id int64
	var err error
	tx, err := h.Service.DB.BeginTx(r.Context(), nil)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer tx.Rollback()
	if raw := r.PathValue("id"); raw != "" {
		id, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			http.NotFound(w, r)
			return
		}
		var oldSlug string
		var builtin int
		err = tx.QueryRowContext(r.Context(), "SELECT slug,builtin FROM roles WHERE id=?", id).Scan(&oldSlug, &builtin)
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			web.Error(w, err)
			return
		}
		if builtin == 1 {
			slug = oldSlug
		}
		var exists int
		if err = tx.QueryRowContext(r.Context(), "SELECT count(*) FROM roles WHERE slug=? AND id!=?", slug, id).Scan(&exists); err != nil {
			web.Error(w, err)
			return
		}
		if exists != 0 {
			http.Error(w, "نامک نقش تکراری است", 409)
			return
		}
		_, err = tx.ExecContext(r.Context(), "UPDATE roles SET slug=?,title=? WHERE id=?", slug, title, id)
	} else {
		res, e := tx.ExecContext(r.Context(), "INSERT INTO roles(slug,title) VALUES(?,?) ON CONFLICT(slug) DO NOTHING", slug, title)
		if e != nil {
			web.Error(w, e)
			return
		}
		n, e := res.RowsAffected()
		if e != nil {
			web.Error(w, e)
			return
		}
		if n != 1 {
			http.Error(w, "نامک نقش تکراری است", 409)
			return
		}
		id, err = res.LastInsertId()
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	if _, err = tx.ExecContext(r.Context(), "DELETE FROM role_permissions WHERE role_id=?", id); err != nil {
		web.Error(w, err)
		return
	}
	for p := range selected {
		if _, err = tx.ExecContext(r.Context(), "INSERT INTO role_permissions(role_id,permission) VALUES(?,?)", id, p); err != nil {
			web.Error(w, err)
			return
		}
	}
	if _, err = tx.ExecContext(r.Context(), "INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'role.save',?)", web.User(r).ID, id); err == nil {
		err = tx.Commit()
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/admin/roles")
}
func (h Handler) deleteRole(w http.ResponseWriter, r *http.Request) {
	tx, err := h.Service.DB.BeginTx(r.Context(), nil)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(r.Context(), "DELETE FROM roles WHERE id=? AND builtin=0", r.PathValue("id"))
	if err != nil {
		web.Error(w, err)
		return
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		http.Error(w, "نقش قابل حذف نیست", 409)
		return
	}
	if _, err = tx.ExecContext(r.Context(), "INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'role.delete',?)", web.User(r).ID, r.PathValue("id")); err == nil {
		err = tx.Commit()
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/admin/roles")
}
func (h Handler) assignRoles(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	assigned := map[int64]bool{}
	for _, raw := range r.PostForm["role"] {
		n, e := strconv.ParseInt(raw, 10, 64)
		if e != nil || n <= 0 || len(assigned) >= 100 {
			http.Error(w, "نقش نامعتبر", 400)
			return
		}
		assigned[n] = true
	}
	tx, err := h.Service.DB.BeginTx(r.Context(), nil)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer tx.Rollback()
	var base string
	err = tx.QueryRowContext(r.Context(), "SELECT role FROM users WHERE id=?", id).Scan(&base)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	if base == "admin" {
		http.Error(w, "تغییر نقش مدیر کل مجاز نیست", 403)
		return
	}
	if _, err = tx.ExecContext(r.Context(), "DELETE FROM user_roles WHERE user_id=?", id); err != nil {
		web.Error(w, err)
		return
	}
	for role := range assigned {
		var exists int
		if err = tx.QueryRowContext(r.Context(), "SELECT count(*) FROM roles WHERE id=?", role).Scan(&exists); err != nil {
			web.Error(w, err)
			return
		}
		if exists != 1 {
			http.Error(w, "نقش نامعتبر", 400)
			return
		}
		if _, err = tx.ExecContext(r.Context(), "INSERT INTO user_roles(user_id,role_id) VALUES(?,?)", id, role); err != nil {
			web.Error(w, err)
			return
		}
	}
	if _, err = tx.ExecContext(r.Context(), "INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'role.assign',?)", web.User(r).ID, id); err == nil {
		err = tx.Commit()
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/admin/roles")
}
