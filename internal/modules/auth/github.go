package auth

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

type GitHub struct{ ClientID, ClientSecret, CallbackURL string }

func (g GitHub) Ready() bool {
	u, err := url.Parse(g.CallbackURL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "/auth/github/callback" {
		return false
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1")) {
		return false
	}
	return g.ClientID != "" && g.ClientSecret != ""
}

type githubIdentity struct {
	ID    int64
	Login string
}

func (g GitHub) identity(ctx context.Context, code string) (githubIdentity, error) {
	var identity githubIdentity
	form := url.Values{"client_id": {g.ClientID}, "client_secret": {g.ClientSecret}, "code": {code}, "redirect_uri": {g.CallbackURL}}
	req, err := http.NewRequestWithContext(ctx, "POST", "https://github.com/login/oauth/access_token", strings.NewReader(form.Encode()))
	if err != nil {
		return identity, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return identity, errors.New("GitHub token exchange unavailable")
	}
	var token struct {
		AccessToken string `json:"access_token"`
	}
	err = json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&token)
	res.Body.Close()
	if err != nil || res.StatusCode != 200 || token.AccessToken == "" {
		return identity, errors.New("GitHub token exchange rejected")
	}
	req, err = http.NewRequestWithContext(ctx, "GET", "https://api.github.com/user", nil)
	if err != nil {
		return identity, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "kerman-dev-community")
	res, err = client.Do(req)
	if err != nil {
		return identity, errors.New("GitHub profile unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&identity) != nil || identity.ID <= 0 || identity.Login == "" {
		return identity, errors.New("GitHub profile invalid")
	}
	return identity, nil
}
func (h Handler) githubStart(w http.ResponseWriter, r *http.Request) {
	if !h.GitHub.Ready() {
		http.Error(w, "ورود GitHub هنوز تنظیم نشده است", 503)
		return
	}
	u := web.User(r)
	if u.ID!=0&&!h.recent(r){web.Redirect(w,r,"/dashboard/security");return}
	if r.Method == "GET" && u.ID != 0 {
		web.Redirect(w, r, "/dashboard")
		return
	}
	state, err := web.Token()
	if err != nil {
		web.Error(w, err)
		return
	}
	_, err = h.Service.DB.ExecContext(r.Context(), "INSERT INTO oauth_states(state_hash,user_id,expires_at) VALUES(?,?,?)", digest(state), u.ID, time.Now().Add(10*time.Minute).Unix())
	if err != nil {
		web.Error(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "community_oauth", Value: state, Path: "/auth/github/callback", HttpOnly: true, Secure: h.Secure, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	params := url.Values{"client_id": {h.GitHub.ClientID}, "redirect_uri": {h.GitHub.CallbackURL}, "scope": {"read:user"}, "state": {state}}
	http.Redirect(w, r, "https://github.com/login/oauth/authorize?"+params.Encode(), http.StatusSeeOther)
}
func (h Handler) githubCallback(w http.ResponseWriter, r *http.Request) {
	if !h.GitHub.Ready() {
		http.Error(w, "ورود GitHub فعال نیست", 503)
		return
	}
	c, err := r.Cookie("community_oauth")
	state := r.URL.Query().Get("state")
	if err != nil || len(state) != 64 || subtle.ConstantTimeCompare([]byte(c.Value), []byte(state)) != 1 {
		http.Error(w, "اعتبار درخواست ورود پایان یافته است", 403)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "community_oauth", Path: "/auth/github/callback", HttpOnly: true, Secure: h.Secure, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	var intended int64
	err = h.Service.DB.QueryRowContext(r.Context(), "DELETE FROM oauth_states WHERE state_hash=? AND expires_at>? RETURNING user_id", digest(state), time.Now().Unix()).Scan(&intended)
	if errors.Is(err, sql.ErrNoRows) || err == nil && intended != web.User(r).ID {
		http.Error(w, "اعتبار درخواست ورود پایان یافته است", 403)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" || len(code) > 1024 {
		http.Error(w, "ورود GitHub لغو شد", 400)
		return
	}
	identity, err := h.GitHub.identity(r.Context(), code)
	if err != nil {
		http.Error(w, "ارتباط با GitHub ناموفق بود", 502)
		return
	}
	token, err := h.Service.linkGitHub(r.Context(), identity, intended)
	if errors.Is(err, ErrInvalid) {
		http.Error(w, "این حساب GitHub قابل اتصال نیست", 409)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	if intended == 0 {
		h.cookie(w, token, 604800)
	}
	web.Redirect(w, r, "/dashboard")
}
func (s Service) linkGitHub(ctx context.Context, identity githubIdentity, intended int64) (string, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	providerID := strconv.FormatInt(identity.ID, 10)
	var id int64
	var active int
	err = tx.QueryRowContext(ctx, "SELECT u.id,u.active FROM oauth_accounts a JOIN users u ON a.user_id=u.id WHERE a.provider='github' AND a.provider_id=?", providerID).Scan(&id, &active)
	if err == nil {
		if active != 1 || intended != 0 && intended != id {
			return "", ErrInvalid
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	} else {
		if intended != 0 {
			var existing int
			if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM oauth_accounts WHERE provider='github' AND user_id=?", intended).Scan(&existing); err != nil {
				return "", err
			}
			if existing != 0 {
				return "", ErrInvalid
			}
			id = intended
		} else {
			username := Normalize(identity.Login)
			if !usernamePattern.MatchString(username) {
				username = "gh-" + providerID
			}
			var res sql.Result
			for i := 0; i < 4; i++ {
				res, err = tx.ExecContext(ctx, "INSERT INTO users(username,password_hash) VALUES(?,'') ON CONFLICT(username) DO NOTHING", username)
				if err != nil {
					return "", err
				}
				count, e := res.RowsAffected()
				if e != nil {
					return "", e
				}
				if count == 1 {
					id, e = res.LastInsertId()
					if e != nil {
						return "", e
					}
					break
				}
				t, e := web.Token()
				if e != nil {
					return "", e
				}
				username = fmt.Sprintf("gh-%s-%s", providerID, t[:6])
			}
			if id == 0 {
				return "", ErrInvalid
			}
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO oauth_accounts(provider,provider_id,user_id,provider_login) VALUES('github',?,?,?)", providerID, id, identity.Login); err != nil {
			return "", err
		}
	}
	var token string
	if intended == 0 {
		token, err = createSession(ctx, tx, id)
		if err != nil {
			return "", err
		}
		if err=recordLogin(ctx,tx,id,"github");err!=nil{return "",err}
	}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	return token, nil
}
