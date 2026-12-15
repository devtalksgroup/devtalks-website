package auth

import (
	"database/sql"
	"embed"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/smae1993/kerman_dev_community/internal/platform/sms"
	"github.com/smae1993/kerman_dev_community/internal/platform/mailer"
	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

//go:embed views/*.html
var views embed.FS
var loginView = web.NewView(views, "views/login.html")
var dashboardView = web.NewView(views, "views/dashboard.html")
var usersView = web.NewView(views, "views/users.html")

type Handler struct {
	Service Service
	Secure  bool
	RequireAdminMFA bool
	Secret  string
	SMS     sms.Configured
	Mail mailer.Configured
	GitHub  GitHub
}

func (h Handler) Register(m *http.ServeMux) {
	h.registerSecurity(m)
	h.registerCommunications(m)
	m.HandleFunc("GET /login", h.login)
	m.HandleFunc("GET /login/otp", h.otp)
	m.HandleFunc("POST /login/otp", h.otp)
	m.HandleFunc("GET /auth/github", h.githubStart)
	m.HandleFunc("GET /auth/github/callback", h.githubCallback)
	m.HandleFunc("POST /dashboard/github/link", web.Require(h.githubStart))
	m.HandleFunc("POST /login", h.login)
	m.HandleFunc("GET /register", h.register)
	m.HandleFunc("POST /register", h.register)
	m.HandleFunc("POST /logout", web.Require(h.logout))
	m.HandleFunc("GET /dashboard", web.Require(h.dashboard))
	m.HandleFunc("GET /admin/users", web.Permit("users.manage", h.users))
	h.registerRoles(m)
	m.HandleFunc("POST /admin/users/{id}", web.Permit("users.manage", h.updateUser))
}
func (h Handler) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("community_session"); err == nil {
			u, e := h.Service.Session(r.Context(), c.Value)
			if e == nil {
				r = web.WithUser(r, u)
				if h.RequireAdminMFA && u.Can("admin.access") && !u.MFAEnabled && (r.URL.Path=="/admin"||strings.HasPrefix(r.URL.Path,"/admin/")){web.Redirect(w,r,"/dashboard/security?required=1");return}
			} else if errors.Is(e, sql.ErrNoRows) && !strings.HasPrefix(r.URL.Path,"/static/") && r.URL.Path!="/healthz" && r.URL.Path!="/login/mfa" {
				if _, pendingErr:=h.pending(r);pendingErr==nil{ web.Redirect(w,r,"/login/mfa");return } else if !errors.Is(pendingErr,sql.ErrNoRows){web.Error(w,pendingErr);return}
			} else if !errors.Is(e, sql.ErrNoRows) {
				web.Error(w, e)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
func (h Handler) cookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: "community_session", Value: token, Path: "/", HttpOnly: true, Secure: h.Secure, SameSite: http.SameSiteLaxMode, MaxAge: maxAge})
}
func (h Handler) login(w http.ResponseWriter, r *http.Request) {
	if web.User(r).ID != 0 {
		web.Redirect(w, r, "/dashboard")
		return
	}
	if r.Method == "GET" {
		loginView.Render(w, r, 200, "ورود", "auth", false, "")
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip == "" {
		ip = r.RemoteAddr
	}
	token, err := h.Service.Login(r.Context(), r.PostForm.Get("username"), r.PostForm.Get("password"), ip)
	if errors.Is(err, ErrInvalid) || errors.Is(err, ErrRate) {
		loginView.Render(w, r, 422, "ورود", "auth", false, err.Error())
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	h.cookie(w, token, 604800)
	web.Redirect(w, r, "/dashboard")
}
func (h Handler) register(w http.ResponseWriter, r *http.Request) {
	if web.User(r).ID != 0 {
		web.Redirect(w, r, "/dashboard")
		return
	}
	if r.Method == "GET" {
		loginView.Render(w, r, 200, "عضویت", "auth", true, "")
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip == "" {
		ip = r.RemoteAddr
	}
	err := h.Service.throttle(r.Context(), "register:"+ip, 12)
	if errors.Is(err, ErrRate) {
		loginView.Render(w, r, 429, "عضویت", "auth", true, err.Error())
		return
	}
	if err == nil {
		err = h.Service.Register(r.Context(), r.PostForm.Get("username"), r.PostForm.Get("password"))
	}
	if errors.Is(err, ErrUsernameTaken){loginView.Render(w,r,422,"عضویت","auth",true,"نام کاربری در دسترس نیست.");return}
	if errors.Is(err, ErrInvalid) {
		loginView.Render(w, r, 422, "عضویت", "auth", true, "نام کاربری انگلیسی ۳ تا ۳۲ کاراکتر و رمز عبور حداقل ۱۲ کاراکتر لازم است.")
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/login")
}
func (h Handler) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("community_session"); err == nil {
		if err = h.Service.Logout(r.Context(), c.Value); err != nil {
			web.Error(w, err)
			return
		}
	}
	h.cookie(w, "", -1)
	web.Redirect(w, r, "/")
}

type userRow struct {
	ID             int64
	Username, Role string
	Active         int
}

func (h Handler) users(w http.ResponseWriter, r *http.Request) {
	page:=web.Paginate(r,50)
	rows, err := h.Service.DB.QueryContext(r.Context(), "SELECT id,username,role,active FROM users ORDER BY id DESC LIMIT ? OFFSET ?",page.Limit+1,page.Offset)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer rows.Close()
	var list []userRow
	for rows.Next() {
		var u userRow
		if err = rows.Scan(&u.ID, &u.Username, &u.Role, &u.Active); err != nil {
			web.Error(w, err)
			return
		}
		list = append(list, u)
	}
	if err = rows.Err(); err != nil {
		web.Error(w, err)
		return
	}
	usersView.Render(w, r, 200, "مدیریت کاربران", "admin", web.ListPage(r,page,list), "")
}
func (h Handler) updateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	role := r.PostForm.Get("role")
	active := r.PostForm.Get("active")
	if err != nil || id == web.User(r).ID || (role != "user" && role != "member") || (active != "0" && active != "1") {
		http.Error(w, "درخواست نامعتبر", 400)
		return
	}
	tx, err := h.Service.DB.BeginTx(r.Context(), nil)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(r.Context(), "UPDATE users SET role=?,active=? WHERE id=? AND role!='admin'", role, active, id)
	if err != nil {
		web.Error(w, err)
		return
	}
	n, _ := result.RowsAffected()
	if n != 1 {
		http.NotFound(w, r)
		return
	}
	if _, err = tx.ExecContext(r.Context(), "DELETE FROM sessions WHERE user_id=?", id); err == nil {
		_, err = tx.ExecContext(r.Context(), "INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'user.update',?)", web.User(r).ID, strconv.FormatInt(id, 10))
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/admin/users")
}
