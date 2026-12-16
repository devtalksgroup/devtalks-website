package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/platform/web"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalid      = errors.New("نام کاربری یا رمز عبور نامعتبر است")
	ErrRate         = errors.New("تعداد تلاش‌ها زیاد است؛ چند دقیقه دیگر تلاش کنید")
	usernamePattern = regexp.MustCompile("^[a-z0-9][a-z0-9_-]{2,31}$")
)

type Service struct{ DB *sql.DB }

func Normalize(username string) string { return strings.ToLower(strings.TrimSpace(username)) }
func Valid(username, password string) bool {
	return usernamePattern.MatchString(Normalize(username)) && len(password) >= 12 && len(password) <= 72
}
func (s Service) Register(ctx context.Context, username, password string) error {
	if !Valid(username, password) {
		return ErrInvalid
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	result,err := s.DB.ExecContext(ctx, "INSERT INTO users(username,password_hash) VALUES(?,?) ON CONFLICT(username) DO NOTHING", Normalize(username), string(hash))
	if err!=nil{return err};n,err:=result.RowsAffected();if err!=nil{return err};if n!=1{return ErrUsernameTaken};return nil
}
func (s Service) Bootstrap(ctx context.Context, username, password string) error {
	if username == "" {
		return nil
	}
	var count int
	if err := s.DB.QueryRowContext(ctx, "SELECT count(*) FROM users WHERE role='admin'").Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return nil
	}
	if !Valid(username, password) {
		return ErrInvalid
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, "INSERT INTO users(username,password_hash,role) VALUES(?,?,'admin')", Normalize(username), string(hash))
	return err
}
func digest(token string) string { d := sha256.Sum256([]byte(token)); return hex.EncodeToString(d[:]) }
func (s Service) throttle(ctx context.Context, subject string, limit int) error {
	now := time.Now().Unix()
	var n int
	err := s.DB.QueryRowContext(ctx, "INSERT INTO login_attempts(subject,attempts,expires_at) VALUES(?,1,?) ON CONFLICT(subject) DO UPDATE SET attempts=CASE WHEN expires_at<=? THEN 1 ELSE attempts+1 END, expires_at=CASE WHEN expires_at<=? THEN excluded.expires_at ELSE expires_at END RETURNING attempts", subject, now+600, now, now).Scan(&n)
	if err != nil {
		return err
	}
	if n > limit {
		return ErrRate
	}
	return nil
}
func (s Service) Login(ctx context.Context, username, password, ip string) (string, error) {
	username = Normalize(username)
	if !usernamePattern.MatchString(username) || len(password) > 72 {
		return "", ErrInvalid
	}
	if err := s.throttle(ctx, "ip:"+ip, 60); err != nil {
		return "", err
	}
	if err := s.throttle(ctx, "user:"+username, 8); err != nil {
		return "", err
	}
	var id int64
	var hash string
	err := s.DB.QueryRowContext(ctx, "SELECT id,password_hash FROM users WHERE username=? AND active=1", username).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		// Compare against a fixed bcrypt hash to avoid a fast missing-user path.
		_ = bcrypt.CompareHashAndPassword([]byte("$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"), []byte(password))
		return "", ErrInvalid
	}
	if err != nil {
		return "", err
	}
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword([]byte("$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"), []byte(password))
		return "", ErrInvalid
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return "", ErrInvalid
	}
	token, err := web.Token()
	if err != nil {
		return "", err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "INSERT INTO sessions(token_hash,user_id,expires_at,issued_at) VALUES(?,?,?,unixepoch())", digest(token), id, time.Now().Add(7*24*time.Hour).Unix()); err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM login_attempts WHERE subject=?", "user:"+username); err != nil {
		return "", err
	}
	if err=recordLogin(ctx,tx,id,"password");err!=nil{return "",err}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	return token, nil
}
func (s Service) Session(ctx context.Context, token string) (web.Principal, error) {
	var u web.Principal
	if len(token) != 64 {
		return u, sql.ErrNoRows
	}
	err := s.DB.QueryRowContext(ctx, "SELECT u.id,u.username,u.role,u.mfa_secret!='' FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=? AND s.expires_at>? AND u.active=1 AND (u.mfa_secret='' OR s.mfa_verified=1)", digest(token), time.Now().Unix()).Scan(&u.ID, &u.Username, &u.Role,&u.MFAEnabled)
	if err != nil || u.Role == "admin" {
		return u, err
	}
	rows, err := s.DB.QueryContext(ctx, "SELECT DISTINCT p.permission FROM user_roles r JOIN role_permissions p ON p.role_id=r.role_id WHERE r.user_id=?", u.ID)
	if err != nil {
		return u, err
	}
	defer rows.Close()
	u.Permissions = map[string]bool{}
	for rows.Next() {
		var p string
		if err = rows.Scan(&p); err != nil {
			return u, err
		}
		u.Permissions[p] = true
	}
	return u, rows.Err()
}
func (s Service) Logout(ctx context.Context, token string) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash=?", digest(token))
	return err
}
func (s Service) Cleanup(ctx context.Context) error {
	now := time.Now().Unix()
	if _, err := s.DB.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at<=?", now); err != nil {
		return err
	}
	if _, err := s.DB.ExecContext(ctx, "DELETE FROM login_attempts WHERE expires_at<=?", now); err != nil {
		return err
	}
	if _, err := s.DB.ExecContext(ctx, "DELETE FROM otp_challenges WHERE expires_at<=?", now); err != nil {
		return err
	}
	if _,err:=s.DB.ExecContext(ctx,"DELETE FROM mfa_enrollments WHERE expires_at<=?",now);err!=nil{return err}
	if _,err:=s.DB.ExecContext(ctx,"DELETE FROM account_challenges WHERE expires_at<=?",now);err!=nil{return err}
	if _,err:=s.DB.ExecContext(ctx,"DELETE FROM email_challenges WHERE expires_at<=?",now);err!=nil{return err}
	_, err := s.DB.ExecContext(ctx, "DELETE FROM oauth_states WHERE expires_at<=?", now)
	return err
}
