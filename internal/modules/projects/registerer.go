package projects

import (
	"database/sql"
	"embed"
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/smae1993/kerman_dev_community/internal/modules/notifications"
	
	"github.com/smae1993/kerman_dev_community/internal/platform/githubapi"
	"github.com/smae1993/kerman_dev_community/internal/platform/markdown"
	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

//go:embed views/*.html
var views embed.FS
var indexView = web.NewView(views, "views/index.html")
var detailView = web.NewView(views, "views/show.html")
var ownView = web.NewView(views, "views/own.html")
var editView = web.NewView(views, "views/edit.html")
var adminView = web.NewView(views, "views/admin.html")

type Handler struct{ DB *sql.DB }
type Item struct {
	ID, OwnerID                                         int64
	Title, Summary, Body, ExternalURL, Status, Username string
	HTML                                                template.HTML
	GitHub                                              bool
	Metadata                                            *githubapi.Metadata
}

const columns = "p.id,p.owner_id,p.title,p.summary,p.body,p.external_url,p.status,u.username"
const joined = " FROM projects p JOIN users u ON u.id=p.owner_id "

func scan(row interface{ Scan(...any) error }) (Item, error) {
	var i Item
	err := row.Scan(&i.ID, &i.OwnerID, &i.Title, &i.Summary, &i.Body, &i.ExternalURL, &i.Status, &i.Username)
	_, _, i.GitHub = githubapi.ParseRepository(i.ExternalURL)
	return i, err
}
func (h Handler) Register(m *http.ServeMux) {
	h.registerTeam(m)
	m.HandleFunc("GET /projects", h.catalog)
	m.HandleFunc("GET /projects/{id}", h.show)
	m.HandleFunc("GET /dashboard/projects", web.Require(h.own))
	m.HandleFunc("POST /dashboard/projects/{id}/sync", web.Require(h.syncGitHub))
	m.HandleFunc("GET /dashboard/projects/new", web.Require(h.edit))
	m.HandleFunc("POST /dashboard/projects/new", web.Require(h.save))
	m.HandleFunc("GET /dashboard/projects/{id}/edit", web.Require(h.edit))
	m.HandleFunc("POST /dashboard/projects/{id}/edit", web.Require(h.save))
	m.HandleFunc("GET /admin/projects", web.Permit("projects.manage", h.admin))
	m.HandleFunc("POST /admin/projects/{id}/review", web.Permit("projects.manage", h.review))
	m.HandleFunc("POST /admin/projects/{id}/feature",web.Permit("projects.manage",h.feature))
}
func (h Handler) show(w http.ResponseWriter, r *http.Request) {
	i, err := scan(h.DB.QueryRowContext(r.Context(), "SELECT "+columns+joined+" WHERE p.id=? AND p.status='published'", r.PathValue("id")))
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	i.Metadata, err = h.metadata(r, i)
	if err != nil {
		web.Error(w, err)
		return
	}
	i.HTML, err = markdown.Render(i.Body)
	if err != nil {
		web.Error(w, err)
		return
	}
	team,err:=h.teamData(r,i,false);if err!=nil{web.Error(w,err);return}
	detailView.Render(w,web.WithSEO(r,web.SEO{Title:i.Title,Description:i.Summary}),200,i.Title,"",TeamData{i,team},"")
}
func (h Handler) list(r *http.Request, where string, args ...any) ([]Item, error) {
	return h.listPage(r,where,100,0,args...)
}
func (h Handler) listPage(r *http.Request, where string, limit,offset int,args ...any) ([]Item,error) {
	args=append(args,limit,offset)
	rows, err := h.DB.QueryContext(r.Context(), "SELECT "+columns+joined+where+" ORDER BY p.id DESC LIMIT ? OFFSET ?", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Item
	for rows.Next() {
		i, e := scan(rows)
		if e != nil {
			return nil, e
		}
		list = append(list, i)
	}
	return list, rows.Err()
}
func (h Handler) own(w http.ResponseWriter, r *http.Request) {
	items, err := h.list(r, " WHERE p.owner_id=?", web.User(r).ID)
	if err != nil {
		web.Error(w, err)
		return
	}
	ownView.Render(w, r, 200, "پروژه‌ها من", "member", items, "")
}
func (h Handler) edit(w http.ResponseWriter, r *http.Request) {
	var i Item
	var err error
	if id := r.PathValue("id"); id != "" {
		i, err = scan(h.DB.QueryRowContext(r.Context(), "SELECT "+columns+joined+" WHERE p.id=? AND p.owner_id=?", id, web.User(r).ID))
	}
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	editView.Render(w, r, 200, "ویرایش پروژه", "member", i, "")
}
func (h Handler) save(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	i := Item{Title: strings.TrimSpace(r.PostForm.Get("title")), Summary: strings.TrimSpace(r.PostForm.Get("summary")), Body: strings.TrimSpace(r.PostForm.Get("body")), ExternalURL: strings.TrimSpace(r.PostForm.Get("external_url"))}
	if id != "" {
		var err error
		i.ID, err = strconv.ParseInt(id, 10, 64)
		if err != nil || i.ID <= 0 {
			http.NotFound(w, r)
			return
		}
	}
	if !web.Text(i.Title, 250, true) || !web.Text(i.Summary, 1500, true) || !web.Text(i.Body, 60000, true) || !web.ValidURL(i.ExternalURL) {
		editView.Render(w, r, 422, "ویرایش پروژه", "member", i, "اطلاعات واردشده معتبر نیست.")
		return
	}
	var result sql.Result
	var err error
	if i.ID == 0 {
		result, err = h.DB.ExecContext(r.Context(), "INSERT INTO projects(owner_id,title,summary,body,external_url) VALUES(?,?,?,?,?)", web.User(r).ID, i.Title, i.Summary, i.Body, i.ExternalURL)
	} else {
		result, err = h.DB.ExecContext(r.Context(), "UPDATE projects SET title=?,summary=?,body=?,external_url=?,status='pending',updated_at=unixepoch() WHERE id=? AND owner_id=?", i.Title, i.Summary, i.Body, i.ExternalURL, i.ID, web.User(r).ID)
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	n, err := result.RowsAffected()
	if err != nil {
		web.Error(w, err)
		return
	}
	if n != 1 {
		http.NotFound(w, r)
		return
	}
	web.Redirect(w, r, "/dashboard/projects")
}
func (h Handler) admin(w http.ResponseWriter, r *http.Request) {
	page:=web.Paginate(r,30)
	items, err := h.listPage(r, "",page.Limit+1,page.Offset)
	if err != nil {
		web.Error(w, err)
		return
	}
	adminView.Render(w, r, 200, "مدیریت پروژه‌ها", "admin", web.ListPage(r,page,items), "")
}
func (h Handler) review(w http.ResponseWriter, r *http.Request) {
	status := r.PostForm.Get("status")
	if status != "published" && status != "rejected" && status != "pending" {
		http.Error(w, "وضعیت نامعتبر", 400)
		return
	}
	id := r.PathValue("id")
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer tx.Rollback()
	var uid int64
	var previous, title string
	err = tx.QueryRowContext(r.Context(), "SELECT owner_id,status,title FROM projects WHERE id=?", id).Scan(&uid, &previous, &title)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	if previous == status {
		web.Redirect(w, r, "/admin/projects")
		return
	}
	if _, err = tx.ExecContext(r.Context(), "UPDATE projects SET status=?,updated_at=unixepoch() WHERE id=?", status, id); err != nil {
		web.Error(w, err)
		return
	}
	if err = notifications.Add(r.Context(), tx, uid, "وضعیت پروژه تغییر کرد", title+" — "+status, "/dashboard/projects"); err != nil {
		web.Error(w, err)
		return
	}
	_, err = tx.ExecContext(r.Context(), "INSERT INTO audit_logs(actor_id,action,target) VALUES(?,?,?)", web.User(r).ID, "projects."+status, id)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/admin/projects")
}
