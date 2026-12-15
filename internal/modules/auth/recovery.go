package auth

import (
 "context"
 "crypto/rand"
 "crypto/subtle"
 "database/sql"
 "errors"
 "fmt"
 "math/big"
 "net"
 "net/http"
 "strconv"
 "strings"

 "github.com/smae1993/kerman_dev_community/internal/platform/sms"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
 "golang.org/x/crypto/bcrypt"
)
var recoverView=web.NewView(views,"views/recover.html")
type RecoveryData struct{Phone string;Sent bool}
func(h Handler)sendChallenge(ctx context.Context,purpose string,uid int64,phone,ip string)error{
 if !sms.ValidPhone(phone)||!h.SMS.Ready(ctx){return ErrSMSUnavailable}
 if err:=h.Service.throttle(ctx,"challenge-ip:"+ip,12);err!=nil{return err}
 if err:=h.Service.throttle(ctx,"challenge-phone:"+phone,4);err!=nil{return err}
 n,err:=rand.Int(rand.Reader,big.NewInt(1000000));if err!=nil{return err}
 code:=fmt.Sprintf("%06d",n.Int64());o:=OTP{Secret:h.Secret};hash,err:=o.hash(purpose+":"+strconv.FormatInt(uid,10)+":"+phone,code);if err!=nil{return err}
 res,err:=h.Service.DB.ExecContext(ctx,"INSERT INTO account_challenges(purpose,user_id,phone,code_hash,expires_at,sent_at) VALUES(?,?,?,?,unixepoch()+300,unixepoch()) ON CONFLICT(purpose,user_id) DO UPDATE SET phone=excluded.phone,code_hash=excluded.code_hash,expires_at=excluded.expires_at,sent_at=excluded.sent_at,attempts=0 WHERE account_challenges.sent_at<=unixepoch()-60",purpose,uid,phone,hash);if err!=nil{return err}
 count,err:=res.RowsAffected();if err!=nil{return err};if count!=1{return ErrRate}
 err=h.SMS.SendCode(ctx,phone,code,"کد تأیید امنیت حساب انجمن برنامه‌نویسان کرمان: "+code+" (۵ دقیقه اعتبار)")
 if err!=nil{_,_=h.Service.DB.ExecContext(ctx,"DELETE FROM account_challenges WHERE purpose=? AND user_id=? AND code_hash=?",purpose,uid,hash);return ErrSMSUnavailable};return nil
}
func(h Handler)verifyChallenge(ctx context.Context,tx *sql.Tx,purpose string,uid int64,phone,code string)(bool,error){
 if !sms.ValidPhone(phone)||!codePattern.MatchString(code){return false,nil}
 var stored string
 err:=tx.QueryRowContext(ctx,"SELECT code_hash FROM account_challenges WHERE purpose=? AND user_id=? AND phone=? AND attempts<5 AND expires_at>unixepoch()",purpose,uid,phone).Scan(&stored)
 if errors.Is(err,sql.ErrNoRows){return false,nil};if err!=nil{return false,err}
 o:=OTP{Secret:h.Secret};hash,err:=o.hash(purpose+":"+strconv.FormatInt(uid,10)+":"+phone,code);if err!=nil{return false,err}
 if subtle.ConstantTimeCompare([]byte(hash),[]byte(stored))!=1{
  _,err=tx.ExecContext(ctx,"UPDATE account_challenges SET attempts=attempts+1 WHERE purpose=? AND user_id=?",purpose,uid);return false,err
 }
 _,err=tx.ExecContext(ctx,"DELETE FROM account_challenges WHERE purpose=? AND user_id=?",purpose,uid);return err==nil,err
}
func remoteIP(r *http.Request)string{ip,_,_:=net.SplitHostPort(r.RemoteAddr);if ip==""{ip=r.RemoteAddr};return ip}
func(h Handler)bindPhone(w http.ResponseWriter,r *http.Request,uid int64,action string){
 phone:=strings.TrimSpace(r.PostForm.Get("phone"));if !sms.ValidPhone(phone){http.Error(w,"شماره معتبر نیست",400);return}
 ctx:=r.Context();db:=h.Service.DB
 if action=="bind-request"{
  var count int;if err:=db.QueryRowContext(ctx,"SELECT count(*) FROM users WHERE phone=?",phone).Scan(&count);err!=nil{web.Error(w,err);return};if count!=0{h.renderSecurity(w,r,"شماره قابل اتصال نیست.",nil);return}
  err:=h.sendChallenge(ctx,"bind",uid,phone,remoteIP(r));if err!=nil{if errors.Is(err,ErrRate)||errors.Is(err,ErrSMSUnavailable){h.renderSecurity(w,r,err.Error(),nil);return};web.Error(w,err);return}
  h.renderSecurity(w,r,"کد ارسال شد؛ همان شماره و کد را در فرم تأیید وارد کنید.",nil);return
 }
 tx,err:=db.BeginTx(ctx,nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 ok,err:=h.verifyChallenge(ctx,tx,"bind",uid,phone,r.PostForm.Get("code"));if err!=nil{web.Error(w,err);return}
 if !ok{if err=tx.Commit();err!=nil{web.Error(w,err);return};http.Error(w,"کد تأیید معتبر نیست",422);return}
 res,err:=tx.ExecContext(ctx,"UPDATE users SET phone=? WHERE id=? AND phone IS NULL AND NOT EXISTS(SELECT 1 FROM users WHERE phone=?)",phone,uid,phone);if err!=nil{web.Error(w,err);return};n,_:=res.RowsAffected();if n!=1{http.Error(w,"شماره قابل اتصال نیست",409);return}
 if err=tx.Commit();err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/dashboard/security")
}
func(h Handler)recover(w http.ResponseWriter,r *http.Request){
 if r.Method=="GET"{recoverView.Render(w,r,200,"بازیابی حساب","auth",RecoveryData{},"");return}
 phone:=strings.TrimSpace(r.PostForm.Get("phone"));if !sms.ValidPhone(phone){recoverView.Render(w,r,422,"بازیابی حساب","auth",RecoveryData{},"شماره معتبر نیست.");return}
 ctx:=r.Context();db:=h.Service.DB
 if err:=h.Service.throttle(ctx,"recover-ip:"+remoteIP(r),20);err!=nil{http.Error(w,"تعداد تلاش‌ها زیاد است",429);return}
 var uid int64
 err:=db.QueryRowContext(ctx,"SELECT id FROM users WHERE phone=? AND active=1",phone).Scan(&uid)
 if err!=nil&&!errors.Is(err,sql.ErrNoRows){web.Error(w,err);return}
 if r.PostForm.Get("action")=="request"{
  if uid!=0{_ = h.sendChallenge(ctx,"reset",uid,phone,remoteIP(r))}
  recoverView.Render(w,r,200,"بازیابی حساب","auth",RecoveryData{phone,true},"اگر شماره به حساب متصل باشد و سرویس فعال باشد، کد ارسال می‌شود.");return
 }
 if r.PostForm.Get("action")!="verify"{http.Error(w,"عملیات نامعتبر",400);return}
 password:=r.PostForm.Get("password")
 if uid==0||len(password)<12||len(password)>72||password!=r.PostForm.Get("confirm"){recoverView.Render(w,r,422,"بازیابی حساب","auth",RecoveryData{phone,true},"اطلاعات یا رمز جدید معتبر نیست.");return}
 hashed,err:=bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost);if err!=nil{web.Error(w,err);return}
 tx,err:=db.BeginTx(ctx,nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 ok,err:=h.verifyChallenge(ctx,tx,"reset",uid,phone,r.PostForm.Get("code"));if err!=nil{web.Error(w,err);return}
 if !ok{if err=tx.Commit();err!=nil{web.Error(w,err);return};recoverView.Render(w,r,422,"بازیابی حساب","auth",RecoveryData{phone,true},"کد نامعتبر یا منقضی است.");return}
 if _,err=tx.ExecContext(ctx,"UPDATE users SET password_hash=? WHERE id=? AND phone=?",string(hashed),uid,phone);err!=nil{web.Error(w,err);return}
 if _,err=tx.ExecContext(ctx,"DELETE FROM sessions WHERE user_id=?",uid);err!=nil{web.Error(w,err);return}
 if err=tx.Commit();err!=nil{web.Error(w,err);return};h.cookie(w,"",-1);web.Redirect(w,r,"/login")
}
