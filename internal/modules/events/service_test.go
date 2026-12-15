package events

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/database"
)

func TestConcurrentCapacity(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("INSERT INTO users(id,username,password_hash) VALUES(1,'user1','test'),(2,'user2','test')"); err != nil {
		t.Fatal(err)
	}
	start := time.Now().Add(time.Hour).Unix()
	if _, err = db.Exec("INSERT INTO events(id,title,summary,body,venue,starts_at,ends_at,registration_until,capacity,status) VALUES(1,'test','test','test','test',?,?,?,1,'published')", start, start+3600, start); err != nil {
		t.Fatal(err)
	}
	s := Service{DB: db}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, id := range []int64{1, 2} {
		wg.Add(1)
		go func(id int64) { defer wg.Done(); results <- s.Register(ctx, 1, id) }(id)
	}
	wg.Wait()
	close(results)
	ok, full := 0, 0
	for e := range results {
		if e == nil {
			ok++
		} else if errors.Is(e, ErrFull) {
			full++
		} else {
			t.Fatal(e)
		}
	}
	if ok != 1 || full != 1 {
		t.Fatalf("registered=%d full=%d", ok, full)
	}
}
