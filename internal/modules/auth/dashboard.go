package auth

import (
 "net/http"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
type DashboardData struct {
 Projects, Articles, Registrations, Unread int
 GitHubReady,GitHubLinked bool
 Role string
}
func (h Handler) dashboard(w http.ResponseWriter,r *http.Request){
 uid:=web.User(r).ID
 d:=DashboardData{GitHubReady:h.GitHub.Ready(),Role:web.User(r).Role}
 err:=h.Service.DB.QueryRowContext(r.Context(),`SELECT
 (SELECT count(*) FROM projects WHERE owner_id=?),
 (SELECT count(*) FROM posts WHERE owner_id=?),
 (SELECT count(*) FROM event_registrations WHERE user_id=? AND status IN ('registered','attended')),
 (SELECT count(*) FROM notifications WHERE user_id=? AND read_at IS NULL),
 EXISTS(SELECT 1 FROM oauth_accounts WHERE user_id=? AND provider='github')`,uid,uid,uid,uid,uid).Scan(&d.Projects,&d.Articles,&d.Registrations,&d.Unread,&d.GitHubLinked)
 if err!=nil{web.Error(w,err);return}
 dashboardView.Render(w,r,200,"داشبورد","member",d,"")
}
