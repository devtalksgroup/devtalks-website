package app

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"net/http"
	"path/filepath"

	"github.com/smae1993/kerman_dev_community/content"
	"github.com/smae1993/kerman_dev_community/internal/config"
	"github.com/smae1993/kerman_dev_community/internal/modules/admin"
	"github.com/smae1993/kerman_dev_community/internal/modules/auth"
	"github.com/smae1993/kerman_dev_community/internal/modules/blog"
	"github.com/smae1993/kerman_dev_community/internal/modules/events"
	"github.com/smae1993/kerman_dev_community/internal/modules/members"
	"github.com/smae1993/kerman_dev_community/internal/modules/media"
	"github.com/smae1993/kerman_dev_community/internal/modules/notifications"
	"github.com/smae1993/kerman_dev_community/internal/modules/pages"
	"github.com/smae1993/kerman_dev_community/internal/modules/projects"
	"github.com/smae1993/kerman_dev_community/internal/modules/settings"
	"github.com/smae1993/kerman_dev_community/internal/platform/sms"
	"github.com/smae1993/kerman_dev_community/internal/platform/mailer"
	"github.com/smae1993/kerman_dev_community/internal/platform/backup"
	"github.com/smae1993/kerman_dev_community/internal/platform/storage"
	"github.com/smae1993/kerman_dev_community/internal/platform/web"
	assets "github.com/smae1993/kerman_dev_community/web"
)

func New(ctx context.Context,c config.Config,db *sql.DB)(http.Handler,error){return NewWithBackup(ctx,c,db,backup.New(db,c.DataDir,c.BackupInterval,c.BackupKeep))}
func NewWithBackup(ctx context.Context, c config.Config, db *sql.DB,b *backup.Service) (http.Handler, error) {
	trusted,err:=web.ParseTrustedProxies(c.TrustedProxies)
	if err!=nil{return nil,err}
	m := http.NewServeMux()
	mailSender:=mailer.Configured{DB:db,Secret:c.SecretKey,Address:c.SMTPAddress,Mode:c.SMTPMode}
	a := auth.Handler{Service: auth.Service{DB: db}, Secure: c.SecureCookie, RequireAdminMFA:c.RequireAdminMFA, Secret: c.SecretKey, Mail:mailSender, SMS: sms.Configured{DB: db, Secret: c.SecretKey}, GitHub: auth.GitHub{ClientID: c.GitHubClientID, ClientSecret: c.GitHubClientSecret, CallbackURL: c.GitHubCallbackURL}}
	if err := a.Service.Bootstrap(ctx, c.AdminUsername, c.AdminPassword); err != nil {
		return nil, err
	}
	a.Register(m)
	directory, err := members.Load(content.FS)
	if err != nil {
		return nil, fmt.Errorf("load member profiles: %w", err)
	}
	p:=pages.Handler{DB:db,PublicURL:c.PublicURL,Members:directory.Usernames()}
	p.Register(m)
	media.Handler{DB:db,Dir:filepath.Join(c.DataDir,"library")}.Register(m)
	admin.Handler{DB: db}.Register(m)
	admin.SystemHandler{DBBackup:b}.Register(m)
	members.Handler{DB: db, Images: storage.Images{Dir: filepath.Join(c.DataDir, "avatars")}, Members: directory}.Register(m)
	projects.Handler{DB: db}.Register(m)
	blog.Handler{DB: db, PublicURL: c.PublicURL}.Register(m)
	notifications.Handler{DB: db}.Register(m)
	notifications.CampaignHandler{DB:db,SMS:sms.Configured{DB:db,Secret:c.SecretKey},Mail:mailSender}.Register(m)
	events.Handler{Service: events.Service{DB: db}, Images: storage.Images{Dir: filepath.Join(c.DataDir, "media")}}.Register(m)
	settings.Handler{DB: db, Secret: c.SecretKey,DataDir:c.DataDir,SMTPAddress:c.SMTPAddress,SMTPMode:c.SMTPMode}.Register(m)
	static, err := fs.Sub(assets.FS, "static")
	if err != nil {
		return nil, err
	}
	m.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			http.Error(w, "unavailable", 503)
			return
		}
		w.Write([]byte("ok"))
	})
	return web.ClientIP(trusted,web.Security(c.SecureCookie, a.Middleware(p.SiteMiddleware(b.Middleware(m))))), nil
}
