package media

import (
 "database/sql"
 "embed"
 "errors"
 "fmt"
 "io"
 "mime"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"

 "github.com/smae1993/kerman_dev_community/internal/platform/storage"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
//go:embed views/*.html
var views embed.FS
var libraryView=web.NewView(views,"views/library.html")
var pdfName=regexp.MustCompile("^[a-f0-9]{64}\\.pdf$")
type Handler struct{DB *sql.DB;Dir string}
type Asset struct{ID,OwnerID,Size int64;Filename,Original,MIME,Title,Visibility string}
type Data struct{Assets []Asset;Admin bool}
func(h Handler)Register(m *http.ServeMux){
 m.HandleFunc("GET /dashboard/media",web.Require(h.list))
 m.HandleFunc("POST /dashboard/media",web.Require(h.upload))
 m.HandleFunc("POST /dashboard/media/{id}/delete",web.Require(h.delete))
 m.HandleFunc("GET /admin/media",web.Permit("pages.manage",h.list))
 m.HandleFunc("POST /admin/media",web.Permit("pages.manage",h.upload))
 m.HandleFunc("POST /admin/media/{id}/visibility",web.Permit("pages.manage",h.visibility))
 m.HandleFunc("POST /admin/media/{id}/delete",web.Permit("pages.manage",h.delete))
 m.HandleFunc("GET /library/{id}/file",h.serve)
}
const fields="id,COALESCE(owner_id,0),size,filename,original_name,mime,title,visibility"
func scan(row interface{Scan(...any)error})(Asset,error){
 var a Asset;err:=row.Scan(&a.ID,&a.OwnerID,&a.Size,&a.Filename,&a.Original,&a.MIME,&a.Title,&a.Visibility);return a,err
}
func(h Handler)list(w http.ResponseWriter,r *http.Request){
 admin:=strings.HasPrefix(r.URL.Path,"/admin/");query:="SELECT "+fields+" FROM media_assets";var args []any
 if !admin{query+=" WHERE owner_id=?";args=append(args,web.User(r).ID)}
 rows,err:=h.DB.QueryContext(r.Context(),query+" ORDER BY id DESC LIMIT 200",args...);if err!=nil{web.Error(w,err);return};defer rows.Close()
 d:=Data{Admin:admin};for rows.Next(){a,e:=scan(rows);if e!=nil{web.Error(w,e);return};d.Assets=append(d.Assets,a)};if err=rows.Err();err!=nil{web.Error(w,err);return}
 panel:="member";if admin{panel="admin"};libraryView.Render(w,r,200,"کتابخانه رسانه",panel,d,"")
}
func(h Handler)upload(w http.ResponseWriter,r *http.Request){
 title:=strings.TrimSpace(r.PostForm.Get("title"));if !web.Text(title,250,true){http.Error(w,"عنوان لازم است",400);return}
 f,header,err:=r.FormFile("file");if err!=nil{http.Error(w,"فایل لازم است",400);return};defer f.Close()
 if header.Size<=0||header.Size>8<<20{http.Error(w,"حداکثر حجم ۸ مگابایت است",400);return}
 var prefix [512]byte;n,_:=io.ReadFull(f,prefix[:]);typ:=http.DetectContentType(prefix[:n]);if _,err=f.Seek(0,io.SeekStart);err!=nil{web.Error(w,err);return}
 var name string
 switch typ{
 case "image/jpeg","image/png":
  name,err=(storage.Images{Dir:h.Dir}).Save(f);typ="image/jpeg"
 case "application/pdf":
  if err=os.MkdirAll(h.Dir,0700);err!=nil{web.Error(w,err);return}
  name,err=web.Token();if err!=nil{web.Error(w,err);return};name+=".pdf"
  var out *os.File
  out,err=os.OpenFile(filepath.Join(h.Dir,name),os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600)
  if err==nil{_,err=io.Copy(out,io.LimitReader(f,8<<20));closeErr:=out.Close();if err==nil{err=closeErr}}
 default:http.Error(w,"تنها JPEG، PNG و PDF مجاز است",400);return
 }
 if err!=nil{if name!=""{_ = os.Remove(filepath.Join(h.Dir,name))};http.Error(w,"فایل معتبر نیست یا ذخیره نشد",400);return}
 path:=filepath.Join(h.Dir,name);stat,err:=os.Stat(path);if err!=nil{_ = os.Remove(path);web.Error(w,err);return}
 original:=filepath.Base(strings.ReplaceAll(header.Filename,"\\","/"));if !web.Text(original,255,true){original="file"}
 _,err=h.DB.ExecContext(r.Context(),"INSERT INTO media_assets(owner_id,filename,original_name,mime,size,title) VALUES(?,?,?,?,?,?)",web.User(r).ID,name,original,typ,stat.Size(),title)
 if err!=nil{_ = os.Remove(path);web.Error(w,err);return};web.Redirect(w,r,r.URL.Path)
}
func(h Handler)assetPath(a Asset)(string,error){
 if a.MIME=="image/jpeg"{return (storage.Images{Dir:h.Dir}).Path(a.Filename)}
 if a.MIME=="application/pdf"&&pdfName.MatchString(a.Filename){return filepath.Join(h.Dir,a.Filename),nil}
 return "",errors.New("invalid storage record")
}
func(h Handler)serve(w http.ResponseWriter,r *http.Request){
 a,err:=scan(h.DB.QueryRowContext(r.Context(),"SELECT "+fields+" FROM media_assets WHERE id=?",r.PathValue("id")))
 if errors.Is(err,sql.ErrNoRows){http.NotFound(w,r);return};if err!=nil{web.Error(w,err);return}
 u:=web.User(r);if a.Visibility!="public"&&(u.ID==0||(a.OwnerID!=u.ID&&!u.Can("pages.manage"))){http.NotFound(w,r);return}
 path,err:=h.assetPath(a);if err!=nil{http.NotFound(w,r);return}
 w.Header().Set("Content-Type",a.MIME);w.Header().Set("Cache-Control","no-store")
 if a.MIME=="application/pdf"{w.Header().Set("Content-Disposition",mime.FormatMediaType("attachment",map[string]string{"filename":fmt.Sprintf("document-%d.pdf",a.ID)}))}
 http.ServeFile(w,r,path)
}
func(h Handler)visibility(w http.ResponseWriter,r *http.Request){
 status:=r.PostForm.Get("visibility");if status!="public"&&status!="private"{http.Error(w,"وضعیت نامعتبر",400);return}
 tx,err:=h.DB.BeginTx(r.Context(),nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil{http.NotFound(w,r);return}
 if status=="private"{if _,err=tx.ExecContext(r.Context(),"UPDATE site_preferences SET logo_id=NULL WHERE logo_id=?",id);err!=nil{web.Error(w,err);return}}
 res,err:=tx.ExecContext(r.Context(),"UPDATE media_assets SET visibility=? WHERE id=?",status,id);if err!=nil{web.Error(w,err);return};n,_:=res.RowsAffected();if n!=1{http.NotFound(w,r);return}
 if _,err=tx.ExecContext(r.Context(),"INSERT INTO audit_logs(actor_id,action,target) VALUES(?,?,?)",web.User(r).ID,"media."+status,id);err==nil{err=tx.Commit()};if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/media")
}
func(h Handler)delete(w http.ResponseWriter,r *http.Request){
 admin:=strings.HasPrefix(r.URL.Path,"/admin/");q:="DELETE FROM media_assets WHERE id=?";args:=[]any{r.PathValue("id")}
 if !admin{q+=" AND owner_id=? AND visibility='private'";args=append(args,web.User(r).ID)}
 a,err:=scan(h.DB.QueryRowContext(r.Context(),q+" RETURNING "+fields,args...))
 if errors.Is(err,sql.ErrNoRows){http.NotFound(w,r);return};if err!=nil{web.Error(w,err);return}
 if path,e:=h.assetPath(a);e==nil{_ = os.Remove(path)}
 redirect:="/dashboard/media";if admin{redirect="/admin/media"};web.Redirect(w,r,redirect)
}
