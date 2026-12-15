package events

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/smae1993/kerman_dev_community/internal/modules/notifications"
	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

func eventLink(id int64) string { return "/events/" + strconv.FormatInt(id, 10) }
func (s Service) Waitlist(ctx context.Context, eventID, userID int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var allowed int
	err = tx.QueryRowContext(ctx, "SELECT count(*) FROM events WHERE id=? AND status='published' AND starts_at>unixepoch() AND registration_until>unixepoch()", eventID).Scan(&allowed)
	if err != nil {
		return err
	}
	if allowed != 1 {
		return ErrClosed
	}
	var enrolled int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM event_registrations WHERE event_id=? AND user_id=? AND status IN ('registered','attended')", eventID, userID).Scan(&enrolled); err != nil {
		return err
	}
	if enrolled == 1 {
		return tx.Commit()
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO event_waitlist(event_id,user_id) VALUES(?,?) ON CONFLICT(event_id,user_id) DO NOTHING", eventID, userID); err != nil {
		return err
	}
	if err = promote(ctx, tx, eventID); err != nil {
		return err
	}
	return tx.Commit()
}
func promote(ctx context.Context, tx *sql.Tx, eventID int64) error {
	var available int
	err := tx.QueryRowContext(ctx, "SELECT capacity-(SELECT count(*) FROM event_registrations WHERE event_id=e.id AND status IN ('registered','attended')) FROM events e WHERE e.id=? AND e.status='published' AND starts_at>unixepoch() AND registration_until>unixepoch()", eventID).Scan(&available)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	for available > 0 {
		var uid int64
		err = tx.QueryRowContext(ctx, "SELECT w.user_id FROM event_waitlist w JOIN users u ON u.id=w.user_id WHERE w.event_id=? AND u.active=1 AND NOT EXISTS(SELECT 1 FROM event_registrations r WHERE r.event_id=w.event_id AND r.user_id=w.user_id AND r.status IN ('registered','attended')) ORDER BY w.created_at,w.user_id LIMIT 1", eventID).Scan(&uid)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO event_registrations(event_id,user_id,status) VALUES(?,?,'registered') ON CONFLICT(event_id,user_id) DO UPDATE SET status='registered',sms_opt_in=0,updated_at=unixepoch()", eventID, uid)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM event_waitlist WHERE event_id=? AND user_id=?", eventID, uid); err != nil {
			return err
		}
		if err = notifications.Add(ctx, tx, uid, "ظرفیت رویداد برای شما آزاد شد", "ثبت‌نام شما از فهرست انتظار تأیید شد.", eventLink(eventID)); err != nil {
			return err
		}
		available--
	}
	return nil
}
func (h Handler) waitlist(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	err = h.Service.Waitlist(r.Context(), id, web.User(r).ID)
	if errors.Is(err, ErrClosed) {
		http.Error(w, err.Error(), 409)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, eventLink(id))
}
func (h Handler) leaveWaitlist(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	_, err = h.Service.DB.ExecContext(r.Context(), "DELETE FROM event_waitlist WHERE event_id=? AND user_id=?", id, web.User(r).ID)
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, eventLink(id))
}
