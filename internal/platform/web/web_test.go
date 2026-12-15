package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestCSRF(t *testing.T) {
	h := Security(false, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(CSRF(r))) }))
	get := httptest.NewRecorder()
	h.ServeHTTP(get, httptest.NewRequest("GET", "/", nil))
	token := get.Body.String()
	cookies := get.Result().Cookies()
	if len(token) != 64 || len(cookies) != 1 {
		t.Fatal("missing CSRF")
	}
	for _, tc := range []struct {
		token string
		want  int
	}{{"bad", 403}, {token, 200}} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(url.Values{"csrf": {tc.token}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.AddCookie(cookies[0])
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatalf("status %d want %d", w.Code, tc.want)
		}
	}
}
func TestURLValidation(t *testing.T) {
	for _, v := range []string{"javascript:alert(1)", "//evil.example", "https://user:pass@example.com", "https://"} {
		if ValidURL(v) {
			t.Fatalf("accepted %q", v)
		}
	}
	if !ValidURL("https://github.com/example/repo") {
		t.Fatal("valid URL rejected")
	}
}
