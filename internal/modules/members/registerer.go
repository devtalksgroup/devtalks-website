package members

import (
	"database/sql"
	"embed"
	"errors"
	"net/http"
	"strings"

	"github.com/smae1993/kerman_dev_community/internal/platform/storage"
	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

//go:embed views/*.html
var views embed.FS
var listView = web.NewView(views, "views/index.html")
var showView = web.NewView(views, "views/show.html")
var editView = web.NewView(views, "views/edit.html")

// Handler serves the static member directory (/members) from Members and
// the signed-in member's profile editor (/dashboard/profile) from the DB.
// The editor's data is not shown publicly while the directory is static.
type Handler struct {
	DB      *sql.DB
	Images  storage.Images
	Members *Directory
}
type Profile struct {
	ResumeURL                                                                                                                    string
	CreatedAt                                                                                                                    int64
	ID                                                                                                                           int64
	Username, DisplayName, Headline, Bio, Skills, GitHubURL, WebsiteURL, Avatar, LinkedInURL, Experience, Availability, Location string
	Visible                                                                                                                      int
}

func (h Handler) Register(m *http.ServeMux) {
	m.HandleFunc("GET /members", h.index)
	m.HandleFunc("GET /members/{username}", h.show)
	m.HandleFunc("GET /img/members/{file}", h.avatarImage)
	m.HandleFunc("GET /dashboard/profile", web.Require(h.edit))
	m.HandleFunc("POST /dashboard/profile", web.Require(h.save))
	m.HandleFunc("GET /dashboard/profile/avatar", web.Require(h.ownAvatar))
	m.HandleFunc("POST /dashboard/profile/avatar", web.Require(h.uploadAvatar))
	m.HandleFunc("POST /dashboard/profile/avatar/remove", web.Require(h.removeAvatar))
}

const fields = "u.id,u.username,p.display_name,p.headline,p.bio,p.skills,p.github_url,p.website_url,p.visible,p.avatar,p.linkedin_url,p.experience,p.availability,p.location,p.resume_url,u.created_at"

func scan(row interface{ Scan(...any) error }) (Profile, error) {
	var p Profile
	err := row.Scan(&p.ID, &p.Username, &p.DisplayName, &p.Headline, &p.Bio, &p.Skills, &p.GitHubURL, &p.WebsiteURL, &p.Visible, &p.Avatar, &p.LinkedInURL, &p.Experience, &p.Availability, &p.Location, &p.ResumeURL, &p.CreatedAt)
	return p, err
}
func validExperience(v string) bool {
	return v == "" || v == "junior" || v == "mid" || v == "senior" || v == "lead"
}
func validAvailability(v string) bool {
	return v == "" || v == "open" || v == "freelance" || v == "closed"
}
func (h Handler) edit(w http.ResponseWriter, r *http.Request) {
	u := web.User(r)
	p, err := scan(h.DB.QueryRowContext(r.Context(), "SELECT "+fields+" FROM member_profiles p JOIN users u ON u.id=p.user_id WHERE u.id=?", u.ID))
	if errors.Is(err, sql.ErrNoRows) {
		p = Profile{Username: u.Username}
	} else if err != nil {
		web.Error(w, err)
		return
	}
	editView.Render(w, r, 200, "پروفایل من", "member", p, "")
}
func (h Handler) save(w http.ResponseWriter, r *http.Request) {
	u := web.User(r)
	p := Profile{Username: u.Username, DisplayName: strings.TrimSpace(r.PostForm.Get("display_name")), Headline: strings.TrimSpace(r.PostForm.Get("headline")), Bio: strings.TrimSpace(r.PostForm.Get("bio")), Skills: strings.TrimSpace(r.PostForm.Get("skills")), GitHubURL: strings.TrimSpace(r.PostForm.Get("github_url")), WebsiteURL: strings.TrimSpace(r.PostForm.Get("website_url")), LinkedInURL: strings.TrimSpace(r.PostForm.Get("linkedin_url")), Experience: r.PostForm.Get("experience"), Availability: r.PostForm.Get("availability"), Location: strings.TrimSpace(r.PostForm.Get("location")), ResumeURL: strings.TrimSpace(r.PostForm.Get("resume_url"))}
	if r.PostForm.Get("visible") == "1" {
		p.Visible = 1
	}
	if !web.Text(p.DisplayName, 160, true) || !web.Text(p.Headline, 250, false) || !web.Text(p.Bio, 5000, false) || !web.Text(p.Skills, 1000, false) || !web.ValidURL(p.GitHubURL) || !web.ValidURL(p.WebsiteURL) || !web.ValidURL(p.LinkedInURL) || !web.ValidURL(p.ResumeURL) || !validExperience(p.Experience) || !validAvailability(p.Availability) || !web.Text(p.Location, 160, false) {
		editView.Render(w, r, 422, "پروفایل من", "member", p, "مقادیر واردشده معتبر نیست.")
		return
	}
	_, err := h.DB.ExecContext(r.Context(), "INSERT INTO member_profiles(user_id,display_name,headline,bio,skills,github_url,website_url,visible,linkedin_url,experience,availability,location,resume_url) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(user_id) DO UPDATE SET display_name=excluded.display_name,headline=excluded.headline,bio=excluded.bio,skills=excluded.skills,github_url=excluded.github_url,website_url=excluded.website_url,visible=excluded.visible,linkedin_url=excluded.linkedin_url,experience=excluded.experience,availability=excluded.availability,location=excluded.location,resume_url=excluded.resume_url", u.ID, p.DisplayName, p.Headline, p.Bio, p.Skills, p.GitHubURL, p.WebsiteURL, p.Visible, p.LinkedInURL, p.Experience, p.Availability, p.Location, p.ResumeURL)
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/dashboard/profile")
}
func (h Handler) uploadAvatar(w http.ResponseWriter, r *http.Request) {
	f, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "تصویر لازم است", 400)
		return
	}
	defer f.Close()
	if header.Size > 4<<20 {
		http.Error(w, "حداکثر حجم تصویر ۴ مگابایت است", 400)
		return
	}
	name, err := h.Images.Save(f)
	if err != nil {
		http.Error(w, "تصویر معتبر JPEG یا PNG لازم است", 400)
		return
	}
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		_ = h.Images.Remove(name)
		web.Error(w, err)
		return
	}
	defer tx.Rollback()
	u := web.User(r)
	var old string
	err = tx.QueryRowContext(r.Context(), "SELECT avatar FROM member_profiles WHERE user_id=?", u.ID).Scan(&old)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		_ = h.Images.Remove(name)
		web.Error(w, err)
		return
	}
	_, err = tx.ExecContext(r.Context(), "INSERT INTO member_profiles(user_id,display_name,avatar) VALUES(?,?,?) ON CONFLICT(user_id) DO UPDATE SET avatar=excluded.avatar", u.ID, u.Username, name)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		_ = h.Images.Remove(name)
		web.Error(w, err)
		return
	}
	if old != "" {
		_ = h.Images.Remove(old)
	}
	web.Redirect(w, r, "/dashboard/profile")
}
func (h Handler) removeAvatar(w http.ResponseWriter, r *http.Request) {
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer tx.Rollback()
	var old string
	err = tx.QueryRowContext(r.Context(), "SELECT avatar FROM member_profiles WHERE user_id=?", web.User(r).ID).Scan(&old)
	if errors.Is(err, sql.ErrNoRows) {
		web.Redirect(w, r, "/dashboard/profile")
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	_, err = tx.ExecContext(r.Context(), "UPDATE member_profiles SET avatar='' WHERE user_id=?", web.User(r).ID)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	if old != "" {
		_ = h.Images.Remove(old)
	}
	web.Redirect(w, r, "/dashboard/profile")
}
func (h Handler) serveAvatar(w http.ResponseWriter, r *http.Request, name string) {
	path, err := h.Images.Path(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, path)
}
func (h Handler) ownAvatar(w http.ResponseWriter, r *http.Request) {
	var name string
	err := h.DB.QueryRowContext(r.Context(), "SELECT avatar FROM member_profiles WHERE user_id=?", web.User(r).ID).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) || err == nil && name == "" {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	h.serveAvatar(w, r, name)
}
