package settings

import (
 "database/sql"
 "embed"
 "errors"
 "net/http"
 "strings"
 "time"

 "github.com/smae1993/kerman_dev_community/internal/platform/sms"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
//go:embed views/*.html
var views embed.FS
var settingsView=web.NewView(views,"views/sms.html")
type Handler struct{DB *sql.DB;Secret string;DataDir,SMTPAddress,SMTPMode string}
type Config struct{Provider,Username,Sender,EncryptedKey,LastStatus,OTPTemplate,OTPParameter string;LastTest int64;Configured,KeyReady bool}
func(h Handler)Register(m *http.ServeMux){
 h.registerEmail(m)
 m.HandleFunc("GET /admin/settings",web.Permit("settings.manage",h.show))
 m.HandleFunc("POST /admin/settings",web.Permit("settings.manage",h.save))
 m.HandleFunc("POST /admin/settings/sms/test",web.Permit("settings.manage",h.test))
}
func(h Handler)load(r *http.Request)(Config,error){
 c:=Config{Provider:"kavenegar",OTPParameter:"Code"};_,e:=sms.Encrypt(h.Secret,"check");c.KeyReady=e==nil
 err:=h.DB.QueryRowContext(r.Context(),"SELECT provider,username,encrypted_key,sender,last_test_at,last_test_status,otp_template,otp_parameter FROM sms_settings WHERE id=1").Scan(&c.Provider,&c.Username,&c.EncryptedKey,&c.Sender,&c.LastTest,&c.LastStatus,&c.OTPTemplate,&c.OTPParameter)
 if errors.Is(err,sql.ErrNoRows){return c,nil};c.Configured=c.EncryptedKey!="";return c,err
}
func(h Handler)show(w http.ResponseWriter,r *http.Request){c,err:=h.load(r);if err!=nil{web.Error(w,err);return};settingsView.Render(w,r,200,"تنظیمات پیامک","admin",c,"")}
func(h Handler)save(w http.ResponseWriter,r *http.Request){
 c,err:=h.load(r);if err!=nil{web.Error(w,err);return}
 provider:=r.PostForm.Get("provider");username:=strings.TrimSpace(r.PostForm.Get("username"));sender:=strings.TrimSpace(r.PostForm.Get("sender"));key:=strings.TrimSpace(r.PostForm.Get("api_key"));template:=strings.TrimSpace(r.PostForm.Get("otp_template"));parameter:=strings.TrimSpace(r.PostForm.Get("otp_parameter"))
 if key==""&&provider==c.Provider&&c.Configured{key,err=sms.Decrypt(h.Secret,c.EncryptedKey);if err!=nil{settingsView.Render(w,r,422,"تنظیمات پیامک","admin",c,"کلید فعلی قابل بازیابی نیست؛ کلید جدید وارد کنید.");return}}
 if !sms.ValidTemplate(provider,template,parameter)||!c.KeyReady||!sms.ValidCredentials(sms.Credentials{Provider:provider,Key:key,Username:username,Sender:sender}){settingsView.Render(w,r,422,"تنظیمات پیامک","admin",c,"اطلاعات سرویس‌دهنده، شماره فرستنده یا کلید معتبر نیست.");return}
 encrypted,err:=sms.Encrypt(h.Secret,key);if err!=nil{web.Error(w,err);return}
 tx,err:=h.DB.BeginTx(r.Context(),nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 _,err=tx.ExecContext(r.Context(),"INSERT INTO sms_settings(id,provider,encrypted_key,sender,username,otp_template,otp_parameter) VALUES(1,?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET provider=excluded.provider,encrypted_key=excluded.encrypted_key,sender=excluded.sender,username=excluded.username,otp_template=excluded.otp_template,otp_parameter=excluded.otp_parameter,last_test_status=''",provider,encrypted,sender,username,template,parameter)
 if err==nil{_,err=tx.ExecContext(r.Context(),"INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'sms.settings.update',?)",web.User(r).ID,provider)}
 if err==nil{err=tx.Commit()};if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/settings")
}
func(h Handler)test(w http.ResponseWriter,r *http.Request){
 c,err:=h.load(r);if err!=nil{web.Error(w,err);return}
 phone:=strings.TrimSpace(r.PostForm.Get("phone"));configured:=sms.Configured{DB:h.DB,Secret:h.Secret}
 if !configured.Ready(r.Context())||!sms.ValidPhone(phone){settingsView.Render(w,r,422,"تنظیمات پیامک","admin",c,"شماره موبایل یا تنظیمات پیامک معتبر نیست.");return}
 res,err:=h.DB.ExecContext(r.Context(),"UPDATE sms_settings SET last_test_at=?,last_test_status='در حال ارسال' WHERE id=1 AND last_test_at<=?",time.Now().Unix(),time.Now().Unix()-60);if err!=nil{web.Error(w,err);return}
 n,_:=res.RowsAffected();if n!=1{http.Error(w,"برای ارسال آزمایشی بعدی یک دقیقه صبر کنید",429);return}
 err=configured.Send(r.Context(),sms.Message{To:phone,Body:"پیامک آزمایشی انجمن برنامه‌نویسان کرمان"})
 status:="پیام توسط سرویس‌دهنده پذیرفته شد";if err!=nil{status="ارسال ناموفق؛ تنظیمات و اعتبار پنل را بررسی کنید"}
 _,err=h.DB.ExecContext(r.Context(),"UPDATE sms_settings SET last_test_status=? WHERE id=1",status);if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/settings")
}
