package members

import (
	"bytes"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/smae1993/kerman_dev_community/internal/platform/farsi"
	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

// listing is the template data for /members.
type listing struct {
	Filter
	Members  []*Member
	Filtered bool
	Result   string // e.g. "۴ نفر"
	Total    string
	Open     string
	SkillSum string
	Statuses []statusOption
	Skills   []skillChip
	AllURL   string // skill chip "همه": same query and status, no skill
	ResetURL string
}

type statusOption struct {
	Value, Label string
	Selected     bool
}

type skillChip struct {
	Name, URL, Count string
	Active           bool
}

func (h Handler) index(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	f := Filter{
		Query:  strings.TrimSpace(query.Get("q")),
		Status: query.Get("status"),
		Skill:  strings.TrimSpace(query.Get("skill")),
	}
	if utf8.RuneCountInString(f.Query) > 160 || utf8.RuneCountInString(f.Skill) > 80 || (f.Status != "" && statusOf(f.Status) == nil) {
		http.Error(w, "جست‌وجوی نامعتبر", http.StatusBadRequest)
		return
	}
	all := h.Members.All()
	found := h.Members.Search(f)
	open := 0
	for _, m := range all {
		if m.CollaborationStatus == StatusOpen {
			open++
		}
	}
	data := listing{
		Filter:   f,
		Members:  found,
		Filtered: f != Filter{},
		Result:   farsi.Number(len(found)) + " نفر",
		Total:    farsi.Number(len(all)),
		Open:     farsi.Number(open),
		SkillSum: farsi.Number(len(h.Members.Skills())),
		AllURL:   directoryURL(f.Query, f.Status, ""),
		ResetURL: "/members",
	}
	for _, s := range statuses {
		data.Statuses = append(data.Statuses, statusOption{s.Value, s.Label, s.Value == f.Status})
	}
	skills := h.Members.Skills()
	activeShown := false
	for i, s := range skills {
		active := f.Skill != "" && farsi.Normalize(s.Name) == farsi.Normalize(f.Skill)
		if i >= topSkillTags && !active {
			continue
		}
		activeShown = activeShown || active
		target := s.Name
		if active {
			target = ""
		}
		data.Skills = append(data.Skills, skillChip{s.Name, directoryURL(f.Query, f.Status, target), farsi.Number(s.Count), active})
	}
	if f.Skill != "" && !activeShown {
		// Filtering by a skill nobody lists: still show it so it can be cleared.
		data.Skills = append(data.Skills, skillChip{f.Skill, directoryURL(f.Query, f.Status, ""), farsi.Number(0), true})
	}
	seo := web.SEO{Title: "اعضا", Description: "توسعه‌دهندگان کرمان را بر اساس نام، تخصص یا مهارت پیدا کنید و رزومه‌شان را ببینید."}
	listView.Render(w, web.WithSEO(r, seo), http.StatusOK, "اعضا", "", data, "")
}

func directoryURL(q, status, skill string) string {
	v := url.Values{}
	if q != "" {
		v.Set("q", q)
	}
	if status != "" {
		v.Set("status", status)
	}
	if skill != "" {
		v.Set("skill", skill)
	}
	if len(v) == 0 {
		return "/members"
	}
	return "/members?" + v.Encode()
}

func (h Handler) show(w http.ResponseWriter, r *http.Request) {
	m, ok := h.Members.Get(r.PathValue("username"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	seo := web.SEO{Title: m.Name, Description: summary(m.Headline + " — " + m.Bio)}
	showView.Render(w, web.WithSEO(r, seo), http.StatusOK, m.Name, "", m, "")
}

// summary trims s to a meta-description friendly length on a word boundary.
func summary(s string) string {
	const limit = 160
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	cut := string([]rune(s)[:limit])
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return cut + "…"
}

// avatarImage serves an embedded member avatar. URLs carry a content hash
// (?v=…) so they can be cached for a long time.
func (h Handler) avatarImage(w http.ResponseWriter, r *http.Request) {
	a, ok := h.Members.avatar(r.PathValue("file"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", mime.TypeByExtension(strings.ToLower(path.Ext(a.name))))
	w.Header().Set("ETag", `"`+a.etag+`"`)
	if r.URL.Query().Get("v") == a.etag {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	http.ServeContent(w, r, a.name, time.Time{}, bytes.NewReader(a.data))
}
