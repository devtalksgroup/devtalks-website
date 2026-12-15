package notifications

import (
	"context"
	"database/sql"
	"embed"
	"net/http"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

//go:embed views/*.html
var views embed.FS
var indexView = web.NewView(views, "views/index.html")

type Execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func Add(ctx context.Context, db Execer, userID int64, title, body, link string) error {
	_, err := db.ExecContext(ctx, "INSERT INTO notifications(user_id,title,body,link) VALUES(?,?,?,?)", userID, title, body, link)
	return err
}

type Handler struct{ DB *sql.DB }
type Item struct {
	ID                      int64
	Title, Body, Link, Time string
	Unread                  bool
}

func (h Handler) Register(m *http.ServeMux) {
	m.HandleFunc("GET /dashboard/notifications", web.Require(h.index))
	m.HandleFunc("POST /dashboard/notifications/read", web.Require(h.readAll))
	m.HandleFunc("POST /dashboard/notifications/{id}/read", web.Require(h.read))
}
func (h Handler) index(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), "SELECT id,title,body,link,read_at,created_at FROM notifications WHERE user_id=? ORDER BY id DESC LIMIT 100", web.User(r).ID)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer rows.Close()
	var list []Item
	for rows.Next() {
		var i Item
		var read sql.NullInt64
		var ts int64
		if err = rows.Scan(&i.ID, &i.Title, &i.Body, &i.Link, &read, &ts); err != nil {
			web.Error(w, err)
			return
		}
		i.Unread = !read.Valid
		i.Time = time.Unix(ts, 0).UTC().Format("2006/01/02 15:04 UTC")
		list = append(list, i)
	}
	if err = rows.Err(); err != nil {
		web.Error(w, err)
		return
	}
	indexView.Render(w, r, 200, "اعلان‌ها", "member", list, "")
}
func (h Handler) readAll(w http.ResponseWriter, r *http.Request) {
	_, err := h.DB.ExecContext(r.Context(), "UPDATE notifications SET read_at=unixepoch() WHERE user_id=? AND read_at IS NULL", web.User(r).ID)
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/dashboard/notifications")
}
func (h Handler) read(w http.ResponseWriter, r *http.Request) {
	_, err := h.DB.ExecContext(r.Context(), "UPDATE notifications SET read_at=unixepoch() WHERE id=? AND user_id=? AND read_at IS NULL", r.PathValue("id"), web.User(r).ID)
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/dashboard/notifications")
}
