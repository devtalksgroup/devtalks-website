package admin

import (
 "net/http"
 "os"
 "runtime"
 "time"

 "github.com/smae1993/kerman_dev_community/internal/platform/backup"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
var systemView=web.NewView(views,"views/system.html")
type SystemHandler struct{DBBackup *backup.Service}
type SystemData struct{Files []backup.File;Running bool;LastError,GoVersion,Interval string;DBSize int64;Retention int;Goroutines int;Memory uint64;Queued bool}
func(h SystemHandler)Register(m *http.ServeMux){
 m.HandleFunc("GET /admin/system",web.Admin(h.index))
 m.HandleFunc("POST /admin/system/backup",web.Admin(h.create))
 m.HandleFunc("GET /admin/system/backups/{name}",web.Admin(h.download))
 m.HandleFunc("POST /admin/system/backups/{name}/delete",web.Admin(h.delete))
}
func(h SystemHandler)index(w http.ResponseWriter,r *http.Request){
 s:=h.DBBackup;list,err:=s.List();if err!=nil{web.Error(w,err);return}
 running,last:=s.Status();var mem runtime.MemStats;runtime.ReadMemStats(&mem)
 d:=SystemData{Files:list,Running:running,LastError:last,GoVersion:runtime.Version(),Goroutines:runtime.NumGoroutine(),Memory:mem.Alloc,Interval:s.Interval.String(),Retention:s.Keep,Queued:r.URL.Query().Get("queued")=="1"}
 if err=s.DB.QueryRowContext(r.Context(),"SELECT page_count*page_size FROM pragma_page_count(),pragma_page_size()").Scan(&d.DBSize);err!=nil{web.Error(w,err);return}
 systemView.Render(w,r,200,"سلامت سیستم و پشتیبان","admin",d,"")
}
func(h SystemHandler)create(w http.ResponseWriter,r *http.Request){
 if !h.DBBackup.Request(){http.Error(w,"درخواست دیگری در صف است",409);return}
 _,err:=h.DBBackup.DB.ExecContext(r.Context(),"INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'backup.request','local')",web.User(r).ID);if err!=nil{web.Error(w,err);return}
 web.Redirect(w,r,"/admin/system?queued=1")
}
func(h SystemHandler)download(w http.ResponseWriter,r *http.Request){
 name:=r.PathValue("name");path,err:=h.DBBackup.Path(name);if err!=nil{http.NotFound(w,r);return}
 info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular(){http.NotFound(w,r);return}
 w.Header().Set("Content-Type","application/gzip");w.Header().Set("Content-Disposition","attachment; filename="+name);w.Header().Set("Cache-Control","no-store")
 _=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(10*time.Minute))
 http.ServeFile(w,r,path)
}
func(h SystemHandler)delete(w http.ResponseWriter,r *http.Request){
 if r.PostForm.Get("confirm")!="1"{http.Error(w,"حذف باید تأیید شود",400);return}
 if err:=h.DBBackup.Remove(r.PathValue("name"));err!=nil{http.NotFound(w,r);return}
 _,err:=h.DBBackup.DB.ExecContext(r.Context(),"INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'backup.delete',?)",web.User(r).ID,r.PathValue("name"));if err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/system")
}
