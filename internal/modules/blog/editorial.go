package blog

import (
 "context"
 "database/sql"
 "errors"
 "log/slog"
 "net/http"
 "regexp"
 "strconv"
 "strings"
 "time"
 _ "time/tzdata"

 "github.com/smae1993/kerman_dev_community/internal/modules/notifications"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
type Category struct{ID int64;Slug,Name string}
var categoriesView=web.NewView(views,"views/categories.html")
var categorySlug=regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,79}$")
func(h Handler)registerEditorial(m *http.ServeMux){
 m.HandleFunc("GET /admin/blog/categories",web.Permit("posts.manage",h.categories))
 m.HandleFunc("POST /admin/blog/categories",web.Permit("posts.manage",h.saveCategory))
 m.HandleFunc("POST /admin/blog/{id}/schedule",web.Permit("posts.manage",h.schedule))
}
func(h Handler)categoryList(r *http.Request)([]Category,error){
 rows,err:=h.DB.QueryContext(r.Context(),"SELECT id,slug,name FROM post_categories ORDER BY name");if err!=nil{return nil,err};defer rows.Close()
 var list []Category;for rows.Next(){var c Category;if err=rows.Scan(&c.ID,&c.Slug,&c.Name);err!=nil{return nil,err};list=append(list,c)};return list,rows.Err()
}
func(h Handler)categories(w http.ResponseWriter,r *http.Request){
 list,err:=h.categoryList(r);if err!=nil{web.Error(w,err);return};categoriesView.Render(w,r,200,"دسته‌بندی مقالات","admin",list,"")
}
func(h Handler)saveCategory(w http.ResponseWriter,r *http.Request){
 form:=r.PostForm;slug:=strings.TrimSpace(form.Get("slug"));name:=strings.TrimSpace(form.Get("name"));id,_:=strconv.ParseInt(form.Get("id"),10,64);var err error
 if form.Get("action")=="delete"{_,err=h.DB.ExecContext(r.Context(),"DELETE FROM post_categories WHERE id=?",id)}else{
  if !categorySlug.MatchString(slug)||!web.Text(name,160,true){http.Error(w,"عنوان یا نامک معتبر نیست",400);return}
  if id>0{_,err=h.DB.ExecContext(r.Context(),"UPDATE post_categories SET slug=?,name=? WHERE id=?",slug,name,id)}else{_,err=h.DB.ExecContext(r.Context(),"INSERT INTO post_categories(slug,name) VALUES(?,?) ON CONFLICT(slug) DO NOTHING",slug,name)}
 }
 if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/blog/categories")
}
func(h Handler)editorialFields(r *http.Request,i *Item)error{
 if i.ID>0 {
  if err:=h.DB.QueryRowContext(r.Context(),"SELECT COALESCE(category_id,0),is_draft,COALESCE((SELECT publish_at FROM post_schedules WHERE post_id=posts.id),0) FROM posts WHERE id=?",i.ID).Scan(&i.CategoryID,&i.Draft,&i.ScheduledAt);err!=nil{return err}
 }
 categories,err:=h.categoryList(r);i.Categories=categories;return err
}
func(h Handler)schedule(w http.ResponseWriter,r *http.Request){
 id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil||id<1{http.NotFound(w,r);return}
 ctx:=r.Context()
 if r.PostForm.Get("action")=="cancel"{_,err=h.DB.ExecContext(ctx,"DELETE FROM post_schedules WHERE post_id=?",id);if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/blog");return}
 zone,err:=time.LoadLocation("Asia/Tehran");if err!=nil{web.Error(w,err);return}
 date,err:=time.ParseInLocation("2006-01-02T15:04",r.PostForm.Get("publish_at"),zone);if err!=nil||!date.After(time.Now())||date.After(time.Now().AddDate(2,0,0)){http.Error(w,"زمان انتشار نامعتبر است",400);return}
 res,err:=h.DB.ExecContext(ctx,"INSERT INTO post_schedules(post_id,publish_at,actor_id) SELECT id,?,? FROM posts WHERE id=? AND status='pending' AND is_draft=0 ON CONFLICT(post_id) DO UPDATE SET publish_at=excluded.publish_at,actor_id=excluded.actor_id",date.Unix(),web.User(r).ID,id)
 if err!=nil{web.Error(w,err);return};n,_:=res.RowsAffected();if n!=1{http.Error(w,"فقط مقاله آماده بررسی قابل زمان‌بندی است",409);return};web.Redirect(w,r,"/admin/blog")
}
func PublishDue(ctx context.Context,db *sql.DB)error{
 tx,err:=db.BeginTx(ctx,nil);if err!=nil{return err};defer tx.Rollback()
 rows,err:=tx.QueryContext(ctx,"SELECT p.id,p.owner_id,p.title FROM posts p JOIN post_schedules s ON s.post_id=p.id WHERE p.status='pending' AND p.is_draft=0 AND s.publish_at<=unixepoch() LIMIT 50");if err!=nil{return err}
 type item struct{id,uid int64;title string};var list []item
 for rows.Next(){var i item;if err=rows.Scan(&i.id,&i.uid,&i.title);err!=nil{rows.Close();return err};list=append(list,i)};err=rows.Err();rows.Close();if err!=nil{return err}
 for _,i:=range list{
  if _,err=tx.ExecContext(ctx,"UPDATE posts SET status='published',updated_at=unixepoch() WHERE id=?",i.id);err!=nil{return err}
  if _,err=tx.ExecContext(ctx,"DELETE FROM post_schedules WHERE post_id=?",i.id);err!=nil{return err}
  if err=notifications.Add(ctx,tx,i.uid,"مقاله زمان‌بندی‌شده منتشر شد",i.title,"/blog/"+strconv.FormatInt(i.id,10));err!=nil{return err}
  if _,err=tx.ExecContext(ctx,"INSERT INTO audit_logs(actor_id,action,target) VALUES(NULL,'blog.scheduled.publish',?)",i.id);err!=nil{return err}
 }
 return tx.Commit()
}
func RunPublisher(ctx context.Context,db *sql.DB){
 t:=time.NewTicker(30*time.Second);defer t.Stop()
 for{if err:=PublishDue(ctx,db);err!=nil&&!errors.Is(err,context.Canceled){slog.Error("scheduled publication","error",err)};select{case <-ctx.Done():return;case <-t.C:}}
}
