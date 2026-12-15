package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/smae1993/kerman_dev_community/internal/database"
)

func TestSessionLifecycle(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := Service{DB: db}
	if err = s.Register(ctx, "Test_User", "strong-test-password"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Login(ctx, "test_user", "incorrect", "127.0.0.1"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid login: %v", err)
	}
	token, err := s.Login(ctx, "test_user", "strong-test-password", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.Session(ctx, token)
	if err != nil || u.Username != "test_user" || u.Role != "user" {
		t.Fatalf("session: %+v %v", u, err)
	}
	if err = s.Logout(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Session(ctx, token); err == nil {
		t.Fatal("revoked session accepted")
	}
}
