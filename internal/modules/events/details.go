package events

import (
 "database/sql"
 "errors"
 "net/http"
 "strconv"
 "strings"

 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
type CoverChoice struct{ID int64;Title string}
type Details struct{Format,OnlineURL string;CoverID int64;Images []CoverChoice}
func(h Handler)loadDetails(r *http.Request,id int64,admin bool,showOnline bool)(Details,error){
 var d Details;var link string
 db:=h.Service.DB;ctx:=r.Context()
 err:=db.QueryRowContext(ctx,"SELECT format,online_url,COALESCE((SELECT id FROM media_assets WHERE id=e.cover_id AND visibility='public' AND mime='image/jpeg'),0) FROM events e WHERE id=?",id).Scan(&d.Format,&link,&d.CoverID);if err!=nil{return d,err}
 if admin||showOnline{d.OnlineURL=link}
 if admin{
  rows,err:=db.QueryContext(ctx,"SELECT id,title FROM media_assets WHERE visibility='public' AND mime='image/jpeg' ORDER BY id DESC LIMIT 200");if err!=nil{return d,err};defer rows.Close()
  for rows.Next(){var v CoverChoice;if err=rows.Scan(&v.ID,&v.Title);err!=nil{return d,err};d.Images=append(d.Images,v)};if err=rows.Err();err!=nil{return d,err}
 };return d,nil
}
func(h Handler)saveDetails(w http.ResponseWriter,r *http.Request){
 id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil||id<1{http.NotFound(w,r);return}
 f:=r.PostForm;format:=f.Get("format");online:=strings.TrimSpace(f.Get("online_url"))
 if format!="in-person"&&format!="online"&&format!="hybrid"{http.Error(w,"نوع رویداد نامعتبر",400);return}
 if !web.ValidURL(online)||(format!="in-person"&&online==""){http.Error(w,"نشانی آنلاین معتبر لازم است",400);return}
 if format=="in-person"{online=""}
 var cover any
 if raw:=f.Get("cover");raw!=""&&raw!="0"{
  var found int64;err=h.Service.DB.QueryRowContext(r.Context(),"SELECT id FROM media_assets WHERE id=? AND visibility='public' AND mime='image/jpeg'",raw).Scan(&found)
  if errors.Is(err,sql.ErrNoRows){http.Error(w,"تصویر نامعتبر",400);return};if err!=nil{web.Error(w,err);return};cover=found
 }
 res,err:=h.Service.DB.ExecContext(r.Context(),"UPDATE events SET format=?,online_url=?,cover_id=? WHERE id=?",format,online,cover,id)
 if err!=nil{web.Error(w,err);return};n,_:=res.RowsAffected();if n!=1{http.NotFound(w,r);return};web.Redirect(w,r,"/admin/events/"+strconv.FormatInt(id,10)+"/program")
}
type CertificateRow struct{ID,Recipient string;Revoked bool}
func(h Handler)certificates(r *http.Request,id int64)([]CertificateRow,error){
 rows,err:=h.Service.DB.QueryContext(r.Context(),"SELECT id,recipient,revoked FROM event_certificates WHERE event_id=? ORDER BY issued_at DESC LIMIT 1000",id);if err!=nil{return nil,err};defer rows.Close();var list []CertificateRow
 for rows.Next(){var c CertificateRow;if err=rows.Scan(&c.ID,&c.Recipient,&c.Revoked);err!=nil{return nil,err};list=append(list,c)};return list,rows.Err()
}
func(h Handler)revokeCertificate(w http.ResponseWriter,r *http.Request){
 id,err:=strconv.ParseInt(r.PathValue("id"),10,64);code:=r.PostForm.Get("code");if err!=nil||id<1||len(code)!=32{http.Error(w,"گواهی نامعتبر",400);return}
 tx,err:=h.Service.DB.BeginTx(r.Context(),nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 res,err:=tx.ExecContext(r.Context(),"UPDATE event_certificates SET revoked=1 WHERE event_id=? AND id=? AND revoked=0",id,code);if err!=nil{web.Error(w,err);return};n,_:=res.RowsAffected();if n!=1{http.NotFound(w,r);return}
 if _,err=tx.ExecContext(r.Context(),"INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'event.certificate.revoke',?)",web.User(r).ID,code);err==nil{err=tx.Commit()};if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/events/"+strconv.FormatInt(id,10)+"/program")
}
