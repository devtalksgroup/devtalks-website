package projects

import (
 "database/sql"
 "errors"
 "net/http"
 "strconv"
 "strings"

 "github.com/smae1993/kerman_dev_community/internal/modules/notifications"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
type Collaborator struct{ID int64;Username,Role string}
type Application struct{ID int64;Username,Message,Status string}
type Team struct{Lifecycle,License,DemoURL,TechStack,MyStatus,Category string;CoverID int64;Featured bool;Categories []Category;Images []CoverChoice;Recruiting bool;Members []Collaborator;Applications []Application}
type TeamData struct{Item;Team}
var teamView=web.NewView(views,"views/team.html")
var collaborationsView=web.NewView(views,"views/collaborations.html")
func(h Handler)registerTeam(m *http.ServeMux){
 m.HandleFunc("GET /dashboard/projects/{id}/team",web.Require(h.team))
 m.HandleFunc("POST /dashboard/projects/{id}/team",web.Require(h.manageTeam))
 m.HandleFunc("POST /projects/{id}/apply",web.Require(h.apply))
 m.HandleFunc("GET /dashboard/project-collaborations",web.Require(h.collaborations))
}
func(h Handler)teamData(r *http.Request,i Item,owner bool)(Team,error){
 var d Team;var open int;db:=h.DB;ctx:=r.Context()
 err:=db.QueryRowContext(ctx,"SELECT lifecycle,license,demo_url,tech_stack,recruiting,category,featured,COALESCE((SELECT id FROM media_assets WHERE id=p.cover_id AND visibility='public' AND mime='image/jpeg'),0) FROM projects p WHERE id=?",i.ID).Scan(&d.Lifecycle,&d.License,&d.DemoURL,&d.TechStack,&open,&d.Category,&d.Featured,&d.CoverID);if err!=nil{return d,err};d.Recruiting=open==1
 rows,err:=db.QueryContext(ctx,"SELECT u.id,u.username,m.role FROM project_members m JOIN users u ON u.id=m.user_id WHERE m.project_id=? AND u.active=1 ORDER BY m.joined_at,m.user_id",i.ID);if err!=nil{return d,err}
 for rows.Next(){var c Collaborator;if err=rows.Scan(&c.ID,&c.Username,&c.Role);err!=nil{rows.Close();return d,err};d.Members=append(d.Members,c)};err=rows.Err();rows.Close();if err!=nil{return d,err}
 if owner{
  d.Categories=categories
  rows,err=db.QueryContext(ctx,"SELECT id,title FROM media_assets WHERE owner_id=? AND visibility='public' AND mime='image/jpeg' ORDER BY id DESC LIMIT 100",web.User(r).ID);if err!=nil{return d,err};for rows.Next(){var c CoverChoice;if err=rows.Scan(&c.ID,&c.Title);err!=nil{rows.Close();return d,err};d.Images=append(d.Images,c)};err=rows.Err();rows.Close();if err!=nil{return d,err}
  rows,err=db.QueryContext(ctx,"SELECT u.id,u.username,a.message,a.status FROM project_applications a JOIN users u ON u.id=a.user_id WHERE a.project_id=? ORDER BY a.updated_at DESC LIMIT 200",i.ID);if err!=nil{return d,err}
  for rows.Next(){var a Application;if err=rows.Scan(&a.ID,&a.Username,&a.Message,&a.Status);err!=nil{rows.Close();return d,err};d.Applications=append(d.Applications,a)};err=rows.Err();rows.Close();if err!=nil{return d,err}
 }else if uid:=web.User(r).ID;uid!=0{
  err=db.QueryRowContext(ctx,"SELECT status FROM project_applications WHERE project_id=? AND user_id=?",i.ID,uid).Scan(&d.MyStatus);if err!=nil&&!errors.Is(err,sql.ErrNoRows){return d,err}
 }
 return d,nil
}
func(h Handler)team(w http.ResponseWriter,r *http.Request){
 i,err:=scan(h.DB.QueryRowContext(r.Context(),"SELECT "+columns+joined+" WHERE p.id=? AND p.owner_id=?",r.PathValue("id"),web.User(r).ID))
 if errors.Is(err,sql.ErrNoRows){http.NotFound(w,r);return};if err!=nil{web.Error(w,err);return}
 d,err:=h.teamData(r,i,true);if err!=nil{web.Error(w,err);return};teamView.Render(w,r,200,"مدیریت تیم پروژه","member",TeamData{i,d},"")
}
func(h Handler)manageTeam(w http.ResponseWriter,r *http.Request){
 ctx:=r.Context();uid:=web.User(r).ID;id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil||id<1{http.NotFound(w,r);return}
 tx,err:=h.DB.BeginTx(ctx,nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 var title string
 err=tx.QueryRowContext(ctx,"SELECT title FROM projects WHERE id=? AND owner_id=?",id,uid).Scan(&title)
 if errors.Is(err,sql.ErrNoRows){http.NotFound(w,r);return};if err!=nil{web.Error(w,err);return}
 action:=r.PostForm.Get("action")
 switch action{
 case "settings":
  lifecycle:=r.PostForm.Get("lifecycle");license:=strings.TrimSpace(r.PostForm.Get("license"));demo:=strings.TrimSpace(r.PostForm.Get("demo_url"));tech:=strings.TrimSpace(r.PostForm.Get("tech_stack"));open:=0;if r.PostForm.Get("recruiting")=="1"{open=1}
  if (lifecycle!="planning"&&lifecycle!="active"&&lifecycle!="completed"&&lifecycle!="archived")||!web.Text(license,100,false)||!web.ValidURL(demo)||!web.Text(tech,1000,false){http.Error(w,"اطلاعات نامعتبر",400);return}
  category:=r.PostForm.Get("category");if !validCategory(category){http.Error(w,"دسته نامعتبر",400);return};var cover any
  if raw:=r.PostForm.Get("cover");raw!=""&&raw!="0"{var found int64;e:=tx.QueryRowContext(ctx,"SELECT id FROM media_assets WHERE id=? AND owner_id=? AND visibility='public' AND mime='image/jpeg'",raw,uid).Scan(&found);if errors.Is(e,sql.ErrNoRows){http.Error(w,"تصویر نامعتبر",400);return};if e!=nil{web.Error(w,e);return};cover=found}
  if lifecycle=="archived"||lifecycle=="completed"{open=0}
  _,err=tx.ExecContext(ctx,"UPDATE projects SET lifecycle=?,license=?,demo_url=?,tech_stack=?,recruiting=?,category=?,cover_id=?,status='pending',updated_at=unixepoch() WHERE id=?",lifecycle,license,demo,tech,open,category,cover,id)
 case "accept","reject","remove":
  target,e:=strconv.ParseInt(r.PostForm.Get("user"),10,64);if e!=nil||target==uid||target<1{http.Error(w,"کاربر نامعتبر",400);return}
  if action=="remove"{
   _,err=tx.ExecContext(ctx,"DELETE FROM project_members WHERE project_id=? AND user_id=?",id,target)
   if err==nil{_,err=tx.ExecContext(ctx,"UPDATE project_applications SET status='withdrawn',updated_at=unixepoch() WHERE project_id=? AND user_id=?",id,target)}
  }else{
   status:="rejected";if action=="accept"{status="accepted"}
   res,e:=tx.ExecContext(ctx,"UPDATE project_applications SET status=?,updated_at=unixepoch() WHERE project_id=? AND user_id=? AND status='pending' AND EXISTS(SELECT 1 FROM users WHERE id=? AND active=1)",status,id,target,target);if e!=nil{web.Error(w,e);return};n,_:=res.RowsAffected();if n!=1{http.Error(w,"درخواست قابل بررسی نیست",409);return}
   if action=="accept"{_,err=tx.ExecContext(ctx,"INSERT INTO project_members(project_id,user_id,role) VALUES(?,?,'contributor') ON CONFLICT(project_id,user_id) DO NOTHING",id,target)}
  }
  if err==nil{err=notifications.Add(ctx,tx,target,"وضعیت همکاری پروژه تغییر کرد",title,"/dashboard/project-collaborations")}
 default:http.Error(w,"عملیات نامعتبر",400);return
 }
 if err==nil{err=tx.Commit()};if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/dashboard/projects/"+strconv.FormatInt(id,10)+"/team")
}
func(h Handler)apply(w http.ResponseWriter,r *http.Request){
 ctx:=r.Context();uid:=web.User(r).ID;id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil||id<1{http.NotFound(w,r);return}
 tx,err:=h.DB.BeginTx(ctx,nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 var owner int64;var title string;var open int
 err=tx.QueryRowContext(ctx,"SELECT owner_id,title,recruiting FROM projects WHERE id=? AND status='published'",id).Scan(&owner,&title,&open)
 if errors.Is(err,sql.ErrNoRows){http.NotFound(w,r);return};if err!=nil{web.Error(w,err);return};if owner==uid{http.Error(w,"مالک پروژه هستید",400);return}
 switch r.PostForm.Get("action"){
 case "withdraw":
  _,err=tx.ExecContext(ctx,"UPDATE project_applications SET status='withdrawn',updated_at=unixepoch() WHERE project_id=? AND user_id=? AND status='pending'",id,uid)
 case "apply":
  message:=strings.TrimSpace(r.PostForm.Get("message"));if open!=1||!web.Text(message,2000,true){http.Error(w,"پروژه پذیرش ندارد یا پیام معتبر نیست",409);return}
  res,e:=tx.ExecContext(ctx,"INSERT INTO project_applications(project_id,user_id,message,status) VALUES(?,?,?,'pending') ON CONFLICT(project_id,user_id) DO UPDATE SET message=excluded.message,status='pending',updated_at=unixepoch() WHERE project_applications.status IN ('rejected','withdrawn') AND project_applications.updated_at<=unixepoch()-86400",id,uid,message);if e!=nil{web.Error(w,e);return};n,_:=res.RowsAffected();if n==0{http.Error(w,"درخواست قبلی فعال است یا باید یک روز صبر کنید",409);return}
  err=notifications.Add(ctx,tx,owner,"درخواست همکاری جدید",title,"/dashboard/projects/"+strconv.FormatInt(id,10)+"/team")
 default:http.Error(w,"عملیات نامعتبر",400);return
 }
 if err==nil{err=tx.Commit()};if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/projects/"+strconv.FormatInt(id,10))
}
type MyCollaboration struct{ID int64;Title,Status string;Public bool}
func(h Handler)collaborations(w http.ResponseWriter,r *http.Request){
 rows,err:=h.DB.QueryContext(r.Context(),"SELECT p.id,p.title,a.status,p.status='published' FROM project_applications a JOIN projects p ON p.id=a.project_id WHERE a.user_id=? ORDER BY a.updated_at DESC LIMIT 100",web.User(r).ID)
 if err!=nil{web.Error(w,err);return};defer rows.Close();var list []MyCollaboration
 for rows.Next(){var c MyCollaboration;if err=rows.Scan(&c.ID,&c.Title,&c.Status,&c.Public);err!=nil{web.Error(w,err);return};list=append(list,c)};if err=rows.Err();err!=nil{web.Error(w,err);return};collaborationsView.Render(w,r,200,"همکاری‌های من","member",list,"")
}
