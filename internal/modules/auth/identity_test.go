package auth

import (
	"context"
	"encoding/base64"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/smae1993/kerman_dev_community/internal/database"
	"github.com/smae1993/kerman_dev_community/internal/platform/sms"
)

type testSender struct{ message sms.Message }

func (s *testSender) Send(_ context.Context, m sms.Message) error { s.message = m; return nil }
func TestOTP(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := Service{DB: db}
	sender := &testSender{}
	o := OTP{Service: s, Secret: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32))), Sender: sender}
	if err = o.Request(ctx, "09123456789", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	code := regexp.MustCompile("[0-9]{6}").FindString(sender.message.Body)
	if code == "" {
		t.Fatal("missing OTP")
	}
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	if _, err = o.Verify(ctx, "09123456789", wrong, "otptest"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid code accepted: %v", err)
	}
	token, err := o.Verify(ctx, "09123456789", code, "otptest")
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.Session(ctx, token)
	if err != nil || u.Username != "otptest" {
		t.Fatalf("user: %+v %v", u, err)
	}
	if _, err = o.Verify(ctx, "09123456789", code, "otptest"); !errors.Is(err, ErrInvalid) {
		t.Fatal("replayed OTP accepted")
	}
}
func TestGitHubDoesNotAutoLinkByUsername(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := Service{DB: db}
	if err = s.Register(ctx, "existing", "test-existing-password"); err != nil {
		t.Fatal(err)
	}
	var original int64
	if err = db.QueryRow("SELECT id FROM users WHERE username='existing'").Scan(&original); err != nil {
		t.Fatal(err)
	}
	identity := githubIdentity{ID: 12345, Login: "existing"}
	token, err := s.linkGitHub(ctx, identity, 0)
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.Session(ctx, token)
	if err != nil || u.ID == original {
		t.Fatalf("unsafe auto-link: %+v %v", u, err)
	}
	if _, err = s.linkGitHub(ctx, identity, original); !errors.Is(err, ErrInvalid) {
		t.Fatal("account linked to two users")
	}
}
