package events

import (
 "database/sql"
 "errors"
 "net/http"
 "strconv"
 "strings"
 "time"

 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)

type Speaker struct { ID int64; Username, Name, Headline, Bio string; Position int }
type AgendaItem struct { ID int64; Title, Description, Speaker, Start, End string }
type Resource struct { ID int64; Title, URL string }
type Feedback struct { Username, Body string; Rating int }
type Program struct { Certificates []CertificateRow; Speakers []Speaker; Agenda []AgendaItem; Resources []Resource; Feedback []Feedback; Rating float64; FeedbackCount int; MyRating int; MyFeedback string }
var programView = web.NewView(views,"views/program.html")
func (h Handler) registerProgram(m *http.ServeMux) {
 m.HandleFunc("GET /admin/events/{id}/program",web.Permit("events.manage",h.program))
 m.HandleFunc("POST /admin/events/{id}/program",web.Permit("events.manage",h.saveProgram))
 m.HandleFunc("POST /events/{id}/feedback",web.Require(h.feedback))
 m.HandleFunc("POST /admin/events/{id}/details",web.Permit("events.manage",h.saveDetails))
 m.HandleFunc("POST /admin/events/{id}/certificate-revoke",web.Permit("events.manage",h.revokeCertificate))
}
func (h Handler) loadProgram(r *http.Request,id int64,admin bool)(Program,error) {
 var p Program
 db:=h.Service.DB;ctx:=r.Context()
 rows,err:=db.QueryContext(ctx,"SELECT s.id,COALESCE(u.username,''),s.name,s.headline,s.bio,s.position FROM event_speakers s LEFT JOIN users u ON u.id=s.user_id AND u.active=1 WHERE s.event_id=? ORDER BY s.position,s.id",id)
 if err!=nil{return p,err}
 for rows.Next(){var s Speaker;if err=rows.Scan(&s.ID,&s.Username,&s.Name,&s.Headline,&s.Bio,&s.Position);err!=nil{rows.Close();return p,err};p.Speakers=append(p.Speakers,s)};err=rows.Err();rows.Close();if err!=nil{return p,err}
 rows,err=db.QueryContext(ctx,"SELECT a.id,a.title,a.description,COALESCE(s.name,''),a.starts_at,a.ends_at FROM event_agenda a LEFT JOIN event_speakers s ON a.speaker_id=s.id WHERE a.event_id=? ORDER BY a.starts_at,a.id",id);if err!=nil{return p,err}
 for rows.Next(){var a AgendaItem;var start,end int64;if err=rows.Scan(&a.ID,&a.Title,&a.Description,&a.Speaker,&start,&end);err!=nil{rows.Close();return p,err};a.Start=time.Unix(start,0).In(tehran).Format("2006/01/02 15:04");a.End=time.Unix(end,0).In(tehran).Format("15:04");p.Agenda=append(p.Agenda,a)};err=rows.Err();rows.Close();if err!=nil{return p,err}
 rows,err=db.QueryContext(ctx,"SELECT id,title,url FROM event_resources WHERE event_id=? ORDER BY id",id);if err!=nil{return p,err}
 for rows.Next(){var v Resource;if err=rows.Scan(&v.ID,&v.Title,&v.URL);err!=nil{rows.Close();return p,err};p.Resources=append(p.Resources,v)};err=rows.Err();rows.Close();if err!=nil{return p,err}
 if err=db.QueryRowContext(ctx,"SELECT COALESCE(avg(rating),0),count(*) FROM event_feedback WHERE event_id=?",id).Scan(&p.Rating,&p.FeedbackCount);err!=nil{return p,err}
 if admin {
  rows,err=db.QueryContext(ctx,"SELECT u.username,f.rating,f.body FROM event_feedback f JOIN users u ON u.id=f.user_id WHERE f.event_id=? ORDER BY f.updated_at DESC LIMIT 200",id);if err!=nil{return p,err}
  for rows.Next(){var f Feedback;if err=rows.Scan(&f.Username,&f.Rating,&f.Body);err!=nil{rows.Close();return p,err};p.Feedback=append(p.Feedback,f)};err=rows.Err();rows.Close();if err!=nil{return p,err}
 }else if uid:=web.User(r).ID;uid!=0{
  err=db.QueryRowContext(ctx,"SELECT rating,body FROM event_feedback WHERE event_id=? AND user_id=?",id,uid).Scan(&p.MyRating,&p.MyFeedback);if err!=nil&&!errors.Is(err,sql.ErrNoRows){return p,err}
 }
 return p,nil
}
func (h Handler) program(w http.ResponseWriter,r *http.Request){
 e,err:=h.load(r,false);if errors.Is(err,sql.ErrNoRows){http.NotFound(w,r);return};if err!=nil{web.Error(w,err);return}
 e.Program,err=h.loadProgram(r,e.ID,true);if err!=nil{web.Error(w,err);return};e.Details,err=h.loadDetails(r,e.ID,true,true);if err!=nil{web.Error(w,err);return};e.Program.Certificates,err=h.certificates(r,e.ID);if err!=nil{web.Error(w,err);return};programView.Render(w,r,200,"برنامه و سخنرانان","admin",e,"")
}
func (h Handler) saveProgram(w http.ResponseWriter,r *http.Request){
 e,err:=h.load(r,false);if errors.Is(err,sql.ErrNoRows){http.NotFound(w,r);return};if err!=nil{web.Error(w,err);return}
 form:=r.PostForm;ctx:=r.Context();db:=h.Service.DB
 title:=strings.TrimSpace(form.Get("title"));body:=strings.TrimSpace(form.Get("body"))
 switch form.Get("action"){
 case "speaker":
  headline:=strings.TrimSpace(form.Get("headline"));username:=strings.TrimSpace(form.Get("username"));position,_:=strconv.Atoi(form.Get("position"))
  if !web.Text(title,160,true)||!web.Text(headline,250,false)||!web.Text(body,3000,false)||position<0||position>10000{http.Error(w,"اطلاعات سخنران نامعتبر است",400);return}
  var uid sql.NullInt64
  if username!=""{err=db.QueryRowContext(ctx,"SELECT id FROM users WHERE username=? AND active=1",username).Scan(&uid);if errors.Is(err,sql.ErrNoRows){http.Error(w,"عضو یافت نشد",400);return};if err!=nil{web.Error(w,err);return}}
  _,err=db.ExecContext(ctx,"INSERT INTO event_speakers(event_id,user_id,name,headline,bio,position) VALUES(?,?,?,?,?,?)",e.ID,uid,title,headline,body,position)
 case "agenda":
  start,a:=time.ParseInLocation("2006-01-02T15:04",form.Get("start"),tehran);end,b:=time.ParseInLocation("2006-01-02T15:04",form.Get("end"),tehran)
  if a!=nil||b!=nil||!end.After(start)||start.Unix()<e.StartsAt||end.Unix()>e.EndsAt||!web.Text(title,250,true)||!web.Text(body,3000,false){http.Error(w,"زمان یا عنوان برنامه نامعتبر است",400);return}
  var speaker sql.NullInt64
  if raw:=form.Get("speaker");raw!=""{err=db.QueryRowContext(ctx,"SELECT id FROM event_speakers WHERE id=? AND event_id=?",raw,e.ID).Scan(&speaker);if errors.Is(err,sql.ErrNoRows){http.Error(w,"سخنران نامعتبر است",400);return};if err!=nil{web.Error(w,err);return}}
  _,err=db.ExecContext(ctx,"INSERT INTO event_agenda(event_id,title,description,speaker_id,starts_at,ends_at) VALUES(?,?,?,?,?,?)",e.ID,title,body,speaker,start.Unix(),end.Unix())
 case "resource":
  link:=strings.TrimSpace(form.Get("url"));if !web.Text(title,250,true)||link==""||!web.ValidURL(link){http.Error(w,"منبع نامعتبر است",400);return}
  _,err=db.ExecContext(ctx,"INSERT INTO event_resources(event_id,title,url) VALUES(?,?,?)",e.ID,title,link)
 case "delete-speaker","delete-agenda","delete-resource":
  table:=map[string]string{"delete-speaker":"event_speakers","delete-agenda":"event_agenda","delete-resource":"event_resources"}[form.Get("action")]
  _,err=db.ExecContext(ctx,"DELETE FROM "+table+" WHERE id=? AND event_id=?",form.Get("item"),e.ID)
 default:http.Error(w,"عملیات نامعتبر",400);return
 }
 if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/events/"+strconv.FormatInt(e.ID,10)+"/program")
}
func (h Handler) feedback(w http.ResponseWriter,r *http.Request){
 rating,err:=strconv.Atoi(r.PostForm.Get("rating"));body:=strings.TrimSpace(r.PostForm.Get("body"))
 if err!=nil||rating<1||rating>5||!web.Text(body,3000,false){http.Error(w,"امتیاز یا نظر نامعتبر",400);return}
 id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil||id<1{http.NotFound(w,r);return}
 uid:=web.User(r).ID
 res,err:=h.Service.DB.ExecContext(r.Context(),"INSERT INTO event_feedback(event_id,user_id,rating,body) SELECT e.id,?,?,? FROM events e JOIN event_registrations r ON r.event_id=e.id WHERE e.id=? AND e.status='completed' AND r.user_id=? AND r.status='attended' ON CONFLICT(event_id,user_id) DO UPDATE SET rating=excluded.rating,body=excluded.body,updated_at=unixepoch()",uid,rating,body,id,uid)
 if err!=nil{web.Error(w,err);return};n,_:=res.RowsAffected();if n!=1{http.Error(w,"فقط شرکت‌کنندگان رویداد پایان‌یافته می‌توانند نظر بدهند",403);return};web.Redirect(w,r,eventLink(id))
}
