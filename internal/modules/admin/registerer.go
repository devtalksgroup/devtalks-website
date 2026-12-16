package admin

import (
	"database/sql"
	"embed"
	"net/http"

	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

//go:embed views/*.html
var views embed.FS
var dashboard = web.NewView(views, "views/dashboard.html")

type Handler struct{ DB *sql.DB }
type Stats struct{ Users, Members, Messages, Projects, Posts, Events, Registrations int }

func (h Handler) Register(m *http.ServeMux) {
	m.HandleFunc("GET /admin", web.Permit("admin.access", h.index))
	m.HandleFunc("GET /admin/audit", web.Permit("audit.read", h.audit))
}
func (h Handler) index(w http.ResponseWriter, r *http.Request) {
	var s Stats
	err := h.DB.QueryRowContext(r.Context(), "SELECT (SELECT count(*) FROM users),(SELECT count(*) FROM users WHERE role='member' AND active=1),(SELECT count(*) FROM contact_messages WHERE read_at IS NULL),(SELECT count(*) FROM projects WHERE status='pending'),(SELECT count(*) FROM posts WHERE status='pending' AND is_draft=0),(SELECT count(*) FROM events WHERE status='published'),(SELECT count(*) FROM event_registrations WHERE status='registered')").Scan(&s.Users, &s.Members, &s.Messages, &s.Projects, &s.Posts, &s.Events, &s.Registrations)
	if err != nil {
		web.Error(w, err)
		return
	}
	dashboard.Render(w, r, 200, "مدیریت انجمن", "admin", s, "")
}
