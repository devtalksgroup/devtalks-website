package sms

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var keyPattern = regexp.MustCompile("^[A-Za-z0-9_-]{10,256}$")
var phonePattern = regexp.MustCompile("^09[0-9]{9}$")

func ValidKey(key string) bool     { return keyPattern.MatchString(key) }
func ValidPhone(phone string) bool { return phonePattern.MatchString(phone) }
func aead(secret string) (cipher.AEAD, error) {
	key, err := base64.StdEncoding.DecodeString(secret)
	if err != nil || len(key) != 32 {
		return nil, errors.New("APP_SECRET_KEY must be 32 random bytes in base64")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
func Encrypt(secret, plaintext string) (string, error) {
	g, err := aead(secret)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(g.Seal(nonce, nonce, []byte(plaintext), []byte("community:sms:v1"))), nil
}
func Decrypt(secret, encoded string) (string, error) {
	g, err := aead(secret)
	if err != nil {
		return "", err
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) < g.NonceSize() {
		return "", errors.New("invalid encrypted key")
	}
	p, err := g.Open(nil, data[:g.NonceSize()], data[g.NonceSize():], []byte("community:sms:v1"))
	return string(p), err
}

type Message struct{ To, Body string }
type Provider interface {
	Send(context.Context, Message) error
}
type Kavenegar struct{ Key, Sender string }

func (k Kavenegar) Send(ctx context.Context, m Message) error {
	if !ValidKey(k.Key) || !ValidPhone(m.To) || len(m.Body) == 0 || len(m.Body) > 1000 {
		return errors.New("invalid SMS configuration or message")
	}
	form := url.Values{"receptor": {m.To}, "message": {m.Body}}
	if k.Sender != "" {
		form.Set("sender", k.Sender)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.kavenegar.com/v1/"+url.PathEscape(k.Key)+"/sms/send.json", strings.NewReader(form.Encode()))
	if err != nil {
		return errors.New("SMS request failed")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("SMS provider unavailable")
	}
	defer res.Body.Close()
	var payload struct{ Return struct{ Status int } }
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&payload) != nil || payload.Return.Status != 200 {
		return errors.New("SMS provider rejected request")
	}
	return nil
}
