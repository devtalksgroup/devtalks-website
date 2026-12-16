package notifications

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/platform/sms"
)

func QueueEvent(ctx context.Context, db *sql.DB, eventID, actor int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, "INSERT INTO notification_jobs(event_id,user_id,kind) SELECT e.id,r.user_id,'event-reminder' FROM events e JOIN event_registrations r ON r.event_id=e.id JOIN users u ON u.id=r.user_id WHERE e.id=? AND e.status='published' AND e.starts_at>unixepoch() AND r.status='registered' AND r.sms_opt_in=1 AND u.active=1 AND u.phone IS NOT NULL ON CONFLICT(event_id,user_id,kind) DO NOTHING", eventID)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'event.reminder.queue',?)", actor, eventID); err != nil {
		return err
	}
	return tx.Commit()
}

type Worker struct {
	DB     *sql.DB
	Sender sms.Provider
}
type job struct {
	ID, EventID, UserID int64
	Attempts            int
}

func (w Worker) Run(ctx context.Context) {
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			for i := 0; i < 5; i++ {
				processed, err := w.ProcessOne(ctx)
				if err != nil {
					if ctx.Err() == nil {
						slog.Error("notification job failed", "error", err)
					}
					break
				}
				if !processed {
					break
				}
			}
		}
	}
}
func (w Worker) ProcessOne(ctx context.Context) (bool, error) {
	now := time.Now().Unix()
	if _, err := w.DB.ExecContext(ctx, "UPDATE notification_jobs SET status='failed',last_error='delivery outcome unknown' WHERE status='processing' AND lease_until<=? AND attempts>=3", now); err != nil {
		return false, err
	}
	var j job
	err := w.DB.QueryRowContext(ctx, "UPDATE notification_jobs SET status='processing',attempts=attempts+1,lease_until=? WHERE id=(SELECT id FROM notification_jobs WHERE attempts<3 AND ((status='pending' AND next_attempt<=?) OR (status='processing' AND lease_until<=?)) ORDER BY id LIMIT 1) RETURNING id,event_id,user_id,attempts", now+90, now, now).Scan(&j.ID, &j.EventID, &j.UserID, &j.Attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var phone, title string
	err = w.DB.QueryRowContext(ctx, "SELECT u.phone,e.title FROM events e JOIN event_registrations r ON r.event_id=e.id JOIN users u ON u.id=r.user_id WHERE e.id=? AND u.id=? AND e.status='published' AND e.starts_at>unixepoch() AND r.status='registered' AND r.sms_opt_in=1 AND u.active=1 AND u.phone IS NOT NULL", j.EventID, j.UserID).Scan(&phone, &title)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = w.DB.ExecContext(ctx, "UPDATE notification_jobs SET status='skipped',last_error='no longer eligible',lease_until=0 WHERE id=?", j.ID)
		return true, err
	}
	if err != nil {
		return true, err
	}
	sendCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if w.Sender == nil {
		err = errors.New("sender unavailable")
	} else {
		err = w.Sender.Send(sendCtx, sms.Message{To: phone, Body: "یادآوری انجمن برنامه‌نویسان کرمان: " + title + "؛ جزئیات زمان و مکان را در پنل کاربری مشاهده کنید."})
	}
	status, last := "sent", ""
	if err != nil {
		status = "pending"
		last = "provider unavailable or rejected"
		if j.Attempts >= 3 {
			status = "failed"
		}
	}
	_, err = w.DB.ExecContext(ctx, "UPDATE notification_jobs SET status=?,last_error=?,next_attempt=?,lease_until=0 WHERE id=? AND status='processing'", status, last, time.Now().Add(time.Duration(j.Attempts)*time.Minute).Unix(), j.ID)
	return true, err
}
