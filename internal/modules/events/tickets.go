package events

import (
 "database/sql"
 "errors"
 "net/http"
 "strconv"
 "strings"
 "html/template"
 "time"

 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
var ticketView=web.NewView(views,"views/ticket.html")
var certificateView=web.NewView(views,"views/certificate.html")
type Ticket struct{Event ViewEvent;Token string;QR template.URL}
type Certificate struct{ID,Recipient,Title,Issued string;Revoked bool}
func(h Handler)registerTickets(m *http.ServeMux){
 m.HandleFunc("GET /events/{id}/ticket",web.Require(h.ticket))
 m.HandleFunc("POST /admin/events/{id}/ticket-check",web.Permit("events.manage",h.ticketCheck))
 m.HandleFunc("POST /admin/events/{id}/certificates",web.Permit("events.manage",h.issueCertificates))
 m.HandleFunc("GET /events/{id}/certificate",web.Require(h.myCertificate))
 m.HandleFunc("GET /certificates/{code}",h.certificate)
}
func(h Handler)ticket(w http.ResponseWriter,r *http.Request){
 e,err:=h.load(r,true);if errors.Is(err,sql.ErrNoRows){http.NotFound(w,r);return};if err!=nil{web.Error(w,err);return}
 if e.Status!="published"{http.Error(w,"بلیت این رویداد فعال نیست",409);return}
 uid:=web.User(r).ID;token,err:=web.Token();if err!=nil{web.Error(w,err);return}
 tx,err:=h.Service.DB.BeginTx(r.Context(),nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 _,err=tx.ExecContext(r.Context(),"INSERT INTO event_tickets(event_id,user_id,token) SELECT event_id,user_id,? FROM event_registrations WHERE event_id=? AND user_id=? AND status='registered' ON CONFLICT(event_id,user_id) DO NOTHING",token,e.ID,uid)
 if err!=nil{web.Error(w,err);return}
 err=tx.QueryRowContext(r.Context(),"SELECT t.token FROM event_tickets t JOIN event_registrations r ON r.event_id=t.event_id AND r.user_id=t.user_id WHERE t.event_id=? AND t.user_id=? AND r.status='registered'",e.ID,uid).Scan(&token)
 if errors.Is(err,sql.ErrNoRows){http.NotFound(w,r);return};if err!=nil{web.Error(w,err);return};if err=tx.Commit();err!=nil{web.Error(w,err);return}
 qr,err:=web.QRImage(token);if err!=nil{web.Error(w,err);return};ticketView.Render(w,r,200,"بلیت رویداد","member",Ticket{e,token,qr},"")
}
func(h Handler)ticketCheck(w http.ResponseWriter,r *http.Request){
 id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil{http.NotFound(w,r);return}
 token:=strings.TrimSpace(r.PostForm.Get("token"));if len(token)!=64{http.Error(w,"کد بلیت معتبر نیست",400);return}
 tx,err:=h.Service.DB.BeginTx(r.Context(),nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 var uid int64
 err=tx.QueryRowContext(r.Context(),"UPDATE event_registrations SET status='attended',updated_at=unixepoch() WHERE event_id=? AND status='registered' AND user_id=(SELECT user_id FROM event_tickets WHERE event_id=? AND token=?) AND EXISTS(SELECT 1 FROM events WHERE id=? AND starts_at<=unixepoch() AND status='published') RETURNING user_id",id,id,token,id).Scan(&uid)
 if errors.Is(err,sql.ErrNoRows){http.Error(w,"بلیت معتبر یا قابل استفاده نیست",409);return};if err!=nil{web.Error(w,err);return}
 _,err=tx.ExecContext(r.Context(),"INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'event.ticket.checkin',?)",web.User(r).ID,strconv.FormatInt(id,10)+":"+strconv.FormatInt(uid,10));if err==nil{err=tx.Commit()};if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/events/"+strconv.FormatInt(id,10))
}
func(h Handler)issueCertificates(w http.ResponseWriter,r *http.Request){
 id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil{http.NotFound(w,r);return}
 tx,err:=h.Service.DB.BeginTx(r.Context(),nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 var title string
 err=tx.QueryRowContext(r.Context(),"SELECT title FROM events WHERE id=? AND status='completed' AND ends_at<=unixepoch()",id).Scan(&title)
 if errors.Is(err,sql.ErrNoRows){http.Error(w,"صدور گواهی پس از پایان رویداد ممکن است",409);return};if err!=nil{web.Error(w,err);return}
 _,err=tx.ExecContext(r.Context(),"INSERT INTO event_certificates(id,event_id,user_id,recipient,event_title) SELECT lower(hex(randomblob(16))),r.event_id,r.user_id,COALESCE(NULLIF(p.display_name,''),u.username),? FROM event_registrations r JOIN users u ON u.id=r.user_id LEFT JOIN member_profiles p ON p.user_id=u.id WHERE r.event_id=? AND r.status='attended' ON CONFLICT(event_id,user_id) DO NOTHING",title,id)
 if err==nil{_,err=tx.ExecContext(r.Context(),"INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'event.certificates.issue',?)",web.User(r).ID,id)}
 if err==nil{err=tx.Commit()};if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/events/"+strconv.FormatInt(id,10))
}
func(h Handler)myCertificate(w http.ResponseWriter,r *http.Request){
 var code string;err:=h.Service.DB.QueryRowContext(r.Context(),"SELECT id FROM event_certificates WHERE event_id=? AND user_id=? AND revoked=0",r.PathValue("id"),web.User(r).ID).Scan(&code)
 if errors.Is(err,sql.ErrNoRows){http.Error(w,"گواهی هنوز صادر نشده است",404);return};if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/certificates/"+code)
}
func(h Handler)certificate(w http.ResponseWriter,r *http.Request){
 var c Certificate;var ts int64;var revoked int
 err:=h.Service.DB.QueryRowContext(r.Context(),"SELECT id,recipient,event_title,issued_at,revoked FROM event_certificates WHERE id=?",r.PathValue("code")).Scan(&c.ID,&c.Recipient,&c.Title,&ts,&revoked)
 if errors.Is(err,sql.ErrNoRows){http.NotFound(w,r);return};if err!=nil{web.Error(w,err);return};c.Issued=time.Unix(ts,0).In(tehran).Format("2006/01/02");c.Revoked=revoked!=0
 certificateView.Render(w,r,200,"اعتبارسنجی گواهی","",c,"")
}
