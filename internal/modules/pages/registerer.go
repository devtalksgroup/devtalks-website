package pages

import (
	"database/sql"
	"embed"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"html/template"
	"net"
	"crypto/sha256"
	"fmt"
	"github.com/smae1993/kerman_dev_community/internal/platform/markdown"

	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

//go:embed views/*.html
var views embed.FS
var homeView = web.NewView(views, "views/home.html")
var pageView = web.NewView(views, "views/page.html")
var contactView = web.NewView(views, "views/contact.html")
var adminView = web.NewView(views, "views/admin.html")

// Members lists the usernames of the static member profiles (for the
// sitemap and the home page count).
type Handler struct{ DB *sql.DB; PublicURL string; Members []string }
type Page struct{ Slug, Title, Body, SEOTitle, SEODescription string; Published int; HTML template.HTML }
type Message struct {
	ID                int64
	Name, Email, Body string
}
type AdminData struct {
	Pages    []Page
	Messages []Message
}

func (h Handler) Register(m *http.ServeMux) {
	h.registerAppearance(m)
	m.HandleFunc("GET /robots.txt",h.robots)
	m.HandleFunc("GET /sitemap.xml",h.sitemap)
	m.HandleFunc("GET /{$}", h.home)
	m.HandleFunc("GET /p/{slug}", h.show)
	m.HandleFunc("GET /contact", h.contact)
	m.HandleFunc("POST /contact", h.contact)
	m.HandleFunc("GET /admin/pages", web.Permit("pages.manage", h.admin))
	m.HandleFunc("POST /admin/pages", web.Permit("pages.manage", h.save))
	m.HandleFunc("POST /admin/contact/{id}/read", web.Permit("pages.manage", h.read))
}
func (h Handler) home(w http.ResponseWriter, r *http.Request) {
	var d HomeData
	err := h.DB.QueryRowContext(r.Context(), "SELECT (SELECT count(*) FROM projects WHERE status='published'),(SELECT count(*) FROM posts WHERE status='published'),(SELECT count(*) FROM events WHERE status='published' OR status='completed')").Scan(&d.Projects, &d.Posts, &d.Events)
	d.Members = len(h.Members)
	if err != nil {
		web.Error(w, err)
		return
	}
	d.LatestProjects, err = h.homeList(r, "SELECT id,title,summary FROM projects WHERE status='published' ORDER BY featured DESC,id DESC LIMIT 3")
	if err != nil {
		web.Error(w, err)
		return
	}
	d.LatestPosts, err = h.homeList(r, "SELECT id,title,summary FROM posts WHERE status='published' ORDER BY id DESC LIMIT 3")
	if err != nil {
		web.Error(w, err)
		return
	}
	d.UpcomingEvents, err = h.homeList(r, "SELECT id,title,summary FROM events WHERE status='published' AND starts_at>unixepoch() ORDER BY starts_at LIMIT 3")
	if err != nil {
		web.Error(w, err)
		return
	}
	homeView.Render(w, r, 200, "خانه", "", d, "")
}
func (h Handler) show(w http.ResponseWriter, r *http.Request) {
	var p Page
	err := h.DB.QueryRowContext(r.Context(), "SELECT slug,title,body,seo_title,seo_description,published FROM pages WHERE slug=? AND published=1", r.PathValue("slug")).Scan(&p.Slug, &p.Title, &p.Body,&p.SEOTitle,&p.SEODescription,&p.Published)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	p.HTML,err=markdown.Render(p.Body);if err!=nil{web.Error(w,err);return}
	pageView.Render(w, web.WithSEO(r,web.SEO{Title:p.SEOTitle,Description:p.SEODescription}), 200, p.Title, "", p, "")
}
func (h Handler) contact(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		contactView.Render(w, r, 200, "ارتباط با ما", "", r.URL.Query().Get("sent") == "1", "")
		return
	}
	ip,_,_:=net.SplitHostPort(r.RemoteAddr);if ip==""{ip=r.RemoteAddr};subject:=fmt.Sprintf("contact:%x",sha256.Sum256([]byte(ip)))
	var attempts int
	if err:=h.DB.QueryRowContext(r.Context(),"INSERT INTO login_attempts(subject,attempts,expires_at) VALUES(?,1,unixepoch()+600) ON CONFLICT(subject) DO UPDATE SET attempts=CASE WHEN expires_at<=unixepoch() THEN 1 ELSE attempts+1 END,expires_at=CASE WHEN expires_at<=unixepoch() THEN excluded.expires_at ELSE expires_at END RETURNING attempts",subject).Scan(&attempts);err!=nil{web.Error(w,err);return};if attempts>8{http.Error(w,"تعداد پیام‌ها زیاد است",429);return}
	name := strings.TrimSpace(r.PostForm.Get("name"))
	email := strings.TrimSpace(r.PostForm.Get("email"))
	body := strings.TrimSpace(r.PostForm.Get("body"))
	_, e := mail.ParseAddress(email)
	if name == "" || len(name) > 160 || e != nil || len(email) > 254 || body == "" || len(body) > 5000 {
		contactView.Render(w, r, 422, "ارتباط با ما", "", false, "اطلاعات واردشده معتبر نیست.")
		return
	}
	if _, err := h.DB.ExecContext(r.Context(), "INSERT INTO contact_messages(name,email,body) VALUES(?,?,?)", name, email, body); err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/contact?sent=1")
}
func (h Handler) admin(w http.ResponseWriter, r *http.Request) {
	var data AdminData
	rows, err := h.DB.QueryContext(r.Context(), "SELECT slug,title,body,seo_title,seo_description,published FROM pages ORDER BY slug")
	if err != nil {
		web.Error(w, err)
		return
	}
	for rows.Next() {
		var p Page
		if err = rows.Scan(&p.Slug, &p.Title, &p.Body,&p.SEOTitle,&p.SEODescription,&p.Published); err != nil {
			rows.Close()
			web.Error(w, err)
			return
		}
		data.Pages = append(data.Pages, p)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		web.Error(w, err)
		return
	}
	rows, err = h.DB.QueryContext(r.Context(), "SELECT id,name,email,body FROM contact_messages WHERE read_at IS NULL ORDER BY id DESC LIMIT 100")
	if err != nil {
		web.Error(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var m Message
		if err = rows.Scan(&m.ID, &m.Name, &m.Email, &m.Body); err != nil {
			web.Error(w, err)
			return
		}
		data.Messages = append(data.Messages, m)
	}
	if err = rows.Err(); err != nil {
		web.Error(w, err)
		return
	}
	adminView.Render(w, r, 200, "صفحات و پیام‌ها", "admin", data, "")
}
func (h Handler) save(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PostForm.Get("slug"))
	title := strings.TrimSpace(r.PostForm.Get("title"))
	body := strings.TrimSpace(r.PostForm.Get("body"))
	if len(slug) < 1 || len(slug) > 80 || strings.IndexFunc(slug, func(c rune) bool { return !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') }) >= 0 || title == "" || len(title) > 250 || body == "" || len(body) > 50000 {
		http.Error(w, "اطلاعات نامعتبر", 400)
		return
	}
	seoTitle:=strings.TrimSpace(r.PostForm.Get("seo_title"));seoDescription:=strings.TrimSpace(r.PostForm.Get("seo_description"));published:=1;if r.PostForm.Get("published")=="0"{published=0}
	if !web.Text(seoTitle,250,false)||!web.Text(seoDescription,500,false){http.Error(w,"SEO نامعتبر",400);return}
	_, err := h.DB.ExecContext(r.Context(), "INSERT INTO pages(slug,title,body,seo_title,seo_description,published) VALUES(?,?,?,?,?,?) ON CONFLICT(slug) DO UPDATE SET title=excluded.title,body=excluded.body,seo_title=excluded.seo_title,seo_description=excluded.seo_description,published=excluded.published,updated_at=unixepoch()", slug, title, body,seoTitle,seoDescription,published)
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/admin/pages")
}
func (h Handler) read(w http.ResponseWriter, r *http.Request) {
	_, err := h.DB.ExecContext(r.Context(), "UPDATE contact_messages SET read_at=unixepoch() WHERE id=?", r.PathValue("id"))
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/admin/pages")
}
