package members

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/smae1993/kerman_dev_community/content"
)

// TestContentProfiles validates the real profiles in content/members, so a
// broken JSON file or missing avatar fails CI instead of the live site.
func TestContentProfiles(t *testing.T) {
	d, err := Load(content.FS)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.All()) == 0 {
		t.Fatal("no member profiles found in content/members")
	}
}

func memberJSON(username, extra string) string {
	return `{"username":"` + username + `","name":"نام ` + username + `","headline":"برنامه‌نویس","bio":"بیو"` + extra + `}`
}

func TestLoadReportsEveryProblem(t *testing.T) {
	fsys := fstest.MapFS{
		"members/good.json":     {Data: []byte(memberJSON("good", ""))},
		"members/typo.json":     {Data: []byte(memberJSON("typo", `,"skils":["Go"]`))},
		"members/renamed.json":  {Data: []byte(memberJSON("other", ""))},
		"members/status.json":   {Data: []byte(memberJSON("status", `,"collaboration_status":"maybe"`))},
		"members/years.json":    {Data: []byte(memberJSON("years", `,"experience":[{"company":"x","role":"y","from":"2020","to":"2019"}]`))},
		"members/links.json":    {Data: []byte(memberJSON("links", `,"social_links":{"github":"github.com/x"}`))},
		"members/avatar.json":   {Data: []byte(memberJSON("avatar", `,"avatar":"https://example.com/a.jpg"`))},
		"members/missing.json":  {Data: []byte(memberJSON("missing", `,"avatar":"/img/members/missing.jpg"`))},
		"members/required.json": {Data: []byte(`{"username":"required"}`)},
		"members/email.json":    {Data: []byte(memberJSON("email", `,"email":"Someone <a@b.c>"`))},
		"members/joined.json":   {Data: []byte(memberJSON("joined", `,"community":{"joined_at":"1404/09/18","badges":[]}`))},
	}
	_, err := Load(fsys)
	if err == nil {
		t.Fatal("expected validation errors")
	}
	msg := err.Error()
	for _, want := range []string{
		`content/members/typo.json: json: unknown field "skils"`,
		`username "other" must match the file name renamed.json`,
		`collaboration_status must be "open", "busy" or "not_looking"`,
		`experience[0].to (2019) is before from (2020)`,
		`social_links.github must be a full http(s) URL`,
		`avatar must be a local path like /img/members/avatar.jpg`,
		`avatar file content/members/img/missing.jpg not found`,
		`name is required`,
		`headline is required`,
		`bio is required`,
		`email "Someone <a@b.c>" is not a plain email address`,
		`community.joined_at must be YYYY-MM-DD`,
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("error is missing %q:\n%s", want, msg)
		}
	}
	if strings.Contains(msg, "good.json") {
		t.Errorf("valid profile reported as invalid:\n%s", msg)
	}
}

func TestAvatars(t *testing.T) {
	fsys := fstest.MapFS{
		"members/auto.json":        {Data: []byte(memberJSON("auto", ""))},
		"members/img/auto.png":     {Data: []byte("png")},
		"members/explicit.json":    {Data: []byte(memberJSON("explicit", `,"avatar":"/img/members/photo.jpg"`))},
		"members/img/photo.jpg":    {Data: []byte("jpg")},
		"members/none.json":        {Data: []byte(memberJSON("none", ""))},
		"members/img/stranger.jpg": {Data: []byte("not referenced")},
	}
	d, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	auto, _ := d.Get("auto")
	if !strings.HasPrefix(auto.AvatarURL(), "/img/members/auto.png?v=") {
		t.Errorf("auto avatar URL = %q", auto.AvatarURL())
	}
	explicit, _ := d.Get("explicit")
	if !strings.HasPrefix(explicit.AvatarURL(), "/img/members/photo.jpg?v=") {
		t.Errorf("explicit avatar URL = %q", explicit.AvatarURL())
	}
	none, _ := d.Get("none")
	if none.AvatarURL() != "" || none.Initial() != "ن" {
		t.Errorf("member without avatar: url %q initial %q", none.AvatarURL(), none.Initial())
	}
	if _, ok := d.avatar("stranger.jpg"); ok {
		t.Error("images no profile references must not be served")
	}
}

