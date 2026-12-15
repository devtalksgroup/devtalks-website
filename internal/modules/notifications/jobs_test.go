package notifications

import (
	"context"
	"testing"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/database"
	"github.com/smae1993/kerman_dev_community/internal/platform/sms"
)

type sender struct{ calls int }

func (s *sender) Send(_ context.Context, m sms.Message) error { s.calls++; return nil }
func TestQueueConsentAndDeduplication(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("INSERT INTO users(id,username,password_hash,phone) VALUES(1,'first','x','09123456789'),(2,'second','x','09123456780')"); err != nil {
		t.Fatal(err)
	}
	start := time.Now().Add(time.Hour).Unix()
	if _, err = db.Exec("INSERT INTO events(id,title,summary,body,venue,starts_at,ends_at,registration_until,capacity,status) VALUES(1,'test','test','test','test',?,?,?,10,'published')", start, start+3600, start); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("INSERT INTO event_registrations(event_id,user_id,sms_opt_in) VALUES(1,1,1),(1,2,0)"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err = QueueEvent(ctx, db, 1, 1); err != nil {
			t.Fatal(err)
		}
	}
	fake := &sender{}
	worker := Worker{DB: db, Sender: fake}
	ok, err := worker.ProcessOne(ctx)
	if err != nil || !ok {
		t.Fatalf("process: %v %v", ok, err)
	}
	ok, err = worker.ProcessOne(ctx)
	if err != nil || ok || fake.calls != 1 {
		t.Fatalf("dedupe: %v %v %d", ok, err, fake.calls)
	}
}
