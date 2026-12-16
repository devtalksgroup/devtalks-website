package web

import (
 "fmt"
 "net"
 "net/http"
 "net/netip"
 "strings"
)

// ParseTrustedProxies accepts only explicit proxy networks, not hostnames.
func ParseTrustedProxies(raw string)([]netip.Prefix,error){
 if strings.TrimSpace(raw)==""{return nil,nil}
 var result []netip.Prefix
 for _,part:=range strings.Split(raw,","){
  p,err:=netip.ParsePrefix(strings.TrimSpace(part))
  if err!=nil||p.Bits()==0{return nil,fmt.Errorf("APP_TRUSTED_PROXIES contains an invalid or overly broad CIDR")}
  result=append(result,p.Masked())
 }
 return result,nil
}

// ClientIP trusts X-Forwarded-For only when the direct peer is explicitly trusted.
// Walk the proxy chain from right to left, stopping at the first untrusted hop.
func ClientIP(trusted []netip.Prefix,next http.Handler)http.Handler{
 if len(trusted)==0{return next}
 contains:=func(ip netip.Addr)bool{
  ip=ip.Unmap()
  for _,p:=range trusted{if p.Contains(ip){return true}}
  return false
 }
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  host,_,err:=net.SplitHostPort(r.RemoteAddr)
  peer,parseErr:=netip.ParseAddr(host)
  if err!=nil||parseErr!=nil||!contains(peer){next.ServeHTTP(w,r);return}
  raw:=strings.Join(r.Header.Values("X-Forwarded-For"),",")
  parts:=strings.Split(raw,",")
  if len(raw)==0||len(raw)>4096||len(parts)>32{next.ServeHTTP(w,r);return}
  chain:=make([]netip.Addr,0,len(parts))
  for _,part:=range parts{
   ip,err:=netip.ParseAddr(strings.TrimSpace(part))
   if err!=nil||ip.Zone()!=""{next.ServeHTTP(w,r);return}
   chain=append(chain,ip.Unmap())
  }
  client:=peer.Unmap()
  for i:=len(chain)-1;i>=0&&contains(client);i--{client=chain[i]}
  clone:=r.Clone(r.Context())
  clone.RemoteAddr=net.JoinHostPort(client.String(),"0")
  next.ServeHTTP(w,clone)
 })
}
