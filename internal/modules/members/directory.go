package members

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/mail"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/platform/farsi"
	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

// Static member profiles are read from members/<username>.json inside the
// content filesystem (see content/members/README.md). Avatars live in
// members/img/ and are served under avatarPrefix.
const (
	membersDir   = "members"
	imagesDir    = "members/img"
	avatarPrefix = "/img/members/"
	cardSkills   = 4
	topProjects  = 6
	topSkillTags = 8
)

// Accepted collaboration_status values.
const (
	StatusOpen       = "open"
	StatusBusy       = "busy"
	StatusNotLooking = "not_looking"
)

var (
	usernamePattern = regexp.MustCompile(`^[a-z0-9]+(?:[._-][a-z0-9]+)*$`)
	linkKeyPattern  = regexp.MustCompile(`^[a-z0-9_-]+$`)
	yearPattern     = regexp.MustCompile(`^(19|20)[0-9]{2}$`)
	avatarExts      = []string{".jpg", ".jpeg", ".png", ".webp"}
)

// Status describes a collaboration_status value for display.
type Status struct {
	Value, Label string
	Tone         string // badge/tag colour: green, orange or muted
	Dot          string // status-dot modifier
}

var statuses = []Status{
	{StatusOpen, "آماده همکاری", "green", "online"},
	{StatusBusy, "فعلاً مشغول", "orange", "away"},
	{StatusNotLooking, "فعلاً دنبال همکاری نیست", "muted", ""},
}

func statusOf(v string) *Status {
	for i := range statuses {
		if statuses[i].Value == v {
			return &statuses[i]
		}
	}
	return nil
}

// Member is one static profile. Field names follow the JSON schema
// documented in content/members/README.md.
type Member struct {
	Username            string            `json:"username"`
	Name                string            `json:"name"`
	Headline            string            `json:"headline"`
	Avatar              string            `json:"avatar"`
	Location            string            `json:"location"`
	Bio                 string            `json:"bio"`
	CollaborationStatus string            `json:"collaboration_status"`
	Email               string            `json:"email"`
	Languages           []string          `json:"languages"`
	Skills              []string          `json:"skills"`
	SocialLinks         map[string]string `json:"social_links"`
	Experience          []Experience      `json:"experience"`
	Education           []Education       `json:"education"`
	Projects            []Project         `json:"projects"`
	Community           *Community        `json:"community"`

	// Derived once at load time.
	avatarURL string
	links     []Link
	skillKeys []string
	search    string
	joined    string
}

type Experience struct {
	Company    string   `json:"company"`
	Role       string   `json:"role"`
	Activities []string `json:"activities"`
	From       string   `json:"from"`
	To         *string  `json:"to"` // null means "present"
}

type Education struct {
	Degree      string  `json:"degree"`
	Institution string  `json:"institution"`
	From        string  `json:"from"`
	To          *string `json:"to"`
	Details     string  `json:"details"`
}

type Project struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Category    string `json:"category"`
}

type Community struct {
	JoinedAt       string   `json:"joined_at"`
	EventsAttended int      `json:"events_attended"`
	Badges         []string `json:"badges"`
}

// Link is a social link prepared for display.
type Link struct{ Key, Label, Icon, URL, Text string }

// SkillLink is a skill with the directory URL that filters by it.
type SkillLink struct{ Name, URL string }

type platform struct {
	label, icon string
	rank        int
}

var platforms = map[string]platform{
	"github":    {"GitHub", "github", 1},
	"gitlab":    {"GitLab", "git-branch", 2},
	"linkedin":  {"LinkedIn", "briefcase", 3},
	"x":         {"X", "at-sign", 4},
	"twitter":   {"X", "at-sign", 4},
	"telegram":  {"Telegram", "send", 5},
	"instagram": {"Instagram", "link", 6},
	"youtube":   {"YouTube", "video", 7},
	"website":   {"وب‌سایت", "globe", 8},
	"blog":      {"وبلاگ", "book-open", 9},
}

func (m *Member) AvatarURL() string { return m.avatarURL }
func (m *Member) Links() []Link     { return m.links }
func (m *Member) Status() *Status   { return statusOf(m.CollaborationStatus) }
func (m *Member) JoinedLabel() string {
	return m.joined
}

// Initial is the fallback avatar letter.
func (m *Member) Initial() string {
	for _, r := range m.Name {
		return string(r)
	}
	return strings.ToUpper(m.Username[:1])
}

// Palette picks a stable fallback avatar gradient (av-0 … av-5).
func (m *Member) Palette() string {
	sum := 0
	for _, b := range []byte(m.Username) {
		sum += int(b)
	}
	return fmt.Sprintf("av-%d", sum%6)
}

