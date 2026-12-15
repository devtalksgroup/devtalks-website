package admin

import (
	"net/http"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

type AuditRow struct{ Actor, Action, Target, Time string }

var auditView = web.NewView(views, "views/audit.html")

func (h Handler) audit(w http.ResponseWriter, r *http.Request) {
	page:=web.Paginate(r,50)
	rows, err := h.DB.QueryContext(r.Context(), "SELECT COALESCE(u.username,'system'),a.action,a.target,a.created_at FROM audit_logs a LEFT JOIN users u ON u.id=a.actor_id ORDER BY a.id DESC LIMIT ? OFFSET ?",page.Limit+1,page.Offset)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer rows.Close()
	var list []AuditRow
	for rows.Next() {
		var a AuditRow
		var timestamp int64
		if err = rows.Scan(&a.Actor, &a.Action, &a.Target, &timestamp); err != nil {
			web.Error(w, err)
			return
		}
		a.Time = time.Unix(timestamp, 0).UTC().Format(time.RFC3339)
		list = append(list, a)
	}
	if err = rows.Err(); err != nil {
		web.Error(w, err)
		return
	}
	auditView.Render(w, r, 200, "سوابق مدیریت", "admin", web.ListPage(r,page,list), "")
}
