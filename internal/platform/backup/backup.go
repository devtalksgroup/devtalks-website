package backup

import (
 "archive/tar"
 "compress/gzip"
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "io/fs"
 "log/slog"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strings"
 "sync"
 "time"
)
var namePattern=regexp.MustCompile("^community-[0-9]{8}T[0-9]{15}Z\\.tar\\.gz$")
type File struct{Name,Time string;Size int64;Modified time.Time}
type Service struct{DB *sql.DB;DataDir string;Interval time.Duration;Keep int;gate sync.RWMutex;mu sync.Mutex;running bool;lastError string;request chan struct{}}
func New(db *sql.DB,dir string,interval time.Duration,keep int)*Service{
 if keep<1{keep=7};return &Service{DB:db,DataDir:dir,Interval:interval,Keep:keep,request:make(chan struct{},1)}
}
func(s *Service)Dir()string{return filepath.Join(s.DataDir,"backups")}
func(s *Service)Path(name string)(string,error){if !namePattern.MatchString(name){return "",errors.New("invalid backup name")};return filepath.Join(s.Dir(),name),nil}
// Prevent filesystem mutations during snapshot creation. Background database jobs may
// continue: VACUUM INTO creates a consistent SQLite snapshot independently of them.
func(s *Service)Middleware(next http.Handler)http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method!="GET"&&r.Method!="HEAD"&&r.Method!="OPTIONS"{
   s.gate.RLock();defer s.gate.RUnlock()
  };next.ServeHTTP(w,r)
 })
}
func(s *Service)Request()bool{select{case s.request<-struct{}{}:return true;default:return false}}
func(s *Service)Status()(bool,string){s.mu.Lock();defer s.mu.Unlock();return s.running,s.lastError}
func(s *Service)List()([]File,error){
 entries,err:=os.ReadDir(s.Dir());if errors.Is(err,os.ErrNotExist){return nil,nil};if err!=nil{return nil,err}
 var list []File
 for _,e:=range entries{
  if !namePattern.MatchString(e.Name())||e.Type()&os.ModeSymlink!=0||e.IsDir(){continue}
  info,err:=e.Info();if err!=nil{return nil,err};if !info.Mode().IsRegular(){continue}
  list=append(list,File{Name:e.Name(),Size:info.Size(),Modified:info.ModTime(),Time:info.ModTime().UTC().Format(time.RFC3339)})
 }
 sort.Slice(list,func(i,j int)bool{return list[i].Name>list[j].Name});return list,nil
}
func(s *Service)Remove(name string)error{
 p,err:=s.Path(name);if err!=nil{return err};return os.Remove(p)
}
func(s *Service)Run(ctx context.Context){
 ticker:=time.NewTicker(time.Minute);defer ticker.Stop()
 due:=func(){
  if s.Interval<=0{return}
  list,err:=s.List();if err!=nil{slog.Error("backup listing","error",err);return}
  if len(list)==0||time.Since(list[0].Modified)>=s.Interval{s.execute(ctx)}
 }
 due()
 for{select{case <-ctx.Done():return;case <-s.request:s.execute(ctx);case <-ticker.C:due()}}
}
func(s *Service)execute(ctx context.Context){
 s.mu.Lock();if s.running{s.mu.Unlock();return};s.running=true;s.lastError="";s.mu.Unlock()
 err:=s.create(ctx)
 s.mu.Lock();s.running=false;if err!=nil{s.lastError="پشتیبان‌گیری ناموفق بود؛ گزارش سرور را بررسی کنید."};s.mu.Unlock()
 if err!=nil&&ctx.Err()==nil{slog.Error("backup failed","error",err)}
}
func(s *Service)create(ctx context.Context)error{
 if err:=os.MkdirAll(s.Dir(),0700);err!=nil{return err}
 tmp,err:=os.MkdirTemp(s.Dir(),".snapshot-");if err!=nil{return err};defer os.RemoveAll(tmp)
 s.gate.Lock();defer s.gate.Unlock()
 if err=ctx.Err();err!=nil{return err}
 snapshot:=filepath.Join(tmp,"community.db")
 if _,err=s.DB.ExecContext(ctx,"VACUUM INTO ?",snapshot);err!=nil{return fmt.Errorf("sqlite snapshot: %w",err)}
 stamp:=strings.ReplaceAll(time.Now().UTC().Format("20060102T150405.000000000Z"),".","")
 name:="community-"+stamp+".tar.gz"
 if !namePattern.MatchString(name){return errors.New("invalid generated archive name")}
 target:=filepath.Join(s.Dir(),name);part:=filepath.Join(tmp,"backup.partial")
 out,err:=os.OpenFile(part,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if err!=nil{return err}
 gz:=gzip.NewWriter(out);tw:=tar.NewWriter(gz)
 closeAll:=func()error{a:=tw.Close();b:=gz.Close();c:=out.Sync();d:=out.Close();return errors.Join(a,b,c,d)}
 write:=func(path,archive string,info fs.FileInfo)error{
  if err:=ctx.Err();err!=nil{return err};if !info.Mode().IsRegular(){return errors.New("non-regular file in backup")}
  hdr,err:=tar.FileInfoHeader(info,"");if err!=nil{return err};hdr.Name=archive;hdr.Mode=0600
  if err=tw.WriteHeader(hdr);err!=nil{return err}
  f,err:=os.Open(path);if err!=nil{return err};defer f.Close();_,err=io.CopyN(tw,f,info.Size());return err
 }
 info,err:=os.Stat(snapshot);if err==nil{err=write(snapshot,"community.db",info)}
 for _,dir:=range []string{"avatars","media","library"}{
  if err!=nil{break}
  source:=filepath.Join(s.DataDir,dir)
  if _,e:=os.Stat(source);errors.Is(e,os.ErrNotExist){continue}else if e!=nil{err=e;break}
  err=filepath.WalkDir(source,func(p string,d fs.DirEntry,e error)error{
   if e!=nil{return e};if d.IsDir(){return nil};if d.Type()&os.ModeSymlink!=0{return errors.New("symlink in data directory")}
   i,e:=d.Info();if e!=nil{return e};rel,e:=filepath.Rel(s.DataDir,p);if e!=nil{return e};return write(p,filepath.ToSlash(rel),i)
  })
 }
 if err==nil{
  data,_:=json.MarshalIndent(map[string]any{"format":1,"created_at":time.Now().UTC().Format(time.RFC3339),"database":"community.db","directories":[]string{"avatars","media","library"},"secret_key_included":false},"","  ")
  err=tw.WriteHeader(&tar.Header{Name:"manifest.json",Mode:0600,Size:int64(len(data)),ModTime:time.Now()});if err==nil{_,err=tw.Write(data)}
 }
 closeErr:=closeAll();if err!=nil{return err};if closeErr!=nil{return closeErr}
 if err=os.Rename(part,target);err!=nil{return err}
 list,err:=s.List();if err!=nil{return err}
 for _,f:=range list[safeKeep(s.Keep,len(list)):]{if err=s.Remove(f.Name);err!=nil{return err}}
 return nil
}
func safeKeep(keep,n int)int{if keep>n{return n};return keep}
