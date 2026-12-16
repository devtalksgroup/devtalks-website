package app

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/smae1993/kerman_dev_community/content"
	"github.com/smae1993/kerman_dev_community/internal/config"
	"github.com/smae1993/kerman_dev_community/internal/database"
	"github.com/smae1993/kerman_dev_community/internal/modules/members"
)

var csrfPattern = regexp.MustCompile("name=\"csrf\" value=\"([a-f0-9]{64})\"")

func TestCommunityFlows(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := database.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler, err := New(ctx, config.Config{DataDir: dir, AdminUsername: "testadmin", AdminPassword: "test-admin-password"}, db)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	client := func() *http.Client {
		jar, e := cookiejar.New(nil)
		if e != nil {
			t.Fatal(e)
		}
		return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	get := func(c *http.Client, path string, want int) string {
		t.Helper()
		resp, e := c.Get(server.URL + path)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		body, e := io.ReadAll(resp.Body)
		if e != nil {
			t.Fatal(e)
		}
		if resp.StatusCode != want {
			t.Fatalf("GET %s = %d want %d: %s", path, resp.StatusCode, want, body)
		}
		return string(body)
	}
	post := func(c *http.Client, path string, values url.Values, want int) {
		t.Helper()
		resp, e := c.PostForm(server.URL+path, values)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			b, _ := io.ReadAll(resp.Body)
			t.Fatalf("POST %s = %d want %d: %s", path, resp.StatusCode, want, b)
		}
	}
	token := func(body string) string {
		t.Helper()
		match := csrfPattern.FindStringSubmatch(body)
		if len(match) != 2 {
			t.Fatal("missing CSRF token")
		}
		return match[1]
	}
	guest := client()
	for _, path := range []string{"/", "/members", "/projects", "/blog", "/events", "/p/about", "/contact", "/login", "/register", "/healthz"} {
		get(guest, path, 200)
	}
	// Public member pages come from the static profiles in content/members.
	directory, err := members.Load(content.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range directory.All() {
		if !strings.Contains(get(guest, "/members/"+m.Username, 200), m.Name) {
			t.Fatalf("profile page for %s does not show the member's name", m.Username)
		}
		if m.AvatarURL() != "" {
			get(guest, m.AvatarURL(), 200)
		}
	}
	if len(directory.All()) > 0 {
		first := directory.All()[0]
		if !strings.Contains(get(guest, "/members", 200), "/members/"+first.Username) {
			t.Fatal("member directory does not link to profiles")
		}
		if !strings.Contains(get(guest, "/sitemap.xml", 200), "/members/"+first.Username) {
			t.Fatal("sitemap does not list member profiles")
		}
	}
	get(guest, "/members/no-such-member", 404)
	get(guest, "/members?status=bogus", 400)
	get(guest, "/img/members/no-such-file.jpg", 404)
	get(guest, "/dashboard", 303)
	get(guest, "/admin", 303)
	post(guest, "/register", url.Values{"username": {"testuser"}, "password": {"test-user-password"}}, 403)
	c := client()
	post(c, "/register", url.Values{"username": {"testuser"}, "password": {"test-user-password"}, "csrf": {token(get(c, "/register", 200))}}, 303)
	post(c, "/login", url.Values{"username": {"testuser"}, "password": {"test-user-password"}, "csrf": {token(get(c, "/login", 200))}}, 303)
	get(c, "/dashboard", 200)
	get(c, "/admin", 403)
	for _, path := range []string{"/dashboard/profile", "/dashboard/projects", "/dashboard/blog", "/dashboard/events", "/dashboard/projects/new", "/dashboard/blog/new"} {
		get(c, path, 200)
	}
	post(c, "/dashboard/profile", url.Values{"display_name": {"Test Member"}, "headline": {"Go developer"}, "skills": {"Go"}, "visible": {"1"}, "csrf": {token(get(c, "/dashboard/profile", 200))}}, 303)
	get(guest, "/members/testuser", 404)
	post(c, "/dashboard/projects/new", url.Values{"title": {"Test project"}, "summary": {"Summary"}, "body": {"**Safe**"}, "external_url": {"https://github.com/example/project"}, "csrf": {token(get(c, "/dashboard/projects/new", 200))}}, 303)
	get(guest, "/projects/1", 404)
	admin := client()
	post(admin, "/login", url.Values{"username": {"testadmin"}, "password": {"test-admin-password"}, "csrf": {token(get(admin, "/login", 200))}}, 303)
	for _, path := range []string{"/admin", "/admin/users", "/admin/pages", "/admin/projects", "/admin/blog", "/admin/events", "/admin/events/new", "/admin/settings", "/admin/roles", "/admin/audit"} {
		get(admin, path, 200)
	}
	var id string
	if e := db.QueryRow("SELECT id FROM users WHERE username='testuser'").Scan(&id); e != nil {
		t.Fatal(e)
	}
	post(admin, "/admin/users/"+id, url.Values{"role": {"member"}, "active": {"1"}, "csrf": {token(get(admin, "/admin/users", 200))}}, 303)
	// DB profiles are not published while the member directory is static.
	get(guest, "/members/testuser", 404)
	post(admin, "/admin/projects/1/review", url.Values{"status": {"published"}, "csrf": {token(get(admin, "/admin/projects", 200))}}, 303)
	if !strings.Contains(get(guest, "/projects/1", 200), "<strong>Safe</strong>") {
		t.Fatal("rendered project missing")
	}
	if !strings.Contains(get(guest, "/projects", 200), "Test project") {
		t.Fatal("published list missing")
	}
	post(admin, "/admin/users/"+id+"/roles", url.Values{"role": {"2"}, "csrf": {token(get(admin, "/admin/roles", 200))}}, 303)
	post(c, "/login", url.Values{"username": {"testuser"}, "password": {"test-user-password"}, "csrf": {token(get(c, "/login", 200))}}, 303)
	get(c, "/admin/events", 200)
	get(c, "/admin/settings", 403)
	get(c, "/admin/roles", 403)
}