func TestSearch(t *testing.T) {
	fsys := fstest.MapFS{
		"members/ali.json":  {Data: []byte(`{"username":"ali","name":"علی رضایی","headline":"هم‌بنیان‌گذار","bio":"بک‌اند","skills":["Go","PostgreSQL"],"collaboration_status":"open"}`)},
		"members/sara.json": {Data: []byte(`{"username":"sara","name":"سارا","headline":"طراح محصول","bio":"از ۲۰۱۵ طراحی می‌کنم","skills":["Figma","go"],"collaboration_status":"busy"}`)},
		"members/reza.json": {Data: []byte(`{"username":"reza","name":"رضا","headline":"برنامه‌نویس موبایل","bio":"اندروید","skills":["Kotlin"]}`)},
	}
	d, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	names := func(list []*Member) []string {
		var out []string
		for _, m := range list {
			out = append(out, m.Username)
		}
		return out
	}
	for _, tc := range []struct {
		filter Filter
		want   []string
	}{
		{Filter{}, []string{"reza", "sara", "ali"}}, // Persian alphabetical: ر < س < ع
		{Filter{Query: "همبنيانگذار"}, []string{"ali"}},
		{Filter{Query: "هم بنیان"}, []string{"ali"}},
		{Filter{Query: "2015"}, []string{"sara"}},
		{Filter{Query: "POSTGRES"}, []string{"ali"}},
		{Filter{Query: "رضا"}, []string{"reza", "ali"}},
		{Filter{Skill: "GO"}, []string{"sara", "ali"}},
		{Filter{Skill: "Go", Status: StatusOpen}, []string{"ali"}},
		{Filter{Status: StatusNotLooking}, nil},
	} {
		if got := names(d.Search(tc.filter)); !slices.Equal(got, tc.want) {
			t.Errorf("Search(%+v) = %v, want %v", tc.filter, got, tc.want)
		}
	}
	skills := d.Skills()
	if skills[0].Name != "Go" || skills[0].Count != 2 {
		t.Errorf("most common skill = %+v, want Go ×2", skills[0])
	}
}

func TestExperienceOrderAndPeriods(t *testing.T) {
	fsys := fstest.MapFS{"members/x.json": {Data: []byte(memberJSON("x", `,"experience":[
		{"company":"old","role":"r","from":"2012","to":"2015"},
		{"company":"now-recent","role":"r","from":"2024","to":null},
		{"company":"mid","role":"r","from":"2016","to":"2020"},
		{"company":"now-long","role":"r","from":"2011","to":null},
		{"company":"single","role":"r","from":"2020","to":"2020"}
	]`))}}
	d, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := d.Get("x")
	var order, periods []string
	for _, e := range m.Experience {
		order = append(order, e.Company)
		periods = append(periods, e.Period())
	}
	if want := []string{"now-recent", "now-long", "single", "mid", "old"}; !slices.Equal(order, want) {
		t.Errorf("experience order = %v, want %v", order, want)
	}
	if want := []string{"۲۰۲۴ — اکنون", "۲۰۱۱ — اکنون", "۲۰۲۰", "۲۰۱۶ — ۲۰۲۰", "۲۰۱۲ — ۲۰۱۵"}; !slices.Equal(periods, want) {
		t.Errorf("periods = %v, want %v", periods, want)
	}
}

func TestPublicHandlers(t *testing.T) {
	fsys := fstest.MapFS{
		"members/ali.json":    {Data: []byte(memberJSON("ali", `,"skills":["Go"],"collaboration_status":"open","email":"ali@example.com","social_links":{"github":"https://github.com/ali"},"projects":[{"name":"p1","description":"d"},{"name":"p2","description":"d"},{"name":"p3","description":"d"},{"name":"p4","description":"d"},{"name":"p5","description":"d"},{"name":"p6","description":"d"},{"name":"p7","description":"d"}]`))},
		"members/img/ali.jpg": {Data: []byte("\xff\xd8\xff")},
		"members/sara.json":   {Data: []byte(memberJSON("sara", `,"skills":["Figma"]`))},
	}
	d, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Handler{Members: d}.Register(mux)
	get := func(target string, want int) (*http.Response, string) {
		t.Helper()
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		res := rec.Result()
		body, _ := io.ReadAll(res.Body)
		if res.StatusCode != want {
			t.Fatalf("GET %s = %d, want %d", target, res.StatusCode, want)
		}
		return res, string(body)
	}

	_, body := get("/members", 200)
	if !strings.Contains(body, `href="/members/ali"`) || !strings.Contains(body, `href="/members/sara"`) {
		t.Error("directory should list every member")
	}
	_, body = get("/members?skill=go", 200)
	if !strings.Contains(body, `href="/members/ali"`) || strings.Contains(body, `href="/members/sara"`) {
		t.Error("skill filter should keep only matching members")
	}
	_, body = get("/members?q=nobody", 200)
	if !strings.Contains(body, "عضوی با این جست‌وجو پیدا نشد") {
		t.Error("empty search should explain there are no matches")
	}
	get("/members?status=maybe", 400)

	_, body = get("/members/ali", 200)
	for _, want := range []string{"mailto:ali@example.com", "https://github.com/ali", "نمایش ۱ پروژهٔ دیگر", "/img/members/ali.jpg?v="} {
		if !strings.Contains(body, want) {
			t.Errorf("profile page is missing %q", want)
		}
	}
	get("/members/nobody", 404)

	m, _ := d.Get("ali")
	res, _ := get(m.AvatarURL(), 200)
	if ct := res.Header.Get("Content-Type"); ct != "image/jpeg" {
		t.Errorf("avatar Content-Type = %q", ct)
	}
	if cc := res.Header.Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Errorf("hashed avatar URL should be cached long-term, got %q", cc)
	}
	get("/img/members/sara.jpg", 404)
}
