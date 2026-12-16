package events

import (
	"context"
	"database/sql"
	"errors"
	"github.com/smae1993/kerman_dev_community/internal/modules/notifications"
	"strconv"
	"time"
)

var (
	ErrClosed   = errors.New("ثبت‌نام این رویداد بسته است")
	ErrFull     = errors.New("ظرفیت رویداد تکمیل شده است")
	ErrCapacity = errors.New("ظرفیت نمی‌تواند کمتر از تعداد ثبت‌نام‌ها باشد")
)

type Service struct{ DB *sql.DB }
type Event struct {
	ID                                  int64
	Title, Summary, Body, Venue, Status string
	StartsAt, EndsAt, RegistrationUntil int64
	Capacity, Registered                int
}

func (s Service) Register(ctx context.Context, eventID, userID int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var e Event
	err = tx.QueryRowContext(ctx, "SELECT starts_at,registration_until,capacity,status FROM events WHERE id=?", eventID).Scan(&e.StartsAt, &e.RegistrationUntil, &e.Capacity, &e.Status)
	if err != nil {
		return err
	}
	var current string
	err = tx.QueryRowContext(ctx, "SELECT status FROM event_registrations WHERE event_id=? AND user_id=?", eventID, userID).Scan(&current)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if current == "registered" || current == "attended" {
		return tx.Commit()
	}
	now := time.Now().Unix()
	if e.Status != "published" || now >= e.StartsAt || now >= e.RegistrationUntil {
		return ErrClosed
	}
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM event_registrations WHERE event_id=? AND status IN ('registered','attended')", eventID).Scan(&e.Registered); err != nil {
		return err
	}
	if e.Registered >= e.Capacity {
		return ErrFull
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO event_registrations(event_id,user_id,status) VALUES(?,?,'registered') ON CONFLICT(event_id,user_id) DO UPDATE SET status='registered',sms_opt_in=0,updated_at=unixepoch()", eventID, userID)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM event_waitlist WHERE event_id=? AND user_id=?", eventID, userID); err != nil {
		return err
	}
	if err = notifications.Add(ctx, tx, userID, "ثبت‌نام رویداد تأیید شد", "", "/events/"+strconv.FormatInt(eventID, 10)); err != nil {
		return err
	}
	return tx.Commit()
}
func (s Service) Cancel(ctx context.Context, eventID, userID int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "UPDATE event_registrations SET status='cancelled',sms_opt_in=0,updated_at=unixepoch() WHERE event_id=? AND user_id=? AND status='registered' AND EXISTS(SELECT 1 FROM events WHERE id=? AND starts_at>unixepoch() AND status='published')", eventID, userID, eventID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrClosed
	}
	if err = promote(ctx, tx, eventID); err != nil {
		return err
	}
	return tx.Commit()
}
func (s Service) Save(ctx context.Context, e Event, actor int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if e.ID != 0 {
		var count int
		if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM event_registrations WHERE event_id=? AND status IN ('registered','attended')", e.ID).Scan(&count); err != nil {
			return err
		}
		if e.Capacity < count {
			return ErrCapacity
		}
		res, err := tx.ExecContext(ctx, "UPDATE events SET title=?,summary=?,body=?,venue=?,starts_at=?,ends_at=?,registration_until=?,capacity=?,status=? WHERE id=?", e.Title, e.Summary, e.Body, e.Venue, e.StartsAt, e.EndsAt, e.RegistrationUntil, e.Capacity, e.Status, e.ID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			return sql.ErrNoRows
		}
	} else {
		res, err := tx.ExecContext(ctx, "INSERT INTO events(title,summary,body,venue,starts_at,ends_at,registration_until,capacity,status) VALUES(?,?,?,?,?,?,?,?,?)", e.Title, e.Summary, e.Body, e.Venue, e.StartsAt, e.EndsAt, e.RegistrationUntil, e.Capacity, e.Status)
		if err != nil {
			return err
		}
		e.ID, err = res.LastInsertId()
		if err != nil {
			return err
		}
	}
	if err = promote(ctx, tx, e.ID); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO audit_logs(actor_id,action,target) VALUES(?,'event.save',?)", actor, e.ID)
	if err != nil {
		return err
	}
	return tx.Commit()
}
