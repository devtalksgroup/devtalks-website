package web

import (
 "encoding/base64"
 "html/template"

 qrcode "github.com/skip2/go-qrcode"
)
// QRImage encodes trusted server-generated text locally; no external QR service sees it.
func QRImage(value string)(template.URL,error){
 png,err:=qrcode.Encode(value,qrcode.Medium,256);if err!=nil{return "",err}
 return template.URL("data:image/png;base64,"+base64.StdEncoding.EncodeToString(png)),nil
}
