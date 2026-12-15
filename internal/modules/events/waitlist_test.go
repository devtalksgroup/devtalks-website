package events

import (
	"context"
	"testing"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/database"
)

func TestWaitlistPromotion(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("INSERT INTO users(id,username,password_hash) VALUES(1,'first','x'),(2,'second','x')"); err != nil {
		t.Fatal(err)
	}
	start := time.Now().Add(time.Hour).Unix()
	if _, err = db.Exec("INSERT INTO events(id,title,summary,body,venue,starts_at,ends_at,registration_until,capacity,status) VALUES(1,'test','test','test','test',?,?,?,1,'published')", start, start+3600, start); err != nil {
		t.Fatal(err)
	}
	s := Service{DB: db}
	if err = s.Register(ctx, 1, 1); err != nil {
		t.Fatal(err)
	}
	if err = s.Waitlist(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	if err = s.Cancel(ctx, 1, 1); err != nil {
		t.Fatal(err)
	}
	var status string
	if err = db.QueryRow("SELECT status FROM event_registrations WHERE event_id=1 AND user_id=2").Scan(&status); err != nil || status != "registered" {
		t.Fatalf("promotion: %s %v", status, err)
	}
}
