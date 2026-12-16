package mailer

import (
 "context"
 "crypto/tls"
 "database/sql"
 "errors"
 "fmt"
 "io"
 "mime"
 "mime/quotedprintable"
 "net"
 "net/mail"
 "net/smtp"
 "strings"
 "time"

 "github.com/smae1993/kerman_dev_community/internal/platform/sms"
)
type Message struct{To,Subject,Body string}
type Sender interface{Send(context.Context,Message)error}
type Configured struct{DB *sql.DB;Secret,Address,Mode string}
type SMTP struct{Address,Mode,Username,Password,From string}
func ValidAddress(raw string)bool{
 if len(raw)>254||strings.ContainsAny(raw,"\r\n\x00")||raw==""{return false}
 a,err:=mail.ParseAddress(raw);return err==nil&&a.Address==raw&&strings.Contains(raw,"@")&&strings.IndexFunc(raw,func(r rune)bool{return r<33||r>126})<0
}
func(c Configured)load(ctx context.Context)(SMTP,error){
 s:=SMTP{Address:c.Address,Mode:c.Mode};var encrypted string
 if _,_,err:=net.SplitHostPort(c.Address);err!=nil||(c.Mode!="starttls"&&c.Mode!="tls"){return s,errors.New("SMTP transport is not configured")}
 if err:=c.DB.QueryRowContext(ctx,"SELECT username,encrypted_password,from_address FROM smtp_settings WHERE id=1").Scan(&s.Username,&encrypted,&s.From);err!=nil{return s,errors.New("SMTP settings unavailable")}
 if encrypted!=""{p,err:=sms.Decrypt(c.Secret,encrypted);if err!=nil{return s,errors.New("SMTP credentials unavailable")};s.Password=p}
 if !ValidAddress(s.From)||(s.Username=="")!=(s.Password==""){return s,errors.New("SMTP settings invalid")};return s,nil
}
func(c Configured)Ready(ctx context.Context)bool{_,err:=c.load(ctx);return err==nil}
func(c Configured)Send(ctx context.Context,m Message)error{s,err:=c.load(ctx);if err!=nil{return err};return s.Send(ctx,m)}
func(s SMTP)Send(ctx context.Context,m Message)error{
 if !ValidAddress(s.From)||!ValidAddress(m.To)||strings.ContainsAny(m.Subject,"\r\n\x00")||len(m.Subject)>250||strings.TrimSpace(m.Subject)==""||len(m.Body)>60000{return errors.New("invalid email")}
 host,_,err:=net.SplitHostPort(s.Address);if err!=nil{return errors.New("invalid SMTP address")}
 dialer:=net.Dialer{Timeout:8*time.Second};conn,err:=dialer.DialContext(ctx,"tcp",s.Address);if err!=nil{return errors.New("SMTP unavailable")};defer conn.Close()
 deadline:=time.Now().Add(15*time.Second);if d,ok:=ctx.Deadline();ok&&d.Before(deadline){deadline=d};_ = conn.SetDeadline(deadline)
 tlsConfig:=&tls.Config{ServerName:host,MinVersion:tls.VersionTLS12}
 if s.Mode=="tls"{secure:=tls.Client(conn,tlsConfig);if err=secure.HandshakeContext(ctx);err!=nil{return errors.New("SMTP TLS unavailable")};conn=secure}else if s.Mode!="starttls"{return errors.New("SMTP requires TLS")}
 client,err:=smtp.NewClient(conn,host);if err!=nil{return errors.New("SMTP handshake failed")};defer client.Close()
 if s.Mode=="starttls"{if ok,_:=client.Extension("STARTTLS");!ok{return errors.New("SMTP STARTTLS required")};if err=client.StartTLS(tlsConfig);err!=nil{return errors.New("SMTP TLS failed")}}
 if s.Username!=""{if err=client.Auth(smtp.PlainAuth("",s.Username,s.Password,host));err!=nil{return errors.New("SMTP authentication failed")}}
 if err=client.Mail(s.From);err!=nil{return errors.New("SMTP sender rejected")}
 if err=client.Rcpt(m.To);err!=nil{return errors.New("SMTP recipient rejected")}
 writer,err:=client.Data();if err!=nil{return errors.New("SMTP DATA rejected")}
 headers:=fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n",s.From,m.To,mime.QEncoding.Encode("UTF-8",m.Subject),time.Now().UTC().Format(time.RFC1123Z))
 if _,err=io.WriteString(writer,headers);err!=nil{return errors.New("SMTP write failed")}
 qp:=quotedprintable.NewWriter(writer);if _,err=io.WriteString(qp,m.Body);err!=nil{return errors.New("SMTP write failed")};if err=qp.Close();err!=nil{return errors.New("SMTP write failed")}
 if err=writer.Close();err!=nil{return errors.New("SMTP message rejected")};_ = client.Quit();return nil
}
