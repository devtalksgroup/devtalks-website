package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/app"
	"github.com/smae1993/kerman_dev_community/internal/config"
	"github.com/smae1993/kerman_dev_community/internal/database"
	"github.com/smae1993/kerman_dev_community/internal/modules/auth"
	"github.com/smae1993/kerman_dev_community/internal/modules/blog"
	"github.com/smae1993/kerman_dev_community/internal/modules/notifications"
	"github.com/smae1993/kerman_dev_community/internal/platform/sms"
	"github.com/smae1993/kerman_dev_community/internal/platform/mailer"
	"github.com/smae1993/kerman_dev_community/internal/platform/backup"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	c, err := config.Load()
	if err != nil {
		return err
	}
	db, err := database.Open(ctx, c.DataDir)
	if err != nil {
		return err
	}
	defer db.Close()
	backups:=backup.New(db,c.DataDir,c.BackupInterval,c.BackupKeep)
	handler, err := app.NewWithBackup(ctx, c, db,backups)
	if err != nil {
		return err
	}
	workerCtx, cancelWorker := context.WithCancel(ctx)
	backupDone:=make(chan struct{})
	go func(){defer close(backupDone);backups.Run(workerCtx)}()
	defer func(){cancelWorker();<-backupDone}()
	campaignDone:=make(chan struct{})
	go func(){defer close(campaignDone);(notifications.CampaignWorker{DB:db,SMS:sms.Configured{DB:db,Secret:c.SecretKey},Mail:mailer.Configured{DB:db,Secret:c.SecretKey,Address:c.SMTPAddress,Mode:c.SMTPMode}}).Run(workerCtx)}()
	defer func(){cancelWorker();<-campaignDone}()
	publisherDone:=make(chan struct{})
	go func(){defer close(publisherDone);blog.RunPublisher(workerCtx,db)}()
	defer func(){cancelWorker();<-publisherDone}()
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		(notifications.Worker{DB: db, Sender: sms.Configured{DB: db, Secret: c.SecretKey}}).Run(workerCtx)
	}()
	defer func() { cancelWorker(); <-workerDone }()
	server := &http.Server{Addr: c.Addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := (auth.Service{DB: db}).Cleanup(ctx); err != nil {
					slog.Error("session cleanup", "error", err)
				}
			}
		}
	}()
	errCh := make(chan error, 1)
	go func() { slog.Info("listening", "addr", c.Addr, "data", c.DataDir); errCh <- server.ListenAndServe() }()
	select {
	case err = <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
