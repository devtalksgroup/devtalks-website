package web

import (
	"net/url"
	"strings"
)

func ValidURL(s string) bool {
	if s == "" {
		return true
	}
	if len(s) > 2048 {
		return false
	}
	u, err := url.ParseRequestURI(s)
	return err == nil && u.Hostname() != "" && u.User == nil && (u.Scheme == "https" || u.Scheme == "http")
}
func Text(s string, max int, required bool) bool {
	return len(s) <= max && (!required || strings.TrimSpace(s) != "")
}
