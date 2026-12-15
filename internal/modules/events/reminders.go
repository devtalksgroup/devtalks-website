package events

import (
	"net/http"
	"strconv"

	"github.com/smae1993/kerman_dev_community/internal/modules/notifications"
	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

func (h Handler) smsConsent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	opt := r.PostForm.Get("consent")
	if opt != "0" && opt != "1" {
		http.Error(w, "درخواست نامعتبر", 400)
		return
	}
	res, err := h.Service.DB.ExecContext(r.Context(), "UPDATE event_registrations SET sms_opt_in=? WHERE event_id=? AND user_id=? AND status='registered' AND (?='0' OR EXISTS(SELECT 1 FROM users WHERE id=? AND phone IS NOT NULL AND active=1))", opt, id, web.User(r).ID, opt, web.User(r).ID)
	if err != nil {
		web.Error(w, err)
		return
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		http.Error(w, "برای فعال‌سازی پیامک، حساب دارای شماره تأییدشده لازم است", 409)
		return
	}
	web.Redirect(w, r, eventLink(id))
}
func (h Handler) remind(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err = notifications.QueueEvent(r.Context(), h.Service.DB, id, web.User(r).ID); err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/admin/events/"+strconv.FormatInt(id, 10))
}
