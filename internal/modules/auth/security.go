package auth

import (
 "context"
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha1"
 "crypto/subtle"
 "database/sql"
 "encoding/base32"
 "encoding/binary"
 "errors"
 "fmt"
 "html/template"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "time"

 "github.com/smae1993/kerman_dev_community/internal/platform/sms"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
 "golang.org/x/crypto/bcrypt"
)

var securityView=web.NewView(views,"views/security.html")
var mfaView=web.NewView(views,"views/mfa.html")
type SecurityData struct{Phone,Setup,URI string;QR template.URL;MFA,HasPassword,Fresh,SMSReady bool;Recovery []string;Sessions []SessionInfo;History []LoginRecord}
type SessionInfo struct{ID,Issued,Expires string;Current bool}
func (h Handler) registerSecurity(m *http.ServeMux){
 m.HandleFunc("GET /dashboard/security",web.Require(h.security))
 m.HandleFunc("POST /dashboard/security",web.Require(h.securityAction))
 m.HandleFunc("GET /login/mfa",h.mfa)
 m.HandleFunc("POST /login/mfa",h.mfa)
 m.HandleFunc("GET /login/recover",h.recover)
 m.HandleFunc("POST /login/recover",h.recover)
}
func sessionHash(r *http.Request)string{c,err:=r.Cookie("community_session");if err!=nil||len(c.Value)!=64{return ""};return digest(c.Value)}
func(h Handler) recent(r *http.Request)bool{
 var n int
 return h.Service.DB.QueryRowContext(r.Context(),"SELECT count(*) FROM sessions WHERE token_hash=? AND user_id=? AND issued_at>=unixepoch()-900 AND expires_at>unixepoch()",sessionHash(r),web.User(r).ID).Scan(&n)==nil&&n==1
}
func totpStep(secret,code string,now time.Time,last int64)int64{
 if !codePattern.MatchString(code){return -1}
 key,err:=base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret);if err!=nil||len(key)<20{return -1}
 for _,offset:=range []int64{0,-1,1}{
  step:=now.Unix()/30+offset;if step<=last||step<0{continue}
  var data [8]byte;binary.BigEndian.PutUint64(data[:],uint64(step))
  mac:=hmac.New(sha1.New,key);mac.Write(data[:]);sum:=mac.Sum(nil);off:=sum[len(sum)-1]&15
  n:=(binary.BigEndian.Uint32(sum[off:off+4])&0x7fffffff)%1000000
  if subtle.ConstantTimeCompare([]byte(fmt.Sprintf("%06d",n)),[]byte(code))==1{return step}
 };return -1
}
func(h Handler) security(w http.ResponseWriter,r *http.Request){message:="";if r.URL.Query().Get("required")=="1"{message="برای ورود به پنل مدیریت، ابتدا احراز هویت دومرحله‌ای را فعال کنید."};h.renderSecurity(w,r,message,nil)}
func(h Handler) renderSecurity(w http.ResponseWriter,r *http.Request,message string,recovery []string){
 var d SecurityData;var secret,hash string
 uid:=web.User(r).ID;db:=h.Service.DB;ctx:=r.Context()
 err:=db.QueryRowContext(ctx,"SELECT COALESCE(phone,''),mfa_secret,password_hash FROM users WHERE id=?",uid).Scan(&d.Phone,&secret,&hash)
 if err!=nil{web.Error(w,err);return};d.MFA=secret!="";d.HasPassword=hash!="";d.Fresh=h.recent(r);d.Recovery=recovery;d.SMSReady=h.SMS.Ready(ctx)
 if !d.MFA{
  var encrypted string
  err=db.QueryRowContext(ctx,"SELECT secret FROM mfa_enrollments WHERE user_id=? AND session_hash=? AND expires_at>unixepoch()",uid,sessionHash(r)).Scan(&encrypted)
  if err==nil{d.Setup,err=sms.Decrypt(h.Secret,encrypted);if err!=nil{web.Error(w,err);return};d.URI="otpauth://totp/"+url.PathEscape("Kerman Developers:"+web.User(r).Username)+"?secret="+url.QueryEscape(d.Setup)+"&issuer="+url.QueryEscape("Kerman Developers")+"&algorithm=SHA1&digits=6&period=30";d.QR,err=web.QRImage(d.URI);if err!=nil{web.Error(w,err);return}}else if !errors.Is(err,sql.ErrNoRows){web.Error(w,err);return}
 }
 rows,err:=db.QueryContext(ctx,"SELECT token_hash,issued_at,expires_at FROM sessions WHERE user_id=? AND expires_at>unixepoch() ORDER BY issued_at DESC LIMIT 100",uid);if err!=nil{web.Error(w,err);return};defer rows.Close()
 for rows.Next(){var s SessionInfo;var issued,expires int64;if err=rows.Scan(&s.ID,&issued,&expires);err!=nil{web.Error(w,err);return};s.Current=s.ID==sessionHash(r);if issued>0{s.Issued=time.Unix(issued,0).Format("2006/01/02 15:04")};s.Expires=time.Unix(expires,0).Format("2006/01/02 15:04");d.Sessions=append(d.Sessions,s)}
 if err=rows.Err();err!=nil{web.Error(w,err);return};rows.Close()
 d.History,err=h.Service.loginHistory(ctx,uid);if err!=nil{web.Error(w,err);return};securityView.Render(w,r,200,"امنیت حساب","member",d,message)
}
func(h Handler) securityAction(w http.ResponseWriter,r *http.Request){
 uid:=web.User(r).ID;db:=h.Service.DB;ctx:=r.Context();action:=r.PostForm.Get("action")
 if action=="revoke"{
  id:=r.PostForm.Get("session");if len(id)!=64||id==sessionHash(r){http.Error(w,"نشست نامعتبر",400);return}
  if _,err:=db.ExecContext(ctx,"DELETE FROM sessions WHERE user_id=? AND token_hash=?",uid,id);err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/dashboard/security");return
 }
 if !h.recent(r){h.renderSecurity(w,r,"برای تغییر اطلاعات امنیتی ابتدا خارج شوید و دوباره وارد شوید (اعتبار ورود تازه: ۱۵ دقیقه).",nil);return}
 if err:=h.Service.throttle(ctx,"security:"+strconv.FormatInt(uid,10),20);err!=nil{if errors.Is(err,ErrRate){h.renderSecurity(w,r,err.Error(),nil);return};web.Error(w,err);return}
 var encrypted,oldHash,phone string
 if err:=db.QueryRowContext(ctx,"SELECT mfa_secret,password_hash,COALESCE(phone,'') FROM users WHERE id=?",uid).Scan(&encrypted,&oldHash,&phone);err!=nil{web.Error(w,err);return}
 var err error
 switch action{
 case "mfa-start":
  if encrypted!=""{http.Error(w,"احراز هویت دومرحله‌ای فعال است",409);return}
  raw:=make([]byte,20);if _,err=rand.Read(raw);err!=nil{web.Error(w,err);return}
  secret:=base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
  enc,e:=sms.Encrypt(h.Secret,secret);if e!=nil{h.renderSecurity(w,r,"کلید رمزنگاری سرور تنظیم نشده است.",nil);return}
  _,err=db.ExecContext(ctx,"INSERT INTO mfa_enrollments(user_id,secret,session_hash,expires_at) VALUES(?,?,?,unixepoch()+600) ON CONFLICT(user_id) DO UPDATE SET secret=excluded.secret,session_hash=excluded.session_hash,expires_at=excluded.expires_at",uid,enc,sessionHash(r))
 case "mfa-confirm":
  if encrypted!=""{http.Error(w,"احراز هویت دومرحله‌ای فعال است",409);return}
  tx,e:=db.BeginTx(ctx,nil);if e!=nil{web.Error(w,e);return};defer tx.Rollback()
  var enc string
  e=tx.QueryRowContext(ctx,"SELECT secret FROM mfa_enrollments WHERE user_id=? AND session_hash=? AND expires_at>unixepoch()",uid,sessionHash(r)).Scan(&enc)
  if errors.Is(e,sql.ErrNoRows){http.Error(w,"ابتدا فعال‌سازی را شروع کنید",409);return};if e!=nil{web.Error(w,e);return}
  secret,e:=sms.Decrypt(h.Secret,enc);if e!=nil{web.Error(w,e);return}
  step:=totpStep(secret,r.PostForm.Get("code"),time.Now(),-1);if step<0{http.Error(w,"کد تأیید نامعتبر",422);return}
  if _,e=tx.ExecContext(ctx,"UPDATE users SET mfa_secret=?,mfa_last_step=? WHERE id=? AND mfa_secret=''",enc,step,uid);e!=nil{web.Error(w,e);return}
  if _,e=tx.ExecContext(ctx,"DELETE FROM mfa_recovery_codes WHERE user_id=?",uid);e!=nil{web.Error(w,e);return}
  var codes []string
  for i:=0;i<8;i++{raw,e:=web.Token();if e!=nil{web.Error(w,e);return};code:=raw[:24];codes=append(codes,code);if _,e=tx.ExecContext(ctx,"INSERT INTO mfa_recovery_codes(user_id,code_hash) VALUES(?,?)",uid,digest(code));e!=nil{web.Error(w,e);return}}
  if _,e=tx.ExecContext(ctx,"DELETE FROM sessions WHERE user_id=? AND token_hash!=?",uid,sessionHash(r));e!=nil{web.Error(w,e);return}
  if _,e=tx.ExecContext(ctx,"UPDATE sessions SET mfa_verified=1 WHERE token_hash=?",sessionHash(r));e!=nil{web.Error(w,e);return}
  if _,e=tx.ExecContext(ctx,"DELETE FROM mfa_enrollments WHERE user_id=?",uid);e!=nil{web.Error(w,e);return}
  if e=tx.Commit();e!=nil{web.Error(w,e);return};h.renderSecurity(w,r,"فعال شد. کدهای بازیابی فقط همین بار نمایش داده می‌شوند.",codes);return
 case "mfa-disable":
  if h.RequireAdminMFA&&web.User(r).Can("admin.access"){http.Error(w,"احراز هویت دومرحله‌ای برای مدیران الزامی است",403);return}
  if encrypted==""{web.Redirect(w,r,"/dashboard/security");return}
  tx,e:=db.BeginTx(ctx,nil);if e!=nil{web.Error(w,e);return};defer tx.Rollback()
  ok,e:=h.verifyMFA(ctx,tx,uid,r.PostForm.Get("code"));if e!=nil{web.Error(w,e);return};if !ok{http.Error(w,"کد نامعتبر",422);return}
  if _,e=tx.ExecContext(ctx,"UPDATE users SET mfa_secret='',mfa_last_step=-1 WHERE id=?",uid);e!=nil{web.Error(w,e);return}
  if _,e=tx.ExecContext(ctx,"DELETE FROM mfa_recovery_codes WHERE user_id=?",uid);e!=nil{web.Error(w,e);return}
  if _,e=tx.ExecContext(ctx,"DELETE FROM sessions WHERE user_id=? AND token_hash!=?",uid,sessionHash(r));e!=nil{web.Error(w,e);return}
  err=tx.Commit()
 case "password":
  password:=r.PostForm.Get("new_password")
  if len(password)<12||len(password)>72||password!=r.PostForm.Get("confirm_password")||(oldHash!=""&&bcrypt.CompareHashAndPassword([]byte(oldHash),[]byte(r.PostForm.Get("old_password")))!=nil){h.renderSecurity(w,r,"رمز فعلی یا رمز جدید معتبر نیست.",nil);return}
  hashed,e:=bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost);if e!=nil{web.Error(w,e);return}
  tx,e:=db.BeginTx(ctx,nil);if e!=nil{web.Error(w,e);return};defer tx.Rollback()
  if _,e=tx.ExecContext(ctx,"UPDATE users SET password_hash=? WHERE id=?",string(hashed),uid);e!=nil{web.Error(w,e);return}
  if _,e=tx.ExecContext(ctx,"DELETE FROM sessions WHERE user_id=? AND token_hash!=?",uid,sessionHash(r));e!=nil{web.Error(w,e);return};err=tx.Commit()
 case "bind-request","bind-confirm":
  if phone!=""{http.Error(w,"شماره تأییدشده قبلاً ثبت شده است",409);return}
  h.bindPhone(w,r,uid,action);return
 default:http.Error(w,"عملیات نامعتبر",400);return
 }
 if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/dashboard/security")
}
func(h Handler)verifyMFA(ctx context.Context,tx *sql.Tx,uid int64,code string)(bool,error){
 code=strings.TrimSpace(code);var enc string;var last int64
 if err:=tx.QueryRowContext(ctx,"SELECT mfa_secret,mfa_last_step FROM users WHERE id=? AND active=1",uid).Scan(&enc,&last);err!=nil{return false,err}
 if enc==""{return false,nil}
 if len(code)==24{
  res,err:=tx.ExecContext(ctx,"DELETE FROM mfa_recovery_codes WHERE user_id=? AND code_hash=?",uid,digest(code));if err!=nil{return false,err};n,err:=res.RowsAffected();return n==1,err
 }
 secret,err:=sms.Decrypt(h.Secret,enc);if err!=nil{return false,err}
 step:=totpStep(secret,code,time.Now(),last);if step<0{return false,nil}
 res,err:=tx.ExecContext(ctx,"UPDATE users SET mfa_last_step=? WHERE id=? AND mfa_last_step<?",step,uid,step);if err!=nil{return false,err};n,err:=res.RowsAffected();return n==1,err
}
func(h Handler)pending(r *http.Request)(int64,error){
 var uid int64;hash:=sessionHash(r);if hash==""{return 0,sql.ErrNoRows}
 err:=h.Service.DB.QueryRowContext(r.Context(),"SELECT u.id FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=? AND s.mfa_verified=0 AND s.issued_at>unixepoch()-600 AND s.expires_at>unixepoch() AND u.mfa_secret!='' AND u.active=1",hash).Scan(&uid);return uid,err
}
func(h Handler)mfa(w http.ResponseWriter,r *http.Request){
 uid,err:=h.pending(r);if errors.Is(err,sql.ErrNoRows){web.Redirect(w,r,"/login");return};if err!=nil{web.Error(w,err);return}
 if r.Method=="GET"{mfaView.Render(w,r,200,"تأیید دومرحله‌ای","auth",nil,"");return}
 if r.PostForm.Get("action")=="cancel"{_,err=h.Service.DB.ExecContext(r.Context(),"DELETE FROM sessions WHERE token_hash=?",sessionHash(r));if err!=nil{web.Error(w,err);return};h.cookie(w,"",-1);web.Redirect(w,r,"/login");return}
 if err=h.Service.throttle(r.Context(),"mfa:"+strconv.FormatInt(uid,10),8);err!=nil{if errors.Is(err,ErrRate){mfaView.Render(w,r,429,"تأیید دومرحله‌ای","auth",nil,err.Error());return};web.Error(w,err);return}
 tx,err:=h.Service.DB.BeginTx(r.Context(),nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 ok,err:=h.verifyMFA(r.Context(),tx,uid,r.PostForm.Get("code"));if err!=nil{web.Error(w,err);return};if !ok{mfaView.Render(w,r,422,"تأیید دومرحله‌ای","auth",nil,"کد نامعتبر یا مصرف شده است.");return}
 res,err:=tx.ExecContext(r.Context(),"UPDATE sessions SET mfa_verified=1 WHERE token_hash=? AND user_id=? AND issued_at>unixepoch()-600 AND expires_at>unixepoch()",sessionHash(r),uid);if err!=nil{web.Error(w,err);return};n,_:=res.RowsAffected();if n!=1{http.Error(w,"نشست منقضی شده است",403);return}
 if err=recordLogin(r.Context(),tx,uid,"mfa");err!=nil{web.Error(w,err);return}
 if err=tx.Commit();err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/dashboard")
}
