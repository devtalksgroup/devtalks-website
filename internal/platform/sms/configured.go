package sms

import (
 "context"
 "database/sql"
 "errors"
)
type Configured struct{DB *sql.DB;Secret string}
func(c Configured)load(ctx context.Context)(Provider,error){
 var credentials Credentials;var encrypted string
 err:=c.DB.QueryRowContext(ctx,"SELECT provider,encrypted_key,sender,username FROM sms_settings WHERE id=1").Scan(&credentials.Provider,&encrypted,&credentials.Sender,&credentials.Username)
 if err!=nil{return nil,errors.New("SMS provider is not configured")}
 credentials.Key,err=Decrypt(c.Secret,encrypted);if err!=nil{return nil,errors.New("SMS configuration unavailable")}
 return NewProvider(credentials)
}
func(c Configured)Send(ctx context.Context,m Message)error{
 p,err:=c.load(ctx);if err!=nil{return err};return p.Send(ctx,m)
}
func(c Configured)Ready(ctx context.Context)bool{_,err:=c.load(ctx);return err==nil}
