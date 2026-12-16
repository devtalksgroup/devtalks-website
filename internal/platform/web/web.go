package web

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"

	assets "github.com/smae1993/kerman_dev_community/web"
)

type Principal struct {
	ID             int64
	Username, Role string
	Permissions    map[string]bool
	MFAEnabled bool
}

func (u Principal) Can(permission string) bool {
	if u.ID == 0 {
		return false
	}
	if u.Role == "admin" {
		return true
	}
	if permission == "admin.access" {
		return len(u.Permissions) > 0
	}
	return u.Permissions[permission]
}
func Permit(permission string, next http.HandlerFunc) http.HandlerFunc {
	return Require(func(w http.ResponseWriter, r *http.Request) {
		if !User(r).Can(permission) {
			http.Error(w, "دسترسی غیرمجاز", 403)
			return
		}
		next(w, r)
	})
}

type contextKey int

const (
	userKey contextKey = iota
	csrfKey
)

func User(r *http.Request) Principal {
	u, _ := r.Context().Value(userKey).(Principal)
	return u
}
func WithUser(r *http.Request, u Principal) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), userKey, u))
}
func CSRF(r *http.Request) string { s, _ := r.Context().Value(csrfKey).(string); return s }

type Page struct {
	Title, Panel, CSRF, Error, Path string
	User                      Principal
	Data                      any
	Site Site
	SEO SEO
}
type View struct{ template *template.Template }

func NewView(files fs.FS, path string) View {
	base, err := assets.FS.ReadFile("layout.html")
	if err != nil {
		panic(err)
	}
	funcs := template.FuncMap{"hasPrefix": strings.HasPrefix}
	t := template.Must(template.New("layout").Funcs(funcs).Parse(string(base)))
	body, err := fs.ReadFile(files, path)
	if err != nil {
		panic(err)
	}
	return View{template.Must(t.Funcs(funcs).Parse(string(body)))}
}
func (v View) Render(w http.ResponseWriter, r *http.Request, status int, title, panel string, data any, message string) {
	var b bytes.Buffer
	err := v.template.ExecuteTemplate(&b, "layout", Page{Title:title,Panel:panel,CSRF:CSRF(r),Error:message,Path:r.URL.Path,User:User(r),Data:data,Site:SiteFrom(r),SEO:SEOFrom(r)})
	if err != nil {
		Error(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(b.Bytes())
}
func Error(w http.ResponseWriter, err error) {
	slog.Error("request failed", "error", err)
	http.Error(w, "خطای داخلی سرور", http.StatusInternalServerError)
}
func Redirect(w http.ResponseWriter, r *http.Request, path string) {
	http.Redirect(w, r, path, http.StatusSeeOther)
}
func Require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if User(r).ID == 0 {
			Redirect(w, r, "/login")
			return
		}
		next(w, r)
	}
}
func Admin(next http.HandlerFunc) http.HandlerFunc {
	return Require(func(w http.ResponseWriter, r *http.Request) {
		if User(r).Role != "admin" {
			http.Error(w, "دسترسی غیرمجاز", 403)
			return
		}
		next(w, r)
	})
}
func Token() (string, error) {
	var b [32]byte
	_, err := rand.Read(b[:])
	return hex.EncodeToString(b[:]), err
}
func Security(secure bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; object-src 'none'")
		if secure {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		if strings.HasPrefix(r.URL.Path, "/static/") || strings.HasPrefix(r.URL.Path, "/media/") || strings.HasPrefix(r.URL.Path, "/img/") || r.URL.Path == "/healthz" {
			if r.Method == "GET" || r.Method == "HEAD" {
				next.ServeHTTP(w, r)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		c, err := r.Cookie("community_csrf")
		token := ""
		if err == nil && len(c.Value) == 64 {
			if _, e := hex.DecodeString(c.Value); e == nil {
				token = c.Value
			}
		}
		if token == "" {
			token, err = Token()
			if err != nil {
				Error(w, err)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "community_csrf", Value: token, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
		}
		if r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" {
			r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
				if err = r.ParseMultipartForm(1 << 20); err != nil {
					http.Error(w, "درخواست نامعتبر", 400)
					return
				}
				defer r.MultipartForm.RemoveAll()
			} else if err = r.ParseForm(); err != nil {
				http.Error(w, "درخواست نامعتبر", 400)
				return
			}
			if subtle.ConstantTimeCompare([]byte(token), []byte(r.PostForm.Get("csrf"))) != 1 {
				http.Error(w, "درخواست نامعتبر؛ صفحه را تازه‌سازی کنید", 403)
				return
			}
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), csrfKey, token)))
	})
}
