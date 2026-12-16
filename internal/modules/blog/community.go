package blog

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/smae1993/kerman_dev_community/internal/modules/notifications"
	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

type Comment struct {
	ID, PostID, UserID                int64
	Username, Body, Status, PostTitle string
}
type ArticleData struct {
	Item
	Tags                []string
	Comments            []Comment
	ReactionCount       int
	Reacted, Bookmarked bool
}
type BlogIndex struct {
	Category string
	Categories []Category
	Items any
	Tag   string
	Tags  []string
}

var commentsView = web.NewView(views, "views/comments.html")
var bookmarksView = web.NewView(views, "views/bookmarks.html")

func (h Handler) registerCommunity(m *http.ServeMux) {
	m.HandleFunc("POST /blog/{id}/comment", web.Require(h.comment))
	m.HandleFunc("POST /blog/{id}/react", web.Require(h.react))
	m.HandleFunc("POST /blog/{id}/bookmark", web.Require(h.bookmark))
	m.HandleFunc("GET /dashboard/blog/bookmarks", web.Require(h.bookmarks))
	m.HandleFunc("GET /admin/blog/comments", web.Permit("posts.manage", h.comments))
	m.HandleFunc("POST /admin/blog/comments/{id}/review", web.Permit("posts.manage", h.reviewComment))
	m.HandleFunc("GET /blog/rss.xml", h.rss)
}
func parseTags(raw string) ([]string, error) {
	if len(raw) > 600 {
		return nil, errors.New("too many tags")
	}
	seen := map[string]bool{}
	var tags []string
	for _, tag := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '،' }) {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" || seen[tag] {
			continue
		}
		if len([]rune(tag)) > 40 || len(tags) >= 8 || strings.IndexFunc(tag, func(r rune) bool {
			return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '_' || r == '+' || r == '#' || r == '.')
		}) >= 0 {
			return nil, errors.New("invalid tag")
		}
		seen[tag] = true
		tags = append(tags, tag)
	}
	return tags, nil
}
func (h Handler) tags(r *http.Request, id int64) ([]string, error) {
	rows, err := h.DB.QueryContext(r.Context(), "SELECT tag FROM post_tags WHERE post_id=? ORDER BY tag", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []string
	for rows.Next() {
		var s string
		if err = rows.Scan(&s); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}
func (h Handler) publicTags(r *http.Request) ([]string, error) {
	rows, err := h.DB.QueryContext(r.Context(), "SELECT DISTINCT t.tag FROM post_tags t JOIN posts p ON p.id=t.post_id WHERE p.status='published' ORDER BY t.tag LIMIT 50")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []string
	for rows.Next() {
		var s string
		if err = rows.Scan(&s); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}
func (h Handler) articleData(r *http.Request, i Item) (ArticleData, error) {
	d := ArticleData{Item: i}
	var err error
	d.Tags, err = h.tags(r, i.ID)
	if err != nil {
		return d, err
	}
	u := web.User(r)
	var reacted, bookmarked int
	err = h.DB.QueryRowContext(r.Context(), "SELECT (SELECT count(*) FROM post_reactions WHERE post_id=?),(SELECT count(*) FROM post_reactions WHERE post_id=? AND user_id=?),(SELECT count(*) FROM post_bookmarks WHERE post_id=? AND user_id=?)", i.ID, i.ID, u.ID, i.ID, u.ID).Scan(&d.ReactionCount, &reacted, &bookmarked)
	if err != nil {
		return d, err
	}
	d.Reacted = reacted != 0
	d.Bookmarked = bookmarked != 0
	rows, err := h.DB.QueryContext(r.Context(), "SELECT c.id,c.user_id,u.username,c.body,c.status FROM post_comments c JOIN users u ON u.id=c.user_id WHERE c.post_id=? AND c.status='published' AND u.active=1 ORDER BY c.id LIMIT 100", i.ID)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	for rows.Next() {
		var c Comment
		if err = rows.Scan(&c.ID, &c.UserID, &c.Username, &c.Body, &c.Status); err != nil {
			return d, err
		}
		d.Comments = append(d.Comments, c)
	}
	return d, rows.Err()
}
func (h Handler) comment(w http.ResponseWriter, r *http.Request) {
	body := strings.TrimSpace(r.PostForm.Get("body"))
	if !web.Text(body, 3000, true) {
		http.Error(w, "نظر معتبر نیست", 400)
		return
	}
	id := r.PathValue("id")
	u := web.User(r)
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRowContext(r.Context(), "SELECT count(*) FROM post_comments WHERE user_id=? AND created_at>unixepoch()-60", u.ID).Scan(&count); err != nil {
		web.Error(w, err)
		return
	}
	if count >= 3 {
		http.Error(w, "تعداد نظرات بیش از حد است", 429)
		return
	}
	res, err := tx.ExecContext(r.Context(), "INSERT INTO post_comments(post_id,user_id,body) SELECT id,?,? FROM posts WHERE id=? AND status='published'", u.ID, body, id)
	if err != nil {
		web.Error(w, err)
		return
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		http.NotFound(w, r)
		return
	}
	if err = tx.Commit(); err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/blog/"+id+"?comment=pending")
}
func (h Handler) react(w http.ResponseWriter, r *http.Request)    { h.toggle(w, r, true) }
func (h Handler) bookmark(w http.ResponseWriter, r *http.Request) { h.toggle(w, r, false) }
func (h Handler) toggle(w http.ResponseWriter, r *http.Request, reaction bool) {
	table := "post_bookmarks"
	if reaction {
		table = "post_reactions"
	}
	id := r.PathValue("id")
	uid := web.User(r).ID
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer tx.Rollback()
	var exists int
	if err = tx.QueryRowContext(r.Context(), "SELECT count(*) FROM posts WHERE id=? AND status='published'", id).Scan(&exists); err != nil {
		web.Error(w, err)
		return
	}
	if exists != 1 {
		http.NotFound(w, r)
		return
	}
	res, err := tx.ExecContext(r.Context(), "DELETE FROM "+table+" WHERE post_id=? AND user_id=?", id, uid)
	if err != nil {
		web.Error(w, err)
		return
	}
	n, e := res.RowsAffected()
	if e != nil {
		web.Error(w, e)
		return
	}
	if n == 0 {
		if _, err = tx.ExecContext(r.Context(), "INSERT INTO "+table+"(post_id,user_id) VALUES(?,?)", id, uid); err != nil {
			web.Error(w, err)
			return
		}
	}
	if err = tx.Commit(); err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/blog/"+id)
}
func (h Handler) bookmarks(w http.ResponseWriter, r *http.Request) {
	list, err := h.list(r, " WHERE p.status='published' AND p.id IN (SELECT post_id FROM post_bookmarks WHERE user_id=?)", web.User(r).ID)
	if err != nil {
		web.Error(w, err)
		return
	}
	bookmarksView.Render(w, r, 200, "مقالات ذخیره‌شده", "member", list, "")
}
func (h Handler) comments(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), "SELECT c.id,c.post_id,c.user_id,u.username,c.body,c.status,p.title FROM post_comments c JOIN users u ON u.id=c.user_id JOIN posts p ON p.id=c.post_id ORDER BY CASE c.status WHEN 'pending' THEN 0 ELSE 1 END,c.id DESC LIMIT 150")
	if err != nil {
		web.Error(w, err)
		return
	}
	defer rows.Close()
	var list []Comment
	for rows.Next() {
		var c Comment
		if err = rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Username, &c.Body, &c.Status, &c.PostTitle); err != nil {
			web.Error(w, err)
			return
		}
		list = append(list, c)
	}
	if err = rows.Err(); err != nil {
		web.Error(w, err)
		return
	}
	commentsView.Render(w, r, 200, "مدیریت نظرات", "admin", list, "")
}
func (h Handler) reviewComment(w http.ResponseWriter, r *http.Request) {
	status := r.PostForm.Get("status")
	if status != "published" && status != "rejected" {
		http.Error(w, "وضعیت نامعتبر", 400)
		return
	}
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer tx.Rollback()
	var uid, postID int64
	err = tx.QueryRowContext(r.Context(), "UPDATE post_comments SET status=? WHERE id=? RETURNING user_id,post_id", status, r.PathValue("id")).Scan(&uid, &postID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	title := "نظر شما منتشر شد"
	if status == "rejected" {
		title = "نظر شما تأیید نشد"
	}
	if err = notifications.Add(r.Context(), tx, uid, title, "", "/blog/"+strconv.FormatInt(postID, 10)); err != nil {
		web.Error(w, err)
		return
	}
	_, err = tx.ExecContext(r.Context(), "INSERT INTO audit_logs(actor_id,action,target) VALUES(?,?,?)", web.User(r).ID, "comment."+status, r.PathValue("id"))
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/admin/blog/comments")
}
