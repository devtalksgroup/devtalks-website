package auth

import (
 "context"
 "database/sql"
 "time"
)
type LoginRecord struct {
 Method string
 Time string
}

// Persist only the method and time, never an OTP, credential, or session token.
func recordLogin(ctx context.Context,tx *sql.Tx,id int64,method string)error{
 _,err:=tx.ExecContext(ctx,"INSERT INTO audit_logs(actor_id,action,target) VALUES(?,?,'account')",id,"auth.login."+method)
 return err
}
func(s Service) loginHistory(ctx context.Context,id int64)([]LoginRecord,error){
 rows,err:=s.DB.QueryContext(ctx,"SELECT action,created_at FROM audit_logs WHERE actor_id=? AND action IN ('auth.login.password','auth.login.otp','auth.login.github','auth.login.mfa') ORDER BY id DESC LIMIT 30",id)
 if err!=nil{return nil,err}
 defer rows.Close()
 var items []LoginRecord
 for rows.Next(){
  var a LoginRecord
  var ts int64
  if err=rows.Scan(&a.Method,&ts);err!=nil{return nil,err}
  switch a.Method {
  case "auth.login.password":a.Method="رمز عبور"
  case "auth.login.otp":a.Method="پیامک"
  case "auth.login.github":a.Method="GitHub"
  case "auth.login.mfa":a.Method="تأیید دومرحله‌ای"
  }
  a.Time=time.Unix(ts,0).UTC().Format(time.RFC3339)
  items=append(items,a)
 }
 return items,rows.Err()
}
