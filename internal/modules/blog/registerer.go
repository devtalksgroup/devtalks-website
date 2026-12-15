package blog

import (
	"database/sql"
	"embed"
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	gen "github.com/smae1993/kerman_dev_community/internal/modules/blog/db"
	"github.com/smae1993/kerman_dev_community/internal/modules/notifications"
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

type Handler struct {
	DB        *sql.DB
	PublicURL string
}
type Item struct {
	CategoryID, ScheduledAt int64
	Draft int
	CategoryName string
	Categories []Category
	ID, OwnerID                                                  int64
	Title, Summary, Body, ExternalURL, Status, Username, TagText string
	HTML                                                         template.HTML
}

const columns = "p.id,p.owner_id,p.title,p.summary,p.body,p.external_url,p.status,u.username,COALESCE(p.category_id,0),p.is_draft,COALESCE((SELECT publish_at FROM post_schedules WHERE post_id=p.id),0),COALESCE((SELECT name FROM post_categories WHERE id=p.category_id),'')"
const joined = " FROM posts p JOIN users u ON u.id=p.owner_id "

func scan(row interface{ Scan(...any) error }) (Item, error) {
	var i Item
	err := row.Scan(&i.ID, &i.OwnerID, &i.Title, &i.Summary, &i.Body, &i.ExternalURL, &i.Status, &i.Username, &i.CategoryID, &i.Draft, &i.ScheduledAt, &i.CategoryName)
	return i, err
}
func (h Handler) Register(m *http.ServeMux) {
	m.HandleFunc("GET /blog", h.index)
	h.registerCommunity(m)
	h.registerEditorial(m)
	m.HandleFunc("GET /blog/{id}", h.show)
	m.HandleFunc("GET /dashboard/blog", web.Require(h.own))
	m.HandleFunc("GET /dashboard/blog/new", web.Require(h.edit))
	m.HandleFunc("POST /dashboard/blog/new", web.Require(h.save))
	m.HandleFunc("GET /dashboard/blog/{id}/edit", web.Require(h.edit))
	m.HandleFunc("POST /dashboard/blog/{id}/edit", web.Require(h.save))
	m.HandleFunc("GET /admin/blog", web.Permit("posts.manage", h.admin))
	m.HandleFunc("POST /admin/blog/{id}/review", web.Permit("posts.manage", h.review))
}
func (h Handler) index(w http.ResponseWriter, r *http.Request) {
	tag := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("tag")))
	if len(tag) > 160 {
		http.Error(w, "برچسب نامعتبر", 400)
		return
	}
	d := BlogIndex{Tag: tag, Category: r.URL.Query().Get("category")}
	if len(d.Category)>80{http.Error(w,"دسته نامعتبر",400);return}
	var err error
	d.Tags, err = h.publicTags(r)
	if err != nil {
		web.Error(w, err)
		return
	}
	d.Categories,err=h.categoryList(r);if err!=nil{web.Error(w,err);return}
	if d.Category!=""{d.Items,err=h.list(r," WHERE p.status='published' AND p.category_id=(SELECT id FROM post_categories WHERE slug=?) AND (?='' OR EXISTS(SELECT 1 FROM post_tags WHERE post_id=p.id AND tag=?))",d.Category,tag,tag)} else if tag == "" {
		d.Items, err = gen.New(h.DB).ListPublished(r.Context())
	} else {
		d.Items, err = gen.New(h.DB).ListPublishedByTag(r.Context(), tag)
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	indexView.Render(w, r, 200, "مقالات", "", d, "")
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
	i.HTML, err = markdown.Render(i.Body)
	if err != nil {
		web.Error(w, err)
		return
	}
	d, err := h.articleData(r, i)
	if err != nil {
		web.Error(w, err)
		return
	}
	message := ""
	if r.URL.Query().Get("comment") == "pending" {
		message = "نظر شما برای بررسی ثبت شد."
	}
	detailView.Render(w,web.WithSEO(r,web.SEO{Title:i.Title,Description:i.Summary}),200,i.Title,"",d,message)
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
	ownView.Render(w, r, 200, "مقالات من", "member", items, "")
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
	if i.ID != 0 {
		tags, e := h.tags(r, i.ID)
		if e != nil {
			web.Error(w, e)
			return
		}
		i.TagText = strings.Join(tags, ", ")
	}
	if err=h.editorialFields(r,&i);err!=nil{web.Error(w,err);return}
	editView.Render(w, r, 200, "ویرایش مقاله", "member", i, "")
}
func (h Handler) save(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	i := Item{Title: strings.TrimSpace(r.PostForm.Get("title")), Summary: strings.TrimSpace(r.PostForm.Get("summary")), Body: strings.TrimSpace(r.PostForm.Get("body")), ExternalURL: strings.TrimSpace(r.PostForm.Get("external_url")), TagText: strings.TrimSpace(r.PostForm.Get("tags"))}
	if id != "" {
		var err error
		i.ID, err = strconv.ParseInt(id, 10, 64)
		if err != nil || i.ID <= 0 {
			http.NotFound(w, r)
			return
		}
	}
	i.CategoryID,_=strconv.ParseInt(r.PostForm.Get("category"),10,64)
	if r.PostForm.Get("action")=="draft"{i.Draft=1}
	var category any
	if i.CategoryID>0{category=i.CategoryID;var count int;if err:=h.DB.QueryRowContext(r.Context(),"SELECT count(*) FROM post_categories WHERE id=?",category).Scan(&count);err!=nil{web.Error(w,err);return};if count!=1{http.Error(w,"دسته نامعتبر",400);return}}
	if categories,err:=h.categoryList(r);err==nil{i.Categories=categories}else{web.Error(w,err);return}
	tags, tagErr := parseTags(i.TagText)
	if tagErr != nil || !web.Text(i.Title, 250, true) || !web.Text(i.Summary, 1500, true) || !web.Text(i.Body, 60000, true) || !web.ValidURL(i.ExternalURL) {
		editView.Render(w, r, 422, "ویرایش مقاله", "member", i, "اطلاعات واردشده معتبر نیست.")
		return
	}
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer tx.Rollback()
	var result sql.Result
	if i.ID == 0 {
		result, err = tx.ExecContext(r.Context(), "INSERT INTO posts(owner_id,title,summary,body,external_url,category_id,is_draft) VALUES(?,?,?,?,?,?,?)", web.User(r).ID, i.Title, i.Summary, i.Body, i.ExternalURL,category,i.Draft)
	} else {
		result, err = tx.ExecContext(r.Context(), "UPDATE posts SET title=?,summary=?,body=?,external_url=?,category_id=?,is_draft=?,status='pending',updated_at=unixepoch() WHERE id=? AND owner_id=?", i.Title, i.Summary, i.Body, i.ExternalURL,category,i.Draft, i.ID, web.User(r).ID)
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
	if i.ID == 0 {
		i.ID, err = result.LastInsertId()
		if err != nil {
			web.Error(w, err)
			return
		}
	}
	if _,err=tx.ExecContext(r.Context(),"DELETE FROM post_schedules WHERE post_id=?",i.ID);err!=nil{web.Error(w,err);return}
	if _, err = tx.ExecContext(r.Context(), "DELETE FROM post_tags WHERE post_id=?", i.ID); err != nil {
		web.Error(w, err)
		return
	}
	for _, tag := range tags {
		if _, err = tx.ExecContext(r.Context(), "INSERT INTO post_tags(post_id,tag) VALUES(?,?)", i.ID, tag); err != nil {
			web.Error(w, err)
			return
		}
	}
	if err = tx.Commit(); err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/dashboard/blog")
}
func (h Handler) admin(w http.ResponseWriter, r *http.Request) {
	page:=web.Paginate(r,30)
	items, err := h.listPage(r, " WHERE p.is_draft=0",page.Limit+1,page.Offset)
	if err != nil {
		web.Error(w, err)
		return
	}
	adminView.Render(w, r, 200, "مدیریت مقالات", "admin", web.ListPage(r,page,items), "")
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
	var draft int
	err = tx.QueryRowContext(r.Context(), "SELECT owner_id,status,title,is_draft FROM posts WHERE id=?", id).Scan(&uid, &previous, &title,&draft)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	if draft!=0{http.Error(w,"پیش‌نویس باید ابتدا توسط نویسنده ارسال شود",409);return}
	if _,err=tx.ExecContext(r.Context(),"DELETE FROM post_schedules WHERE post_id=?",id);err!=nil{web.Error(w,err);return}
	if previous == status {
		if err=tx.Commit();err!=nil{web.Error(w,err);return}
		web.Redirect(w, r, "/admin/blog")
		return
	}
	if _, err = tx.ExecContext(r.Context(), "UPDATE posts SET status=?,updated_at=unixepoch() WHERE id=?", status, id); err != nil {
		web.Error(w, err)
		return
	}
	if err = notifications.Add(r.Context(), tx, uid, "وضعیت مقاله تغییر کرد", title+" — "+status, "/dashboard/blog"); err != nil {
		web.Error(w, err)
		return
	}
	_, err = tx.ExecContext(r.Context(), "INSERT INTO audit_logs(actor_id,action,target) VALUES(?,?,?)", web.User(r).ID, "blog."+status, id)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/admin/blog")
}
