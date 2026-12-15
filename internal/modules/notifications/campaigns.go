package notifications

import (
 "context"
 "database/sql"
 "errors"
 "log/slog"
 "net/http"
 "strconv"
 "strings"
 "time"

 "github.com/smae1993/kerman_dev_community/internal/platform/mailer"
 "github.com/smae1993/kerman_dev_community/internal/platform/sms"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
var campaignsView=web.NewView(views,"views/campaigns.html")
type Campaign struct{ID int64;Channel,Title,Status string;Pending,Sent,Failed,Skipped int}
type CampaignData struct{SMSCount,EmailCount,ActiveCount int;SMSReady,EmailReady bool;Campaigns []Campaign}
type CampaignHandler struct{DB *sql.DB;SMS sms.Configured;Mail mailer.Configured}
func(h CampaignHandler)Register(m *http.ServeMux){
 m.HandleFunc("GET /admin/communications",web.Permit("settings.manage",h.index))
 m.HandleFunc("POST /admin/communications",web.Permit("settings.manage",h.create))
 m.HandleFunc("POST /admin/communications/{id}/cancel",web.Permit("settings.manage",h.cancel))
}
func(h CampaignHandler)index(w http.ResponseWriter,r *http.Request){
 d:=CampaignData{SMSReady:h.SMS.Ready(r.Context()),EmailReady:h.Mail.Ready(r.Context())}
 err:=h.DB.QueryRowContext(r.Context(),"SELECT (SELECT count(*) FROM users WHERE active=1 AND phone IS NOT NULL AND newsletter_sms=1),(SELECT count(*) FROM users WHERE active=1 AND email IS NOT NULL AND newsletter_email=1),(SELECT count(*) FROM users WHERE active=1)").Scan(&d.SMSCount,&d.EmailCount,&d.ActiveCount);if err!=nil{web.Error(w,err);return}
 rows,err:=h.DB.QueryContext(r.Context(),"SELECT c.id,c.channel,c.title,c.status,(SELECT count(*) FROM campaign_jobs j WHERE j.campaign_id=c.id AND j.status IN ('pending','processing')),(SELECT count(*) FROM campaign_jobs j WHERE j.campaign_id=c.id AND j.status='sent'),(SELECT count(*) FROM campaign_jobs j WHERE j.campaign_id=c.id AND j.status='failed'),(SELECT count(*) FROM campaign_jobs j WHERE j.campaign_id=c.id AND j.status='skipped') FROM campaigns c ORDER BY c.id DESC LIMIT 100");if err!=nil{web.Error(w,err);return};defer rows.Close()
 for rows.Next(){var c Campaign;if err=rows.Scan(&c.ID,&c.Channel,&c.Title,&c.Status,&c.Pending,&c.Sent,&c.Failed,&c.Skipped);err!=nil{web.Error(w,err);return};d.Campaigns=append(d.Campaigns,c)};if err=rows.Err();err!=nil{web.Error(w,err);return};campaignsView.Render(w,r,200,"ارتباطات گروهی","admin",d,"")
}
func(h CampaignHandler)create(w http.ResponseWriter,r *http.Request){
 f:=r.PostForm;channel:=f.Get("channel");title:=strings.TrimSpace(f.Get("title"));body:=strings.TrimSpace(f.Get("body"))
 if f.Get("confirm")!="1"||!web.Text(title,160,true)||strings.ContainsAny(title,"\r\n")||!web.Text(body,10000,true){http.Error(w,"تأیید ارسال و متن معتبر لازم است",400);return}
 where:="active=1"
 switch channel{
 case "sms":if !h.SMS.Ready(r.Context())||len(title)+len(body)>850{http.Error(w,"سرویس پیامک یا طول متن نامعتبر",409);return};where+=" AND newsletter_sms=1 AND phone IS NOT NULL"
 case "email":if !h.Mail.Ready(r.Context()){http.Error(w,"SMTP آماده نیست",409);return};where+=" AND newsletter_email=1 AND email IS NOT NULL"
 case "inapp":
 default:http.Error(w,"کانال نامعتبر",400);return
 }
 ctx:=r.Context();tx,err:=h.DB.BeginTx(ctx,nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 var count int
 if err=tx.QueryRowContext(ctx,"SELECT count(*) FROM users WHERE "+where).Scan(&count);err!=nil{web.Error(w,err);return};if count==0||count>10000{http.Error(w,"تعداد گیرنده خارج از محدوده ۱ تا ۱۰۰۰۰ است",409);return}
 var recent int;if err=tx.QueryRowContext(ctx,"SELECT count(*) FROM campaigns WHERE channel=? AND created_at>=unixepoch()-300 AND status!='cancelled'",channel).Scan(&recent);err!=nil{web.Error(w,err);return};if recent>0{http.Error(w,"بین ارسال‌های گروهی هر کانال پنج دقیقه فاصله لازم است",429);return}
 res,err:=tx.ExecContext(ctx,"INSERT INTO campaigns(actor_id,channel,title,body) VALUES(?,?,?,?)",web.User(r).ID,channel,title,body);if err!=nil{web.Error(w,err);return};id,err:=res.LastInsertId();if err!=nil{web.Error(w,err);return}
 if _,err=tx.ExecContext(ctx,"INSERT INTO campaign_jobs(campaign_id,user_id) SELECT ?,id FROM users WHERE "+where,id);err!=nil{web.Error(w,err);return}
 if _,err=tx.ExecContext(ctx,"INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'campaign.queue',?)",web.User(r).ID,id);err!=nil{web.Error(w,err);return};if err=tx.Commit();err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/communications")
}
func(h CampaignHandler)cancel(w http.ResponseWriter,r *http.Request){
 id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil{http.NotFound(w,r);return}
 tx,err:=h.DB.BeginTx(r.Context(),nil);if err!=nil{web.Error(w,err);return};defer tx.Rollback()
 if _,err=tx.ExecContext(r.Context(),"UPDATE campaigns SET status='cancelled' WHERE id=? AND status='queued'",id);err!=nil{web.Error(w,err);return}
 if _,err=tx.ExecContext(r.Context(),"UPDATE campaign_jobs SET status='skipped' WHERE campaign_id=? AND status='pending'",id);err!=nil{web.Error(w,err);return};if err=tx.Commit();err!=nil{web.Error(w,err);return};web.Redirect(w,r,"/admin/communications")
}
type CampaignWorker struct{DB *sql.DB;SMS sms.Provider;Mail mailer.Sender}
type campaignJob struct{ID,CampaignID,UserID int64;Attempts int;Channel,Title,Body,Target string}
func(w CampaignWorker)Run(ctx context.Context){
 ticker:=time.NewTicker(5*time.Second);defer ticker.Stop()
 for{select{case <-ctx.Done():return;case <-ticker.C:
  for i:=0;i<5;i++{processed,err:=w.process(ctx);if err!=nil{if ctx.Err()==nil{slog.Error("campaign delivery","error",err)};break};if !processed{break}}
 }}
}
func(w CampaignWorker)process(ctx context.Context)(bool,error){
 now:=time.Now().Unix()
 if _,err:=w.DB.ExecContext(ctx,"UPDATE campaign_jobs SET status='failed' WHERE status='processing' AND lease_until<=? AND attempts>=3",now);err!=nil{return false,err}
 if _,err:=w.DB.ExecContext(ctx,"UPDATE campaign_jobs SET status='skipped' WHERE status='processing' AND lease_until<=? AND campaign_id IN (SELECT id FROM campaigns WHERE status='cancelled')",now);err!=nil{return false,err}
 if _,err:=w.DB.ExecContext(ctx,"UPDATE campaigns SET status='finished' WHERE status='queued' AND NOT EXISTS(SELECT 1 FROM campaign_jobs WHERE campaign_id=campaigns.id AND status IN ('pending','processing'))");err!=nil{return false,err}
 var j campaignJob
 err:=w.DB.QueryRowContext(ctx,"UPDATE campaign_jobs SET status='processing',attempts=attempts+1,lease_until=? WHERE id=(SELECT j.id FROM campaign_jobs j JOIN campaigns c ON c.id=j.campaign_id WHERE c.status='queued' AND j.attempts<3 AND ((j.status='pending' AND j.next_attempt<=?) OR (j.status='processing' AND j.lease_until<=?)) ORDER BY j.id LIMIT 1) RETURNING id,campaign_id,user_id,attempts",now+90,now,now).Scan(&j.ID,&j.CampaignID,&j.UserID,&j.Attempts)
 if errors.Is(err,sql.ErrNoRows){return false,nil};if err!=nil{return false,err}
 err=w.DB.QueryRowContext(ctx,"SELECT c.channel,c.title,c.body,CASE c.channel WHEN 'sms' THEN COALESCE(u.phone,'') WHEN 'email' THEN COALESCE(u.email,'') ELSE '' END FROM campaigns c JOIN users u ON u.id=? WHERE c.id=? AND c.status='queued' AND u.active=1 AND (c.channel='inapp' OR (c.channel='sms' AND u.newsletter_sms=1 AND u.phone IS NOT NULL) OR (c.channel='email' AND u.newsletter_email=1 AND u.email IS NOT NULL))",j.UserID,j.CampaignID).Scan(&j.Channel,&j.Title,&j.Body,&j.Target)
 if errors.Is(err,sql.ErrNoRows){_,err=w.DB.ExecContext(ctx,"UPDATE campaign_jobs SET status='skipped',lease_until=0 WHERE id=?",j.ID);return true,err};if err!=nil{return true,err}
 if j.Channel=="inapp"{
  tx,e:=w.DB.BeginTx(ctx,nil);if e!=nil{return true,e};defer tx.Rollback()
  if e=Add(ctx,tx,j.UserID,j.Title,j.Body,"");e!=nil{return true,e}
  if _,e=tx.ExecContext(ctx,"UPDATE campaign_jobs SET status='sent',lease_until=0 WHERE id=?",j.ID);e!=nil{return true,e};return true,tx.Commit()
 }
 sendCtx,cancel:=context.WithTimeout(ctx,15*time.Second);defer cancel()
 switch j.Channel{
 case "sms":if w.SMS==nil{err=errors.New("SMS unavailable")}else{err=w.SMS.Send(sendCtx,sms.Message{To:j.Target,Body:j.Title+"\n"+j.Body+"\nلغو: تنظیمات حساب انجمن"})}
 case "email":if w.Mail==nil{err=errors.New("SMTP unavailable")}else{err=w.Mail.Send(sendCtx,mailer.Message{To:j.Target,Subject:j.Title,Body:j.Body+"\n\nبرای لغو خبرنامه به تنظیمات ارتباطات حساب خود مراجعه کنید."})}
 }
 status:="sent";if err!=nil{status="pending";if j.Attempts>=3{status="failed"}}
 _,err=w.DB.ExecContext(ctx,"UPDATE campaign_jobs SET status=CASE WHEN ?='pending' AND EXISTS(SELECT 1 FROM campaigns WHERE id=? AND status='cancelled') THEN 'skipped' ELSE ? END,lease_until=0,next_attempt=? WHERE id=?",status,j.CampaignID,status,time.Now().Add(time.Duration(j.Attempts)*time.Minute).Unix(),j.ID);return true,err
}
