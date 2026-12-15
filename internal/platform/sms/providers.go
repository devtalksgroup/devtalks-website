package sms

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strconv"
 "strings"
 "time"
)
type Credentials struct{Provider,Key,Username,Sender string}
type SMSIR struct{Key,Sender string}
type IPPanel struct{Key,Sender string}
type Melipayamak struct{Username,Key,Sender string}
var senderPattern=regexp.MustCompile("^\\+?[0-9]{3,30}$")
func ValidCredentials(c Credentials)bool{
 if len(c.Key)<8||len(c.Key)>512||strings.ContainsAny(c.Key,"\r\n\x00")||len(c.Username)>160||strings.ContainsAny(c.Username,"\r\n\x00"){return false}
 switch c.Provider{
 case "kavenegar":return ValidKey(c.Key)&&(c.Sender==""||senderPattern.MatchString(c.Sender))
 case "smsir":n,e:=strconv.ParseInt(c.Sender,10,64);return e==nil&&n>0&&senderPattern.MatchString(c.Sender)
 case "ippanel":return strings.HasPrefix(c.Sender,"+98")&&senderPattern.MatchString(c.Sender)
 case "melipayamak":return c.Username!=""&&senderPattern.MatchString(c.Sender)
 default:return false
 }
}
func NewProvider(c Credentials)(Provider,error){
 if !ValidCredentials(c){return nil,errors.New("invalid SMS credentials")}
 switch c.Provider{
 case "kavenegar":return Kavenegar{Key:c.Key,Sender:c.Sender},nil
 case "smsir":return SMSIR{Key:c.Key,Sender:c.Sender},nil
 case "ippanel":return IPPanel{Key:c.Key,Sender:c.Sender},nil
 case "melipayamak":return Melipayamak{Username:c.Username,Key:c.Key,Sender:c.Sender},nil
 default:return nil,errors.New("unsupported SMS provider")
 }
}
func validateMessage(m Message)error{
 if !ValidPhone(m.To)||strings.TrimSpace(m.Body)==""||len(m.Body)>1000{return errors.New("invalid SMS message")};return nil
}
func post(ctx context.Context,endpoint,contentType,authHeader,authValue string,body io.Reader,out any)error{
 req,err:=http.NewRequestWithContext(ctx,http.MethodPost,endpoint,body);if err!=nil{return errors.New("SMS request failed")}
 req.Header.Set("Content-Type",contentType);req.Header.Set("Accept","application/json")
 if authHeader!=""{req.Header.Set(authHeader,authValue)}
 client:=http.Client{Timeout:12*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 res,err:=client.Do(req);if err!=nil{return errors.New("SMS provider unavailable")};defer res.Body.Close()
 if res.StatusCode<200||res.StatusCode>=300||json.NewDecoder(io.LimitReader(res.Body,65536)).Decode(out)!=nil{return errors.New("SMS provider rejected request")};return nil
}
// SMS.ir bulk endpoint supports a one-recipient message.
func(s SMSIR)Send(ctx context.Context,m Message)error{
 if err:=validateMessage(m);err!=nil{return err};line,err:=strconv.ParseInt(s.Sender,10,64);if err!=nil{return errors.New("invalid SMS.ir sender")}
 body,err:=json.Marshal(map[string]any{"lineNumber":line,"messageText":m.Body,"mobiles":[]string{m.To}});if err!=nil{return err}
 var result struct{Status int `json:"status"`;Data struct{MessageIDs []int64 `json:"messageIds"`} `json:"data"`}
 if err=post(ctx,"https://api.sms.ir/v1/send/bulk","application/json","X-API-KEY",s.Key,bytes.NewReader(body),&result);err!=nil{return err}
 if result.Status!=1||len(result.Data.MessageIDs)==0||result.Data.MessageIDs[0]<=0{return errors.New("SMS.ir rejected request")};return nil
}
func(s IPPanel)Send(ctx context.Context,m Message)error{
 if err:=validateMessage(m);err!=nil{return err}
 body,err:=json.Marshal(map[string]any{"sending_type":"webservice","from_number":s.Sender,"message":m.Body,"params":map[string]any{"recipients":[]string{"+98"+m.To[1:]}}});if err!=nil{return err}
 var result struct{Meta struct{Status bool `json:"status"`} `json:"meta"`;Data struct{IDs []int64 `json:"message_outbox_ids"`} `json:"data"`}
 if err=post(ctx,"https://edge.ippanel.com/v1/api/send","application/json","Authorization",s.Key,bytes.NewReader(body),&result);err!=nil{return err}
 if !result.Meta.Status||len(result.Data.IDs)==0{return errors.New("IPPanel rejected request")};return nil
}
func(s Melipayamak)Send(ctx context.Context,m Message)error{
 if err:=validateMessage(m);err!=nil{return err}
 f:=url.Values{"username":{s.Username},"password":{s.Key},"from":{s.Sender},"to":{m.To},"text":{m.Body},"isFlash":{"false"}}
 var result struct{Value string;RetStatus int;StrRetStatus string}
 if err:=post(ctx,"https://rest.payamak-panel.com/api/SendSMS/SendSMS","application/x-www-form-urlencoded","","",strings.NewReader(f.Encode()),&result);err!=nil{return err}
 id,err:=strconv.ParseInt(result.Value,10,64);if result.RetStatus!=1||err!=nil||id<=0{return errors.New("Melipayamak rejected request")};return nil
}
