package pages

import (
 "database/sql"
 "errors"
 "net/http"
 "net/mail"
 "net/url"
 "regexp"
 "strconv"
 "strings"

 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
var appearanceView=web.NewView(views,"views/appearance.html")
var hexColor=regexp.MustCompile("^#[a-fA-F0-9]{6}$")
type LogoChoice struct{ID int64;Title string}
type AppearanceData struct{Site web.Site;LogoID int64;Menus []web.MenuItem;Images []LogoChoice}
func(h Handler)registerAppearance(m *http.ServeMux){
 m.HandleFunc("GET /admin/appearance",web.Permit("pages.manage",h.appearance))
 m.HandleFunc("POST /admin/appearance",web.Permit("pages.manage",h.saveAppearance))
}
func(h Handler)loadAppearance(r *http.Request,admin bool)(AppearanceData,error){
 d:=AppearanceData{Site:web.DefaultSite()};ctx:=r.Context()
 err:=h.DB.QueryRowContext(ctx,"SELECT name,tagline,description,accent,COALESCE(logo_id,0),hero_title,hero_body,contact_email FROM site_preferences WHERE id=1").Scan(&d.Site.Name,&d.Site.Tagline,&d.Site.Description,&d.Site.Accent,&d.LogoID,&d.Site.HeroTitle,&d.Site.HeroBody,&d.Site.ContactEmail)
 if err!=nil{return d,err}
 if d.LogoID>0{d.Site.Logo="/library/"+strconv.FormatInt(d.LogoID,10)+"/file"}
 d.Site.Header=nil;d.Site.Footer=nil
 rows,err:=h.DB.QueryContext(ctx,"SELECT id,placement,label,url,position,enabled FROM site_menu_items ORDER BY position,id");if err!=nil{return d,err}
 for rows.Next(){var m web.MenuItem;if err=rows.Scan(&m.ID,&m.Placement,&m.Label,&m.URL,&m.Position,&m.Enabled);err!=nil{rows.Close();return d,err};if admin{d.Menus=append(d.Menus,m)};if m.Enabled==1{if m.Placement=="header"{d.Site.Header=append(d.Site.Header,m)}else{d.Site.Footer=append(d.Site.Footer,m)}}};err=rows.Err();rows.Close();if err!=nil{return d,err}
 if admin{
  rows,err=h.DB.QueryContext(ctx,"SELECT id,title FROM media_assets WHERE visibility='public' AND mime='image/jpeg' ORDER BY id DESC LIMIT 200");if err!=nil{return d,err};defer rows.Close()
  for rows.Next(){var i LogoChoice;if err=rows.Scan(&i.ID,&i.Title);err!=nil{return d,err};d.Images=append(d.Images,i)};if err=rows.Err();err!=nil{return d,err}
 }
 return d,nil
}
func(h Handler)SiteMiddleware(next http.Handler)http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  p:=r.URL.Path
  if strings.HasPrefix(p,"/static/")||strings.HasPrefix(p,"/media/")||strings.HasPrefix(p,"/avatars/")||strings.HasPrefix(p,"/library/")||p=="/healthz"{next.ServeHTTP(w,r);return}
  d,err:=h.loadAppearance(r,false);if err!=nil{web.Error(w,err);return};next.ServeHTTP(w,web.WithSite(r,d.Site))
 })
}
func(h Handler)appearance(w http.ResponseWriter,r *http.Request){
 d,err:=h.loadAppearance(r,true);if err!=nil{web.Error(w,err);return};appearanceView.Render(w,r,200,"ظاهر و منوها","admin",d,"")
}
func menuURL(raw string)bool{
 if strings.HasPrefix(raw,"/")&&!strings.HasPrefix(raw,"//")&&!strings.Contains(raw,"\\"){
  u,err:=url.ParseRequestURI(raw);return err==nil&&u.Host==""&&u.Scheme==""
 }
 return raw!=""&&web.ValidURL(raw)
}
func(h Handler)saveAppearance(w http.ResponseWriter,r *http.Request){
 f:=r.PostForm;ctx:=r.Context();db:=h.DB;action:=f.Get("action")
 var err error
 switch action{
 case "site":
  name:=strings.TrimSpace(f.Get("name"));tagline:=strings.TrimSpace(f.Get("tagline"));desc:=strings.TrimSpace(f.Get("description"));accent:=f.Get("accent");hero:=strings.TrimSpace(f.Get("hero_title"));body:=strings.TrimSpace(f.Get("hero_body"));email:=strings.TrimSpace(f.Get("email"))
  if !web.Text(name,100,true)||!web.Text(tagline,250,true)||!web.Text(desc,500,true)||!hexColor.MatchString(accent)||!web.Text(hero,250,true)||!web.Text(body,1000,true){http.Error(w,"تنظیمات نامعتبر",400);return}
  if email!=""{a,e:=mail.ParseAddress(email);if e!=nil||a.Address!=email||len(email)>254{http.Error(w,"ایمیل نامعتبر",400);return}}
  var logo any;id,_:=strconv.ParseInt(f.Get("logo"),10,64)
  if id>0{var found int;err=db.QueryRowContext(ctx,"SELECT 1 FROM media_assets WHERE id=? AND mime='image/jpeg' AND visibility='public'",id).Scan(&found);if errors.Is(err,sql.ErrNoRows){http.Error(w,"لوگو نامعتبر",400);return};if err!=nil{web.Error(w,err);return};logo=id}
  _,err=db.ExecContext(ctx,"UPDATE site_preferences SET name=?,tagline=?,description=?,accent=?,logo_id=?,hero_title=?,hero_body=?,contact_email=? WHERE id=1",name,tagline,desc,accent,logo,hero,body,email)
 case "menu":
  label:=strings.TrimSpace(f.Get("label"));link:=strings.TrimSpace(f.Get("url"));place:=f.Get("placement");pos,e:=strconv.Atoi(f.Get("position"));id,_:=strconv.ParseInt(f.Get("id"),10,64);enabled:=0;if f.Get("enabled")=="1"{enabled=1}
  if !web.Text(label,100,true)||!menuURL(link)||len(link)>2048||(place!="header"&&place!="footer")||e!=nil||pos<0||pos>10000{http.Error(w,"منو نامعتبر",400);return}
  if id>0{_,err=db.ExecContext(ctx,"UPDATE site_menu_items SET label=?,url=?,placement=?,position=?,enabled=? WHERE id=?",label,link,place,pos,enabled,id)}else{_,err=db.ExecContext(ctx,"INSERT INTO site_menu_items(label,url,placement,position,enabled) VALUES(?,?,?,?,?)",label,link,place,pos,enabled)}
 case "delete":
  _,err=db.ExecContext(ctx,"DELETE FROM site_menu_items WHERE id=?",f.Get("id"))
 default:http.Error(w,"عملیات نامعتبر",400);return
 }
 if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/appearance")
}
