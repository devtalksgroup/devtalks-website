package projects

import (
 "net/http"
 "net/url"
 "strconv"
 "strings"

 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
type Category struct{Key,Name string}
var categories=[]Category{{"open-source","متن‌باز"},{"product","محصول نرم‌افزاری"},{"research","پژوهشی"},{"community","پروژه انجمن"},{"learning","آموزشی"},{"other","سایر"}}
func validCategory(value string)bool{for _,c:=range categories{if value==c.Key{return true}};return false}
type ProjectCard struct{ID,CoverID int64;Title,Summary,Category,Lifecycle,TechStack string;Featured,Recruiting bool}
type Catalog struct{Items []ProjectCard;Query,Category,Lifecycle string;OnlyRecruiting bool;Categories []Category;Page int;Prev,Next string}
func(h Handler)catalog(w http.ResponseWriter,r *http.Request){
 q:=r.URL.Query();d:=Catalog{Query:strings.TrimSpace(q.Get("q")),Category:q.Get("category"),Lifecycle:q.Get("lifecycle"),OnlyRecruiting:q.Get("recruiting")=="1",Categories:categories,Page:1}
 if v:=q.Get("page");v!=""{p,err:=strconv.Atoi(v);if err!=nil||p<1||p>10000{http.Error(w,"صفحه نامعتبر",400);return};d.Page=p}
 if len(d.Query)>160||(d.Category!=""&&!validCategory(d.Category))||(d.Lifecycle!=""&&d.Lifecycle!="planning"&&d.Lifecycle!="active"&&d.Lifecycle!="completed"&&d.Lifecycle!="archived"){http.Error(w,"فیلتر نامعتبر",400);return}
 only:=0;if d.OnlyRecruiting{only=1};pattern:="%"+d.Query+"%";const size=24
 rows,err:=h.DB.QueryContext(r.Context(),"SELECT p.id,p.title,p.summary,p.category,p.lifecycle,p.tech_stack,p.featured,p.recruiting,COALESCE((SELECT id FROM media_assets WHERE id=p.cover_id AND visibility='public' AND mime='image/jpeg'),0) FROM projects p WHERE p.status='published' AND (p.title LIKE ? OR p.summary LIKE ? OR p.tech_stack LIKE ?) AND (?='' OR p.category=?) AND (?='' OR p.lifecycle=?) AND (?=0 OR p.recruiting=1) ORDER BY p.featured DESC,p.id DESC LIMIT ? OFFSET ?",pattern,pattern,pattern,d.Category,d.Category,d.Lifecycle,d.Lifecycle,only,size+1,(d.Page-1)*size)
 if err!=nil{web.Error(w,err);return};defer rows.Close()
 for rows.Next(){var v ProjectCard;if err=rows.Scan(&v.ID,&v.Title,&v.Summary,&v.Category,&v.Lifecycle,&v.TechStack,&v.Featured,&v.Recruiting,&v.CoverID);err!=nil{web.Error(w,err);return};d.Items=append(d.Items,v)}
 if err=rows.Err();err!=nil{web.Error(w,err);return}
 pageURL:=func(page int)string{params:=url.Values{};if d.Query!=""{params.Set("q",d.Query)};if d.Category!=""{params.Set("category",d.Category)};if d.Lifecycle!=""{params.Set("lifecycle",d.Lifecycle)};if d.OnlyRecruiting{params.Set("recruiting","1")};params.Set("page",strconv.Itoa(page));return "/projects?"+params.Encode()}
 if d.Page>1{d.Prev=pageURL(d.Page-1)};if len(d.Items)>size{d.Items=d.Items[:size];d.Next=pageURL(d.Page+1)}
 indexView.Render(w,r,200,"پروژه‌ها","",d,"")
}
type CoverChoice struct{ID int64;Title string}
func(h Handler)feature(w http.ResponseWriter,r *http.Request){
 id,err:=strconv.ParseInt(r.PathValue("id"),10,64);value:=r.PostForm.Get("featured")
 if err!=nil||id<1||(value!="0"&&value!="1"){http.Error(w,"درخواست نامعتبر",400);return}
 tx,err:=h.DB.BeginTx(r.Context(),nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 res,err:=tx.ExecContext(r.Context(),"UPDATE projects SET featured=? WHERE id=? AND (?='0' OR status='published')",value,id,value)
 if err!=nil{web.Error(w,err);return};n,_:=res.RowsAffected();if n!=1{http.Error(w,"فقط پروژه منتشرشده قابل انتخاب است",409);return}
 if _,err=tx.ExecContext(r.Context(),"INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'project.feature',?)",web.User(r).ID,id);err==nil{err=tx.Commit()};if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/projects")
}
