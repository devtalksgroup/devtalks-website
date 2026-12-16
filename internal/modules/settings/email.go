package settings

import (
 "database/sql"
 "errors"
 "net/http"
 "strings"

 "github.com/smae1993/kerman_dev_community/internal/platform/mailer"
 "github.com/smae1993/kerman_dev_community/internal/platform/sms"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
var emailView=web.NewView(views,"views/email.html")
type EmailData struct{Address,Mode,Username,From,Status string;Configured,Ready bool}
func(h Handler)registerEmail(m *http.ServeMux){
 m.HandleFunc("GET /admin/settings/email",web.Admin(h.email))
 m.HandleFunc("POST /admin/settings/email",web.Admin(h.saveEmail))
}
func(h Handler)email(w http.ResponseWriter,r *http.Request){
 d:=EmailData{Address:h.SMTPAddress,Mode:h.SMTPMode}
 var encrypted string
 err:=h.DB.QueryRowContext(r.Context(),"SELECT username,encrypted_password,from_address,last_test_status FROM smtp_settings WHERE id=1").Scan(&d.Username,&encrypted,&d.From,&d.Status)
 if err!=nil&&!errors.Is(err,sql.ErrNoRows){web.Error(w,err);return}
 d.Configured=encrypted!="";d.Ready=(mailer.Configured{DB:h.DB,Secret:h.Secret,Address:h.SMTPAddress,Mode:h.SMTPMode}).Ready(r.Context())
 emailView.Render(w,r,200,"تنظیمات ایمیل","admin",d,"")
}
func(h Handler)saveEmail(w http.ResponseWriter,r *http.Request){
 ctx:=r.Context();db:=h.DB;action:=r.PostForm.Get("action")
 if action=="test"{
  to:=strings.TrimSpace(r.PostForm.Get("to"));if !mailer.ValidAddress(to){http.Error(w,"ایمیل نامعتبر",400);return}
  res,err:=db.ExecContext(ctx,"UPDATE smtp_settings SET last_test_at=unixepoch(),last_test_status='در حال ارسال' WHERE id=1 AND last_test_at<=unixepoch()-60");if err!=nil{web.Error(w,err);return};n,_:=res.RowsAffected();if n!=1{http.Error(w,"ابتدا تنظیمات را ذخیره کنید و بین ارسال‌ها یک دقیقه فاصله بگذارید",429);return}
  err=(mailer.Configured{DB:db,Secret:h.Secret,Address:h.SMTPAddress,Mode:h.SMTPMode}).Send(ctx,mailer.Message{To:to,Subject:"ایمیل آزمایشی انجمن",Body:"این ایمیل برای بررسی تنظیمات SMTP ارسال شده است."})
  status:="پیام توسط SMTP پذیرفته شد";if err!=nil{status="ارسال ناموفق؛ تنظیمات SMTP را بررسی کنید"}
  if _,err=db.ExecContext(ctx,"UPDATE smtp_settings SET last_test_status=? WHERE id=1",status);err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/settings/email");return
 }
 if action!="save"{http.Error(w,"عملیات نامعتبر",400);return}
 username:=strings.TrimSpace(r.PostForm.Get("username"));password:=r.PostForm.Get("password");from:=strings.TrimSpace(r.PostForm.Get("from"))
 if !mailer.ValidAddress(from)||len(username)>250||len(password)>512||strings.ContainsAny(username,"\r\n\x00"){http.Error(w,"تنظیمات نامعتبر",400);return}
 var encrypted,previousUser string
 err:=db.QueryRowContext(ctx,"SELECT encrypted_password,username FROM smtp_settings WHERE id=1").Scan(&encrypted,&previousUser)
 if err!=nil&&!errors.Is(err,sql.ErrNoRows){web.Error(w,err);return}
 if username==""{encrypted=""}else if password!=""{encrypted,err=sms.Encrypt(h.Secret,password);if err!=nil{http.Error(w,"کلید رمزنگاری سرور تنظیم نشده است",409);return}}else if encrypted==""||username!=previousUser{http.Error(w,"رمز SMTP لازم است",400);return}
 _,err=db.ExecContext(ctx,"INSERT INTO smtp_settings(id,username,encrypted_password,from_address) VALUES(1,?,?,?) ON CONFLICT(id) DO UPDATE SET username=excluded.username,encrypted_password=excluded.encrypted_password,from_address=excluded.from_address,last_test_status=''",username,encrypted,from)
 if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/settings/email")
}
