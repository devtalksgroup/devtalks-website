package config

import (
	"fmt"
	"encoding/base64"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr, DataDir, AdminUsername, AdminPassword, SecretKey string
	GitHubClientID, GitHubClientSecret, GitHubCallbackURL  string
	PublicURL                                              string
	SMTPAddress, SMTPMode string
	TrustedProxies string
	BackupInterval time.Duration
	BackupKeep int
	SecureCookie                                           bool
	RequireAdminMFA bool
}

func Load() (Config, error) {
	c := Config{
		Addr: env("APP_ADDR", ":8080"), DataDir: env("APP_DATA_DIR", "./data"), PublicURL: strings.TrimRight(env("APP_PUBLIC_URL", "http://localhost:8080"), "/"),
		AdminUsername:  os.Getenv("APP_ADMIN_USERNAME"),
		AdminPassword:  os.Getenv("APP_ADMIN_PASSWORD"),
		SecretKey:      os.Getenv("APP_SECRET_KEY"),
		SMTPAddress:os.Getenv("APP_SMTP_ADDRESS"), SMTPMode:env("APP_SMTP_MODE","starttls"),
		TrustedProxies:os.Getenv("APP_TRUSTED_PROXIES"),
		GitHubClientID: os.Getenv("APP_GITHUB_CLIENT_ID"), GitHubClientSecret: os.Getenv("APP_GITHUB_CLIENT_SECRET"), GitHubCallbackURL: os.Getenv("APP_GITHUB_CALLBACK_URL"),
	}
	var err error
	c.DataDir, err = filepath.Abs(c.DataDir)
	if err != nil {
		return c, err
	}
	c.SecureCookie, err = strconv.ParseBool(env("APP_SECURE_COOKIE", "false"))
	if err != nil {
		return c, fmt.Errorf("APP_SECURE_COOKIE: %w", err)
	}
	c.RequireAdminMFA,err=strconv.ParseBool(env("APP_REQUIRE_ADMIN_MFA",strconv.FormatBool(c.SecureCookie)));if err!=nil{return c,fmt.Errorf("APP_REQUIRE_ADMIN_MFA: %w",err)}
	if c.RequireAdminMFA{key,e:=base64.StdEncoding.DecodeString(c.SecretKey);if e!=nil||len(key)!=32{return c,fmt.Errorf("APP_SECRET_KEY must contain 32 base64-encoded random bytes when admin MFA is required")}}
	c.BackupInterval,err=time.ParseDuration(env("APP_BACKUP_INTERVAL","24h"));if err!=nil||c.BackupInterval<0||(c.BackupInterval>0&&c.BackupInterval<time.Hour){return c,fmt.Errorf("APP_BACKUP_INTERVAL must be zero or at least one hour")}
	c.BackupKeep,err=strconv.Atoi(env("APP_BACKUP_KEEP","7"));if err!=nil||c.BackupKeep<1||c.BackupKeep>365{return c,fmt.Errorf("APP_BACKUP_KEEP must be 1..365")}
	u, e := url.Parse(c.PublicURL)
	if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return c, fmt.Errorf("APP_PUBLIC_URL must be an absolute site origin")
	}
	if (c.AdminUsername == "") != (c.AdminPassword == "") {
		return c, fmt.Errorf("both bootstrap administrator variables are required")
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
