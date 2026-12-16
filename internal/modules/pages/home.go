package pages

import "net/http"

type HomeLink struct {
	ID             int64
	Title, Summary string
}
type HomeData struct {
	Members, Projects, Posts, Events            int
	LatestProjects, LatestPosts, UpcomingEvents []HomeLink
}

func (h Handler) homeList(r *http.Request, query string) ([]HomeLink, error) {
	rows, err := h.DB.QueryContext(r.Context(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []HomeLink
	for rows.Next() {
		var v HomeLink
		if err = rows.Scan(&v.ID, &v.Title, &v.Summary); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}