func (m *Member) SkillLinks() []SkillLink {
	out := make([]SkillLink, len(m.Skills))
	for i, s := range m.Skills {
		out[i] = SkillLink{s, skillURL(s)}
	}
	return out
}

func (m *Member) CardSkills() []SkillLink {
	all := m.SkillLinks()
	return all[:min(len(all), cardSkills)]
}

// MoreSkills labels skills hidden from the card, e.g. "+۴".
func (m *Member) MoreSkills() string {
	if n := len(m.Skills) - cardSkills; n > 0 {
		return "+" + farsi.Number(n)
	}
	return ""
}

func (m *Member) FeaturedProjects() []Project { return m.Projects[:min(len(m.Projects), topProjects)] }
func (m *Member) OtherProjects() []Project    { return m.Projects[min(len(m.Projects), topProjects):] }
func (m *Member) ProjectCount() string        { return farsi.Number(len(m.Projects)) }
func (m *Member) OtherProjectCount() string   { return farsi.Number(len(m.OtherProjects())) }

// CoverSkills feeds the decorative code snippet on the profile cover.
func (m *Member) CoverSkills() []string { return m.Skills[:min(len(m.Skills), 3)] }

func (m *Member) EventsAttended() string {
	if m.Community == nil || m.Community.EventsAttended == 0 {
		return ""
	}
	return farsi.Number(m.Community.EventsAttended)
}

func (e Experience) Current() bool  { return e.From != "" && e.To == nil }
func (e Experience) Period() string { return period(e.From, e.To) }
func (e Education) Period() string  { return period(e.From, e.To) }

func period(from string, to *string) string {
	switch {
	case from == "" && to == nil:
		return ""
	case from == "":
		return farsi.Digits(*to)
	case to == nil:
		return farsi.Digits(from) + " — اکنون"
	case *to == from:
		return farsi.Digits(from)
	default:
		return farsi.Digits(from) + " — " + farsi.Digits(*to)
	}
}

// Host is the project link's domain, shown next to the link icon.
func (p Project) Host() string {
	u, err := url.Parse(p.URL)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}

func skillURL(s string) string { return "/members?" + url.Values{"skill": {s}}.Encode() }

// Directory is the loaded, validated set of static members, sorted by name.
type Directory struct {
	list    []*Member
	index   map[string]*Member
	avatars map[string]avatarFile
	skills  []SkillCount
}

type avatarFile struct {
	name string
	data []byte
	etag string
}

// SkillCount is a skill and how many members list it.
type SkillCount struct {
	Name  string
	Count int
}

