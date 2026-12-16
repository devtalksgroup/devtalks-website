package sms

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "net/url"
 "regexp"
 "strconv"
 "strings"
)
type CodeSender interface{SendCode(context.Context,string,string,string)error}
var otpCodePattern=regexp.MustCompile("^[0-9]{6}$")
var otpTemplatePattern=regexp.MustCompile("^[A-Za-z0-9_-]{1,100}$")
var otpParameterPattern=regexp.MustCompile("^[A-Za-z][A-Za-z0-9_]{0,49}$")
func ValidTemplate(provider,template,parameter string)bool{
 if template==""{return true}
 if !otpTemplatePattern.MatchString(template){return false}
 switch provider{
 case "smsir","melipayamak":id,err:=strconv.ParseInt(template,10,64);if err!=nil||id<=0{return false}
 }
 return (provider!="smsir"&&provider!="ippanel")||otpParameterPattern.MatchString(parameter)
}
func SendCode(ctx context.Context,p Provider,to,code,body string)error{
 if !ValidPhone(to)||!otpCodePattern.MatchString(code){return errors.New("invalid OTP")}
 if sender,ok:=p.(CodeSender);ok{return sender.SendCode(ctx,to,code,body)}
 return p.Send(ctx,Message{To:to,Body:body})
}
func(c Configured)SendCode(ctx context.Context,to,code,body string)error{
 if !ValidPhone(to)||!otpCodePattern.MatchString(code){return errors.New("invalid OTP")}
 var cred Credentials;var encrypted,template,parameter string
 err:=c.DB.QueryRowContext(ctx,"SELECT provider,encrypted_key,sender,username,otp_template,otp_parameter FROM sms_settings WHERE id=1").Scan(&cred.Provider,&encrypted,&cred.Sender,&cred.Username,&template,&parameter)
 if err!=nil{return errors.New("SMS provider is not configured")}
 cred.Key,err=Decrypt(c.Secret,encrypted);if err!=nil{return errors.New("SMS configuration unavailable")}
 if !ValidCredentials(cred)||!ValidTemplate(cred.Provider,template,parameter){return errors.New("invalid SMS settings")}
 if template==""{p,err:=NewProvider(cred);if err!=nil{return err};return p.Send(ctx,Message{To:to,Body:body})}
 switch cred.Provider{
 case "kavenegar":
  form:=url.Values{"receptor":{to},"token":{code},"template":{template}}
  var result struct{Return struct{Status int}}
  err=post(ctx,"https://api.kavenegar.com/v1/"+url.PathEscape(cred.Key)+"/verify/lookup.json","application/x-www-form-urlencoded","","",strings.NewReader(form.Encode()),&result)
  if err!=nil||result.Return.Status!=200{return errors.New("OTP request rejected")}
 case "smsir":
  id,_:=strconv.ParseInt(template,10,64)
  data,_:=json.Marshal(map[string]any{"mobile":to,"templateId":id,"parameters":[]map[string]string{{"name":parameter,"value":code}}})
  var result struct{Status int `json:"status"`;Data struct{ID int64 `json:"messageId"`} `json:"data"`}
  err=post(ctx,"https://api.sms.ir/v1/send/verify","application/json","X-API-KEY",cred.Key,bytes.NewReader(data),&result)
  if err!=nil||result.Status!=1||result.Data.ID<=0{return errors.New("OTP request rejected")}
 case "ippanel":
  data,_:=json.Marshal(map[string]any{"sending_type":"pattern","from_number":cred.Sender,"code":template,"recipients":[]string{"+98"+to[1:]},"params":map[string]string{parameter:code}})
  var result struct{Meta struct{Status bool `json:"status"`} `json:"meta"`;Data struct{IDs []int64 `json:"message_outbox_ids"`} `json:"data"`}
  err=post(ctx,"https://edge.ippanel.com/v1/api/send","application/json","Authorization",cred.Key,bytes.NewReader(data),&result)
  if err!=nil||!result.Meta.Status||len(result.Data.IDs)==0{return errors.New("OTP request rejected")}
 case "melipayamak":
  form:=url.Values{"username":{cred.Username},"password":{cred.Key},"to":{to},"text":{code},"bodyId":{template}}
  var result struct{Value string;RetStatus int}
  err=post(ctx,"https://rest.payamak-panel.com/api/SendSMS/BaseServiceNumber","application/x-www-form-urlencoded","","",strings.NewReader(form.Encode()),&result)
  id,e:=strconv.ParseInt(result.Value,10,64)
  if err!=nil||result.RetStatus!=1||e!=nil||id<=0{return errors.New("OTP request rejected")}
 default:return errors.New("unsupported provider")
 }
 return nil
}
