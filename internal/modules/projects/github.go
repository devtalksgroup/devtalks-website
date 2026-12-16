package projects

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/platform/githubapi"
	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

func (h Handler) metadata(r *http.Request, i Item) (*githubapi.Metadata, error) {
	var m githubapi.Metadata
	err := h.DB.QueryRowContext(r.Context(), "SELECT full_name,stars,forks,language,license,fetched_at FROM project_github_metadata WHERE project_id=? AND source_url=?", i.ID, i.ExternalURL).Scan(&m.FullName, &m.Stars, &m.Forks, &m.Language, &m.License, &m.FetchedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}
func (h Handler) syncGitHub(w http.ResponseWriter, r *http.Request) {
	i, err := scan(h.DB.QueryRowContext(r.Context(), "SELECT "+columns+joined+" WHERE p.id=? AND p.owner_id=?", r.PathValue("id"), web.User(r).ID))
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	if !i.GitHub {
		http.Error(w, "لینک مستقیم مخزن عمومی GitHub لازم است", 400)
		return
	}
	var fetched int64
	err = h.DB.QueryRowContext(r.Context(), "SELECT fetched_at FROM project_github_metadata WHERE project_id=?", i.ID).Scan(&fetched)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		web.Error(w, err)
		return
	}
	if time.Now().Unix()-fetched < 300 {
		web.Redirect(w, r, "/dashboard/projects")
		return
	}
	// The provider URL is constructed exclusively from validated owner/repository segments.
	m, err := githubapi.Fetch(r.Context(), i.ExternalURL)
	if err != nil {
		http.Error(w, "دریافت اطلاعات مخزن عمومی GitHub ناموفق بود", 502)
		return
	}
	_, err = h.DB.ExecContext(r.Context(), "INSERT INTO project_github_metadata(project_id,source_url,full_name,stars,forks,language,license,fetched_at) SELECT id,external_url,?,?,?,?,?,? FROM projects WHERE id=? AND owner_id=? AND external_url=? ON CONFLICT(project_id) DO UPDATE SET source_url=excluded.source_url,full_name=excluded.full_name,stars=excluded.stars,forks=excluded.forks,language=excluded.language,license=excluded.license,fetched_at=excluded.fetched_at", m.FullName, m.Stars, m.Forks, m.Language, m.License, m.FetchedAt, i.ID, web.User(r).ID, i.ExternalURL)
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/dashboard/projects")
}