// Load reads and validates every members/*.json file in fsys. All problems
// are reported together so a contributor can fix them in one pass.
func Load(fsys fs.FS) (*Directory, error) {
	files, err := fs.Glob(fsys, membersDir+"/*.json")
	if err != nil {
		return nil, err
	}
	d := &Directory{index: map[string]*Member{}, avatars: map[string]avatarFile{}}
	var errs []error
	for _, file := range files {
		m, avatar, err := loadMember(fsys, file)
		if err != nil {
			errs = append(errs, fmt.Errorf("content/%s: %w", file, err))
			continue
		}
		d.list = append(d.list, m)
		d.index[m.Username] = m
		if avatar.name != "" {
			d.avatars[avatar.name] = avatar
		}
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	slices.SortFunc(d.list, func(a, b *Member) int {
		if c := farsi.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return strings.Compare(a.Username, b.Username)
	})
	d.skills = countSkills(d.list)
	return d, nil
}

func (d *Directory) All() []*Member {
	if d == nil {
		return nil
	}
	return d.list
}

func (d *Directory) Get(username string) (*Member, bool) {
	if d == nil {
		return nil, false
	}
	m, ok := d.index[username]
	return m, ok
}

func (d *Directory) Usernames() []string {
	var out []string
	for _, m := range d.All() {
		out = append(out, m.Username)
	}
	return out
}

// Skills lists skills by popularity, then name.
func (d *Directory) Skills() []SkillCount {
	if d == nil {
		return nil
	}
	return d.skills
}

func (d *Directory) avatar(name string) (avatarFile, bool) {
	if d == nil {
		return avatarFile{}, false
	}
	a, ok := d.avatars[name]
	return a, ok
}

// Filter narrows the directory. Empty fields match everything.
type Filter struct{ Query, Status, Skill string }

// Search matches every query word against name, username, headline,
// location, bio and skills, ignoring case, ZWNJ and Arabic/Persian letter
// and digit variants.
func (d *Directory) Search(f Filter) []*Member {
	terms := strings.Fields(farsi.Normalize(f.Query))
	skill := farsi.Normalize(f.Skill)
	var out []*Member
	for _, m := range d.All() {
		if f.Status != "" && m.CollaborationStatus != f.Status {
			continue
		}
		if skill != "" && !slices.Contains(m.skillKeys, skill) {
			continue
		}
		if !containsAll(m.search, terms) {
			continue
		}
		out = append(out, m)
	}
	return out
}

func containsAll(haystack string, terms []string) bool {
	for _, t := range terms {
		if !strings.Contains(haystack, t) {
			return false
		}
	}
	return true
}

// countSkills groups skills case-insensitively. Each group is shown with its
// most used spelling; ties prefer the capitalised one ("Go" over "go").
func countSkills(list []*Member) []SkillCount {
	spellings := map[string]map[string]int{}
	for _, m := range list {
		for i, s := range m.Skills {
			k := m.skillKeys[i]
			if spellings[k] == nil {
				spellings[k] = map[string]int{}
			}
			spellings[k][s]++
		}
	}
	out := make([]SkillCount, 0, len(spellings))
	for _, variants := range spellings {
		var c SkillCount
		best := 0
		for name, n := range variants {
			c.Count += n
			if n > best || n == best && name < c.Name {
				c.Name, best = name, n
			}
		}
		out = append(out, c)
	}
	slices.SortStableFunc(out, func(a, b SkillCount) int {
		if a.Count != b.Count {
			return b.Count - a.Count
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out
}

func loadMember(fsys fs.FS, file string) (*Member, avatarFile, error) {
	var none avatarFile
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, none, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var m Member
	if err := dec.Decode(&m); err != nil {
		return nil, none, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, none, errors.New("unexpected data after the JSON object")
	}
	stem := strings.TrimSuffix(path.Base(file), ".json")
	if err := m.validate(stem); err != nil {
		return nil, none, err
	}
	avatar, err := m.resolveAvatar(fsys)
	if err != nil {
		return nil, none, err
	}
	if avatar.name != "" {
		sum := sha256.Sum256(avatar.data)
		avatar.etag = hex.EncodeToString(sum[:4])
		m.avatarURL = avatarPrefix + url.PathEscape(avatar.name) + "?v=" + avatar.etag
	}
	m.prepare()
	return &m, avatar, nil
}

func (m *Member) validate(stem string) error {
	var errs []error
	bad := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }
	required := func(field, v string) {
		if strings.TrimSpace(v) == "" {
			bad("%s is required", field)
		}
	}
	years := func(field, from string, to *string) {
		if from != "" && !yearPattern.MatchString(from) {
			bad("%s.from must be a 4-digit Gregorian year, got %q", field, from)
		}
		if to != nil && !yearPattern.MatchString(*to) {
			bad("%s.to must be a 4-digit Gregorian year or null, got %q", field, *to)
		}
		if from != "" && to != nil && *to < from {
			bad("%s.to (%s) is before from (%s)", field, *to, from)
		}
	}

	required("username", m.Username)
	if m.Username != "" && !usernamePattern.MatchString(m.Username) {
		bad("username %q must use lowercase English letters, digits, '.', '_' or '-'", m.Username)
	}
	if m.Username != stem {
		bad("username %q must match the file name %s.json", m.Username, stem)
	}
	required("name", m.Name)
	required("headline", m.Headline)
	required("bio", m.Bio)
	if m.CollaborationStatus != "" && statusOf(m.CollaborationStatus) == nil {
		bad(`collaboration_status must be "open", "busy" or "not_looking", got %q`, m.CollaborationStatus)
	}
	if m.Email != "" {
		if a, err := mail.ParseAddress(m.Email); err != nil || a.Address != m.Email {
			bad("email %q is not a plain email address", m.Email)
		}
	}
	for i, s := range m.Languages {
		required(fmt.Sprintf("languages[%d]", i), s)
	}
	for i, s := range m.Skills {
		required(fmt.Sprintf("skills[%d]", i), s)
	}
	keys := make([]string, 0, len(m.SocialLinks))
	for k := range m.SocialLinks {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if !linkKeyPattern.MatchString(k) {
			bad("social_links key %q must be a lowercase platform name", k)
		}
		if v := m.SocialLinks[k]; v == "" || !web.ValidURL(v) {
			bad("social_links.%s must be a full http(s) URL, got %q", k, v)
		}
	}
	for i, e := range m.Experience {
		p := fmt.Sprintf("experience[%d]", i)
		required(p+".company", e.Company)
		required(p+".role", e.Role)
		years(p, e.From, e.To)
		for j, a := range e.Activities {
			required(fmt.Sprintf("%s.activities[%d]", p, j), a)
		}
	}
	for i, e := range m.Education {
		p := fmt.Sprintf("education[%d]", i)
		required(p+".degree", e.Degree)
		required(p+".institution", e.Institution)
		years(p, e.From, e.To)
	}
	for i, p := range m.Projects {
		f := fmt.Sprintf("projects[%d]", i)
		required(f+".name", p.Name)
		required(f+".description", p.Description)
		if !web.ValidURL(p.URL) {
			bad("%s.url must be a full http(s) URL, got %q", f, p.URL)
		}
	}
	if c := m.Community; c != nil {
		if c.JoinedAt != "" {
			if t, err := time.Parse(time.DateOnly, c.JoinedAt); err != nil {
				bad("community.joined_at must be YYYY-MM-DD, got %q", c.JoinedAt)
			} else if _, err := farsi.JalaliDate(t); err != nil {
				bad("community.joined_at %q: %v", c.JoinedAt, err)
			}
		}
		if c.EventsAttended < 0 {
			bad("community.events_attended cannot be negative")
		}
		for i, b := range c.Badges {
			required(fmt.Sprintf("community.badges[%d]", i), b)
		}
	}
	return errors.Join(errs...)
}

// resolveAvatar checks the avatar file exists and reads it. Without an
// "avatar" field, members/img/<username>.{jpg,jpeg,png,webp} is picked up
// automatically. A member without any avatar gets a zero avatarFile.
func (m *Member) resolveAvatar(fsys fs.FS) (avatarFile, error) {
	var name string
	var data []byte
	if m.Avatar != "" {
		name = strings.TrimPrefix(m.Avatar, avatarPrefix)
		if name == m.Avatar || name == "" || strings.Contains(name, "/") {
			return avatarFile{}, fmt.Errorf("avatar must be a local path like %s%s.jpg (external images are blocked by the site CSP), got %q", avatarPrefix, m.Username, m.Avatar)
		}
		var err error
		if data, err = fs.ReadFile(fsys, imagesDir+"/"+name); err != nil {
			return avatarFile{}, fmt.Errorf("avatar file content/%s/%s not found", imagesDir, name)
		}
	} else {
		for _, ext := range avatarExts {
			if b, err := fs.ReadFile(fsys, imagesDir+"/"+m.Username+ext); err == nil {
				name, data = m.Username+ext, b
				break
			}
		}
	}
	if name == "" {
		return avatarFile{}, nil
	}
	if !slices.Contains(avatarExts, strings.ToLower(path.Ext(name))) {
		return avatarFile{}, fmt.Errorf("avatar %q must be a .jpg, .png or .webp file", name)
	}
	return avatarFile{name: name, data: data}, nil
}

// prepare sorts the timeline and precomputes display and search fields.
func (m *Member) prepare() {
	slices.SortStableFunc(m.Experience, func(a, b Experience) int {
		if a.Current() != b.Current() {
			if a.Current() {
				return -1
			}
			return 1
		}
		if !a.Current() {
			if c := strings.Compare(deref(b.To), deref(a.To)); c != 0 {
				return c
			}
		}
		return strings.Compare(b.From, a.From)
	})

	for k, v := range m.SocialLinks {
		p, ok := platforms[k]
		if !ok {
			p = platform{strings.ToUpper(k[:1]) + k[1:], "link", 50}
		}
		m.links = append(m.links, Link{Key: k, Label: p.label, Icon: p.icon, URL: v, Text: linkText(v)})
	}
	slices.SortFunc(m.links, func(a, b Link) int {
		ra, rb := rankOf(a.Key), rankOf(b.Key)
		if ra != rb {
			return ra - rb
		}
		return strings.Compare(a.Key, b.Key)
	})

	m.skillKeys = make([]string, len(m.Skills))
	for i, s := range m.Skills {
		m.skillKeys[i] = farsi.Normalize(s)
	}
	m.search = farsi.Normalize(strings.Join(append([]string{m.Name, m.Username, m.Headline, m.Location, m.Bio}, m.Skills...), " "))

	if m.Community != nil && m.Community.JoinedAt != "" {
		t, _ := time.Parse(time.DateOnly, m.Community.JoinedAt)
		m.joined, _ = farsi.JalaliDate(t) // validated in validate
	}
}

func rankOf(key string) int {
	if p, ok := platforms[key]; ok {
		return p.rank
	}
	return 50
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// linkText is a URL without scheme, "www." and trailing slash.
func linkText(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	text := strings.TrimPrefix(u.Hostname(), "www.")
	if p := strings.Trim(u.Path, "/"); p != "" {
		text += "/" + p
	}
	return text
}
