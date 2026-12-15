package pages

import (
 "encoding/xml"
 "fmt"
 "net/http"
 "net/url"
 "strings"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
type sitemapEntry struct{Location string `xml:"loc"`}
type sitemapDocument struct{
 XMLName xml.Name `xml:"urlset"`
 Namespace string `xml:"xmlns,attr"`
 Entries []sitemapEntry `xml:"url"`
}
func (h Handler) robots(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Content-Type","text/plain; charset=utf-8")
 fmt.Fprintf(w,"User-agent: *\nDisallow: /admin/\nDisallow: /dashboard/\nDisallow: /login\nDisallow: /register\nDisallow: /auth/\nSitemap: %s/sitemap.xml\n",strings.TrimRight(h.PublicURL,"/"))
}
func(h Handler)sitemap(w http.ResponseWriter,r *http.Request){
 base:=strings.TrimRight(h.PublicURL,"/")
 d:=sitemapDocument{Namespace:"http://www.sitemaps.org/schemas/sitemap/0.9"}
 appendPath:=func(path string){d.Entries=append(d.Entries,sitemapEntry{base+path})}
 for _,p:=range []string{"/","/members","/projects","/blog","/events","/contact"}{appendPath(p)}
 queries:=[]struct{prefix,sql string}{
 {"/p/","SELECT slug FROM pages WHERE published=1 ORDER BY slug"},
 {"/members/","SELECT u.username FROM users u JOIN member_profiles p ON p.user_id=u.id WHERE p.visible=1 AND u.active=1 AND u.role IN ('member','admin') ORDER BY u.id DESC"},
 {"/projects/","SELECT CAST(id AS TEXT) FROM projects WHERE status='published' ORDER BY id DESC"},
 {"/blog/","SELECT CAST(id AS TEXT) FROM posts WHERE status='published' ORDER BY id DESC"},
 {"/events/","SELECT CAST(id AS TEXT) FROM events WHERE status IN ('published','completed') ORDER BY id DESC"},
 }
 for _,q:=range queries{
  rows,err:=h.DB.QueryContext(r.Context(),q.sql+" LIMIT 9900");if err!=nil{web.Error(w,err);return}
  for rows.Next(){var key string;if err=rows.Scan(&key);err!=nil{rows.Close();web.Error(w,err);return};appendPath(q.prefix+url.PathEscape(key))}
  err=rows.Err();rows.Close();if err!=nil{web.Error(w,err);return}
 }
 content,err:=xml.MarshalIndent(d,"","  ");if err!=nil{web.Error(w,err);return}
 w.Header().Set("Content-Type","application/xml; charset=utf-8");w.Write([]byte(xml.Header));w.Write(content)
}
