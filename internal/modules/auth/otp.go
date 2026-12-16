package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/platform/sms"
	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

var codePattern = regexp.MustCompile("^[0-9]{6}$")
var ErrSMSUnavailable = errors.New("ارسال پیامک فعلاً در دسترس نیست")
var ErrUsernameTaken = errors.New("نام کاربری در دسترس نیست")
var otpView = web.NewView(views, "views/otp.html")

type OTP struct {
	Service Service
	Secret  string
	Sender  sms.Provider
}

func (o OTP) hash(phone, code string) (string, error) {
	key, err := base64.StdEncoding.DecodeString(o.Secret)
	if err != nil || len(key) != 32 {
		return "", ErrSMSUnavailable
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("community:otp:v1:" + phone + ":" + code))
	return hex.EncodeToString(mac.Sum(nil)), nil
}
func (o OTP) Request(ctx context.Context, phone, ip string) error {
	if !sms.ValidPhone(phone) || o.Sender == nil {
		return ErrSMSUnavailable
	}
	if err := o.Service.throttle(ctx, "otp-ip:"+ip, 15); err != nil {
		return err
	}
	if err := o.Service.throttle(ctx, "otp-phone:"+phone, 4); err != nil {
		return err
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	hash, err := o.hash(phone, code)
	if err != nil {
		return err
	}
	now := time.Now().Unix()
	res, err := o.Service.DB.ExecContext(ctx, "INSERT INTO otp_challenges(phone,code_hash,expires_at,attempts,sent_at) VALUES(?,?,?,0,?) ON CONFLICT(phone) DO UPDATE SET code_hash=excluded.code_hash,expires_at=excluded.expires_at,attempts=0,sent_at=excluded.sent_at WHERE otp_challenges.sent_at<=?", phone, hash, now+300, now, now-60)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrRate
	}
	err = sms.SendCode(ctx,o.Sender,phone,code,"کد ورود انجمن برنامه‌نویسان کرمان: "+code+"\nاعتبار: ۵ دقیقه. کد را در اختیار دیگران قرار ندهید.")
	if err != nil {
		_, _ = o.Service.DB.ExecContext(ctx, "DELETE FROM otp_challenges WHERE phone=? AND code_hash=?", phone, hash)
		return ErrSMSUnavailable
	}
	return nil
}
func (o OTP) Verify(ctx context.Context, phone, code, username string) (string, error) {
	if !sms.ValidPhone(phone) || !codePattern.MatchString(code) {
		return "", ErrInvalid
	}
	hash, err := o.hash(phone, code)
	if err != nil {
		return "", err
	}
	tx, err := o.Service.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var stored string
	var expires int64
	var attempts int
	err = tx.QueryRowContext(ctx, "SELECT code_hash,expires_at,attempts FROM otp_challenges WHERE phone=?", phone).Scan(&stored, &expires, &attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrInvalid
	}
	if err != nil {
		return "", err
	}
	if expires <= time.Now().Unix() || attempts >= 5 {
		return "", ErrInvalid
	}
	if subtle.ConstantTimeCompare([]byte(hash), []byte(stored)) != 1 {
		if _, err = tx.ExecContext(ctx, "UPDATE otp_challenges SET attempts=attempts+1 WHERE phone=?", phone); err != nil {
			return "", err
		}
		if err = tx.Commit(); err != nil {
			return "", err
		}
		return "", ErrInvalid
	}
	var id int64
	var active int
	err = tx.QueryRowContext(ctx, "SELECT id,active FROM users WHERE phone=?", phone).Scan(&id, &active)
	if errors.Is(err, sql.ErrNoRows) {
		username = Normalize(username)
		if !usernamePattern.MatchString(username) {
			return "", ErrUsernameTaken
		}
		res, e := tx.ExecContext(ctx, "INSERT INTO users(username,password_hash,phone) VALUES(?,'',?) ON CONFLICT(username) DO NOTHING", username, phone)
		if e != nil {
			return "", e
		}
		count, e := res.RowsAffected()
		if e != nil {
			return "", e
		}
		if count != 1 {
			return "", ErrUsernameTaken
		}
		id, e = res.LastInsertId()
		if e != nil {
			return "", e
		}
	} else if err != nil {
		return "", err
	} else if active != 1 {
		return "", ErrInvalid
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM otp_challenges WHERE phone=?", phone); err != nil {
		return "", err
	}
	token, err := createSession(ctx, tx, id)
	if err != nil {
		return "", err
	}
	if err=recordLogin(ctx,tx,id,"otp");err!=nil{return "",err}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	return token, nil
}

type sessionWriter interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func createSession(ctx context.Context, db sessionWriter, id int64) (string, error) {
	token, err := web.Token()
	if err != nil {
		return "", err
	}
	_, err = db.ExecContext(ctx, "INSERT INTO sessions(token_hash,user_id,expires_at,issued_at) VALUES(?,?,?,unixepoch())", digest(token), id, time.Now().Add(7*24*time.Hour).Unix())
	return token, err
}

type otpData struct {
	Phone string
	Sent  bool
}

func (h Handler) otp(w http.ResponseWriter, r *http.Request) {
	if web.User(r).ID != 0 {
		web.Redirect(w, r, "/dashboard")
		return
	}
	if !h.SMS.Ready(r.Context()) {
		otpView.Render(w, r, 503, "ورود پیامکی", "auth", otpData{}, "ورود پیامکی هنوز فعال نشده است.")
		return
	}
	if r.Method == "GET" {
		otpView.Render(w, r, 200, "ورود پیامکی", "auth", otpData{}, "")
		return
	}
	phone := strings.TrimSpace(r.PostForm.Get("phone"))
	o := OTP{Service: h.Service, Secret: h.Secret, Sender: h.SMS}
	var err error
	if r.PostForm.Get("action") == "request" {
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		if ip == "" {
			ip = r.RemoteAddr
		}
		err = o.Request(r.Context(), phone, ip)
		if err == nil {
			otpView.Render(w, r, 200, "ورود پیامکی", "auth", otpData{phone, true}, "")
			return
		}
	} else if r.PostForm.Get("action") == "verify" {
		var token string
		token, err = o.Verify(r.Context(), phone, strings.TrimSpace(r.PostForm.Get("code")), r.PostForm.Get("username"))
		if err == nil {
			h.cookie(w, token, 604800)
			web.Redirect(w, r, "/dashboard")
			return
		}
	} else {
		http.Error(w, "درخواست نامعتبر", 400)
		return
	}
	if errors.Is(err, ErrInvalid) || errors.Is(err, ErrRate) || errors.Is(err, ErrSMSUnavailable) || errors.Is(err, ErrUsernameTaken) {
		otpView.Render(w, r, 422, "ورود پیامکی", "auth", otpData{phone, r.PostForm.Get("action") == "verify"}, err.Error())
		return
	}
	web.Error(w, err)
}
