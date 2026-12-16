package auth

import (
 "crypto/rand"
 "crypto/subtle"
 "database/sql"
 "errors"
 "fmt"
 "math/big"
 "net/http"
 "strconv"
 "strings"

 "github.com/smae1993/kerman_dev_community/internal/platform/mailer"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
var communicationsView=web.NewView(views,"views/communications.html")
type CommunicationsData struct{Phone,Email string;SMS,EmailOpt,MailReady bool}
func(h Handler)registerCommunications(m *http.ServeMux){
 m.HandleFunc("GET /dashboard/communications",web.Require(h.communications))
 m.HandleFunc("POST /dashboard/communications",web.Require(h.saveCommunications))
}
func(h Handler)communications(w http.ResponseWriter,r *http.Request){h.renderCommunications(w,r,"")}
func(h Handler)renderCommunications(w http.ResponseWriter,r *http.Request,message string){
 var d CommunicationsData
 err:=h.Service.DB.QueryRowContext(r.Context(),"SELECT COALESCE(phone,''),COALESCE(email,''),newsletter_sms,newsletter_email FROM users WHERE id=?",web.User(r).ID).Scan(&d.Phone,&d.Email,&d.SMS,&d.EmailOpt)
 if err!=nil{web.Error(w,err);return};d.MailReady=h.Mail.Ready(r.Context());communicationsView.Render(w,r,200,"تنظیمات ارتباطات","member",d,message)
}
func(h Handler)saveCommunications(w http.ResponseWriter,r *http.Request){
 ctx:=r.Context();db:=h.Service.DB;uid:=web.User(r).ID;f:=r.PostForm;action:=f.Get("action")
 if action=="preferences"{
  smsOpt,emailOpt:=0,0;if f.Get("sms")=="1"{smsOpt=1};if f.Get("email_opt")=="1"{emailOpt=1}
  _,err:=db.ExecContext(ctx,"UPDATE users SET newsletter_sms=CASE WHEN phone IS NOT NULL THEN ? ELSE 0 END,newsletter_email=CASE WHEN email IS NOT NULL THEN ? ELSE 0 END WHERE id=?",smsOpt,emailOpt,uid)
  if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/dashboard/communications");return
 }
 if !h.recent(r){h.renderCommunications(w,r,"برای تغییر ایمیل ابتدا دوباره وارد حساب شوید.");return}
 if err:=h.Service.throttle(ctx,"email-verify:"+strconv.FormatInt(uid,10),10);err!=nil{h.renderCommunications(w,r,"تعداد تلاش‌ها زیاد است.");return}
 email:=strings.ToLower(strings.TrimSpace(f.Get("email")));if !mailer.ValidAddress(email){http.Error(w,"ایمیل نامعتبر",400);return}
 o:=OTP{Secret:h.Secret}
 if action=="email-request"{
  if !h.Mail.Ready(ctx){h.renderCommunications(w,r,"SMTP هنوز تنظیم نشده است.");return}
  var count int;if err:=db.QueryRowContext(ctx,"SELECT count(*) FROM users WHERE email=? COLLATE NOCASE AND id!=?",email,uid).Scan(&count);err!=nil{web.Error(w,err);return};if count!=0{h.renderCommunications(w,r,"ایمیل قابل اتصال نیست.");return}
  n,err:=rand.Int(rand.Reader,big.NewInt(1000000));if err!=nil{web.Error(w,err);return};code:=fmt.Sprintf("%06d",n.Int64());hash,err:=o.hash("email:"+strconv.FormatInt(uid,10)+":"+email,code);if err!=nil{web.Error(w,err);return}
  res,err:=db.ExecContext(ctx,"INSERT INTO email_challenges(user_id,email,code_hash,expires_at,sent_at) VALUES(?,?,?,unixepoch()+600,unixepoch()) ON CONFLICT(user_id) DO UPDATE SET email=excluded.email,code_hash=excluded.code_hash,expires_at=excluded.expires_at,sent_at=excluded.sent_at,attempts=0 WHERE email_challenges.sent_at<=unixepoch()-60",uid,email,hash);if err!=nil{web.Error(w,err);return};affected,_:=res.RowsAffected();if affected!=1{h.renderCommunications(w,r,"بین ارسال کدها یک دقیقه فاصله لازم است.");return}
  err=h.Mail.Send(ctx,mailer.Message{To:email,Subject:"تأیید ایمیل انجمن",Body:"کد تأیید ایمیل شما: "+code+"\nاین کد ده دقیقه اعتبار دارد."})
  if err!=nil{_,_=db.ExecContext(ctx,"DELETE FROM email_challenges WHERE user_id=? AND code_hash=?",uid,hash);h.renderCommunications(w,r,"ارسال ایمیل ناموفق بود.");return}
  h.renderCommunications(w,r,"کد ارسال شد. ایمیل و کد را در فرم تأیید وارد کنید.");return
 }
 if action!="email-confirm"{http.Error(w,"عملیات نامعتبر",400);return}
 code:=f.Get("code");if !codePattern.MatchString(code){http.Error(w,"کد نامعتبر",400);return}
 hash,err:=o.hash("email:"+strconv.FormatInt(uid,10)+":"+email,code);if err!=nil{web.Error(w,err);return}
 tx,err:=db.BeginTx(ctx,nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 var stored string;err=tx.QueryRowContext(ctx,"SELECT code_hash FROM email_challenges WHERE user_id=? AND email=? AND attempts<5 AND expires_at>unixepoch()",uid,email).Scan(&stored)
 if errors.Is(err,sql.ErrNoRows){http.Error(w,"کد منقضی یا نامعتبر",422);return};if err!=nil{web.Error(w,err);return}
 if subtle.ConstantTimeCompare([]byte(hash),[]byte(stored))!=1{
  if _,err=tx.ExecContext(ctx,"UPDATE email_challenges SET attempts=attempts+1 WHERE user_id=?",uid);err!=nil{web.Error(w,err);return};if err=tx.Commit();err!=nil{web.Error(w,err);return};http.Error(w,"کد نامعتبر",422);return
 }
 res,err:=tx.ExecContext(ctx,"UPDATE users SET email=?,newsletter_email=0 WHERE id=? AND NOT EXISTS(SELECT 1 FROM users WHERE email=? COLLATE NOCASE AND id!=?)",email,uid,email,uid)
 if err!=nil{web.Error(w,err);return};n,_:=res.RowsAffected();if n!=1{http.Error(w,"ایمیل قابل اتصال نیست",409);return}
 if _,err=tx.ExecContext(ctx,"DELETE FROM email_challenges WHERE user_id=?",uid);err!=nil{web.Error(w,err);return};if err=tx.Commit();err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/dashboard/communications")
}
