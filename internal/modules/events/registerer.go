package events

import (
	"database/sql"
	"embed"
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/smae1993/kerman_dev_community/internal/platform/markdown"
	"github.com/smae1993/kerman_dev_community/internal/platform/storage"
	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

//go:embed views/*.html
var views embed.FS
var indexView = web.NewView(views, "views/index.html")
var showView = web.NewView(views, "views/show.html")
var ownView = web.NewView(views, "views/own.html")
var adminView = web.NewView(views, "views/admin.html")
var editView = web.NewView(views, "views/edit.html")
var manageView = web.NewView(views, "views/manage.html")
var tehran = func() *time.Location {
	l, e := time.LoadLocation("Asia/Tehran")
	if e != nil {
		panic(e)
	}
	return l
}()

type Handler struct {
	Service Service
	Images  storage.Images
}
type Gallery struct {
	ID                int64
	Filename, Caption string
}
type Registration struct {
	UserID           int64
	Username, Status string
}
type ViewEvent struct {
	Event
	Program Program
	Details Details
	Start, End, Deadline, StartInput, EndInput, DeadlineInput, MyStatus string
	Open, CanWait, CanCancel, Waiting, HasPhone, SMSOptIn               bool
	WaitingCount, JobsPending, JobsSent, JobsFailed                     int
	HTML                                                                template.HTML
	Gallery                                                             []Gallery
	Attendees                                                           []Registration
}

const cols = "e.id,e.title,e.summary,e.body,e.venue,e.starts_at,e.ends_at,e.registration_until,e.capacity,e.status,(SELECT count(*) FROM event_registrations r WHERE r.event_id=e.id AND r.status IN ('registered','attended'))"

func scan(row interface{ Scan(...any) error }) (ViewEvent, error) {
	var e ViewEvent
	err := row.Scan(&e.ID, &e.Title, &e.Summary, &e.Body, &e.Venue, &e.StartsAt, &e.EndsAt, &e.RegistrationUntil, &e.Capacity, &e.Status, &e.Registered)
	return decorate(e), err
}
func decorate(e ViewEvent) ViewEvent {
	start := time.Unix(e.StartsAt, 0).In(tehran)
	end := time.Unix(e.EndsAt, 0).In(tehran)
	deadline := time.Unix(e.RegistrationUntil, 0).In(tehran)
	e.Start = start.Format("2006/01/02 15:04")
	e.End = end.Format("2006/01/02 15:04")
	e.Deadline = deadline.Format("2006/01/02 15:04")
	e.StartInput = start.Format("2006-01-02T15:04")
	e.EndInput = end.Format("2006-01-02T15:04")
	e.DeadlineInput = deadline.Format("2006-01-02T15:04")
	now := time.Now().Unix()
	e.Open = e.Status == "published" && e.StartsAt > now && e.RegistrationUntil > now && e.Registered < e.Capacity
	e.CanWait = e.Status == "published" && e.StartsAt > now && e.RegistrationUntil > now && e.Registered >= e.Capacity
	e.CanCancel = e.Status == "published" && e.StartsAt > now
	return e
}
func (h Handler) Register(m *http.ServeMux) {
	h.registerProgram(m)
	h.registerTickets(m)
	m.HandleFunc("GET /events", h.catalog)
	m.HandleFunc("GET /events/{id}", h.show)
	m.HandleFunc("POST /events/{id}/register", web.Require(h.register))
	m.HandleFunc("POST /events/{id}/cancel", web.Require(h.cancel))
	m.HandleFunc("POST /events/{id}/waitlist", web.Require(h.waitlist))
	m.HandleFunc("POST /events/{id}/waitlist/leave", web.Require(h.leaveWaitlist))
	m.HandleFunc("POST /events/{id}/sms-consent", web.Require(h.smsConsent))
	m.HandleFunc("POST /admin/events/{id}/remind", web.Permit("events.manage", h.remind))
	m.HandleFunc("GET /dashboard/events", web.Require(h.own))
	m.HandleFunc("GET /admin/events", web.Permit("events.manage", h.admin))
	m.HandleFunc("GET /admin/events/new", web.Permit("events.manage", h.edit))
	m.HandleFunc("POST /admin/events/new", web.Permit("events.manage", h.save))
	m.HandleFunc("GET /admin/events/{id}/edit", web.Permit("events.manage", h.edit))
	m.HandleFunc("POST /admin/events/{id}/edit", web.Permit("events.manage", h.save))
	m.HandleFunc("GET /admin/events/{id}", web.Permit("events.manage", h.manage))
	m.HandleFunc("POST /admin/events/{id}/gallery", web.Permit("events.manage", h.upload))
	m.HandleFunc("POST /admin/events/{id}/gallery/{image}/delete", web.Permit("events.manage", h.deleteImage))
	m.HandleFunc("POST /admin/events/{id}/checkin/{user}", web.Permit("events.manage", h.checkin))
	m.HandleFunc("GET /media/{name}", h.media)
}
func (h Handler) load(r *http.Request, public bool) (ViewEvent, error) {
	query := "SELECT " + cols + " FROM events e WHERE e.id=?"
	if public {
		query += " AND e.status!='draft'"
	}
	return scan(h.Service.DB.QueryRowContext(r.Context(), query, r.PathValue("id")))
}
func (h Handler) list(r *http.Request, where string, args ...any) ([]ViewEvent, error) {
	return h.listPage(r,where,100,0,args...)
}
func (h Handler) listPage(r *http.Request, where string,limit,offset int,args ...any) ([]ViewEvent,error) {
	args=append(args,limit,offset)
	rows, err := h.Service.DB.QueryContext(r.Context(), "SELECT "+cols+" FROM events e "+where+" ORDER BY e.starts_at DESC,e.id DESC LIMIT ? OFFSET ?", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []ViewEvent
	for rows.Next() {
		e, err := scan(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}
func (h Handler) gallery(r *http.Request, id int64) ([]Gallery, error) {
	rows, err := h.Service.DB.QueryContext(r.Context(), "SELECT id,filename,caption FROM event_gallery WHERE event_id=? ORDER BY id", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Gallery
	for rows.Next() {
		var g Gallery
		if err = rows.Scan(&g.ID, &g.Filename, &g.Caption); err != nil {
			return nil, err
		}
		list = append(list, g)
	}
	return list, rows.Err()
}
func (h Handler) show(w http.ResponseWriter, r *http.Request) {
	e, err := h.load(r, true)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	e.Gallery, err = h.gallery(r, e.ID)
	if err != nil {
		web.Error(w, err)
		return
	}
	if web.User(r).ID != 0 {
		err = h.Service.DB.QueryRowContext(r.Context(), "SELECT status FROM event_registrations WHERE event_id=? AND user_id=?", e.ID, web.User(r).ID).Scan(&e.MyStatus)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			web.Error(w, err)
			return
		}
	}
	if web.User(r).ID != 0 {
		var waiting, phone, consent int
		err = h.Service.DB.QueryRowContext(r.Context(), "SELECT (SELECT count(*) FROM users WHERE id=? AND phone IS NOT NULL),COALESCE((SELECT sms_opt_in FROM event_registrations WHERE event_id=? AND user_id=?),0)", web.User(r).ID, e.ID, web.User(r).ID).Scan(&phone, &consent)
		if err != nil {
			web.Error(w, err)
			return
		}
		e.HasPhone = phone == 1
		e.SMSOptIn = consent == 1
		err = h.Service.DB.QueryRowContext(r.Context(), "SELECT count(*) FROM event_waitlist WHERE event_id=? AND user_id=?", e.ID, web.User(r).ID).Scan(&waiting)
		if err != nil {
			web.Error(w, err)
			return
		}
		e.Waiting = waiting == 1
	}
	e.Details,err=h.loadDetails(r,e.ID,false,e.Status!="cancelled"&&(e.MyStatus=="registered"||e.MyStatus=="attended"||web.User(r).Can("events.manage")));if err!=nil{web.Error(w,err);return}
	e.Program, err = h.loadProgram(r,e.ID,false)
	if err != nil { web.Error(w,err); return }
	e.HTML, err = markdown.Render(e.Body)
	if err != nil {
		web.Error(w, err)
		return
	}
	showView.Render(w,web.WithSEO(r,web.SEO{Title:e.Title,Description:e.Summary}),200,e.Title,"",e,"")
}
func (h Handler) register(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	err = h.Service.Register(r.Context(), id, web.User(r).ID)
	if errors.Is(err, ErrClosed) || errors.Is(err, ErrFull) {
		http.Error(w, err.Error(), 409)
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/events/"+strconv.FormatInt(id, 10))
}
func (h Handler) cancel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	err = h.Service.Cancel(r.Context(), id, web.User(r).ID)
	if errors.Is(err, ErrClosed) {
		http.Error(w, err.Error(), 409)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/events/"+strconv.FormatInt(id, 10))
}
func (h Handler) own(w http.ResponseWriter, r *http.Request) {
	list, err := h.list(r, "WHERE (e.id IN (SELECT event_id FROM event_registrations WHERE user_id=? AND status!='cancelled') OR e.id IN (SELECT event_id FROM event_waitlist WHERE user_id=?)) AND e.status!='draft'", web.User(r).ID, web.User(r).ID)
	if err != nil {
		web.Error(w, err)
		return
	}
	ownView.Render(w, r, 200, "رویدادهای من", "member", list, "")
}
func (h Handler) admin(w http.ResponseWriter, r *http.Request) {
	page:=web.Paginate(r,30)
	list, err := h.listPage(r, "",page.Limit+1,page.Offset)
	if err != nil {
		web.Error(w, err)
		return
	}
	adminView.Render(w, r, 200, "مدیریت رویدادها", "admin", web.ListPage(r,page,list), "")
}
func (h Handler) edit(w http.ResponseWriter, r *http.Request) {
	e := decorate(ViewEvent{Event: Event{StartsAt: time.Now().Add(24 * time.Hour).Unix(), EndsAt: time.Now().Add(26 * time.Hour).Unix(), RegistrationUntil: time.Now().Add(24 * time.Hour).Unix(), Capacity: 50, Status: "draft"}})
	if r.PathValue("id") != "" {
		var err error
		e, err = h.load(r, false)
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			web.Error(w, err)
			return
		}
	}
	editView.Render(w, r, 200, "ویرایش رویداد", "admin", e, "")
}
func (h Handler) save(w http.ResponseWriter, r *http.Request) {
	var e ViewEvent
	e.Title = strings.TrimSpace(r.PostForm.Get("title"))
	e.Summary = strings.TrimSpace(r.PostForm.Get("summary"))
	e.Body = strings.TrimSpace(r.PostForm.Get("body"))
	e.Venue = strings.TrimSpace(r.PostForm.Get("venue"))
	e.Status = r.PostForm.Get("status")
	e.StartInput = r.PostForm.Get("start")
	e.EndInput = r.PostForm.Get("end")
	e.DeadlineInput = r.PostForm.Get("deadline")
	var err error
	if id := r.PathValue("id"); id != "" {
		e.ID, err = strconv.ParseInt(id, 10, 64)
		if err != nil || e.ID <= 0 {
			http.NotFound(w, r)
			return
		}
	}
	start, a := time.ParseInLocation("2006-01-02T15:04", e.StartInput, tehran)
	end, b := time.ParseInLocation("2006-01-02T15:04", e.EndInput, tehran)
	deadline, c := time.ParseInLocation("2006-01-02T15:04", e.DeadlineInput, tehran)
	e.Capacity, err = strconv.Atoi(r.PostForm.Get("capacity"))
	if a != nil || b != nil || c != nil || err != nil || !end.After(start) || deadline.After(start) || e.Capacity < 1 || e.Capacity > 100000 || !web.Text(e.Title, 250, true) || !web.Text(e.Summary, 1500, true) || !web.Text(e.Body, 60000, true) || !web.Text(e.Venue, 500, true) || (e.Status != "draft" && e.Status != "published" && e.Status != "completed" && e.Status != "cancelled") {
		editView.Render(w, r, 422, "ویرایش رویداد", "admin", e, "اطلاعات رویداد معتبر نیست.")
		return
	}
	e.StartsAt = start.Unix()
	e.EndsAt = end.Unix()
	e.RegistrationUntil = deadline.Unix()
	err = h.Service.Save(r.Context(), e.Event, web.User(r).ID)
	if errors.Is(err, ErrCapacity) {
		editView.Render(w, r, 422, "ویرایش رویداد", "admin", e, err.Error())
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/admin/events")
}
func (h Handler) manage(w http.ResponseWriter, r *http.Request) {
	e, err := h.load(r, false)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	e.Gallery, err = h.gallery(r, e.ID)
	if err != nil {
		web.Error(w, err)
		return
	}
	if err = h.Service.DB.QueryRowContext(r.Context(), "SELECT count(*) FROM event_waitlist WHERE event_id=?", e.ID).Scan(&e.WaitingCount); err != nil {
		web.Error(w, err)
		return
	}
	if err = h.Service.DB.QueryRowContext(r.Context(), "SELECT (SELECT count(*) FROM notification_jobs WHERE event_id=? AND status IN ('pending','processing')),(SELECT count(*) FROM notification_jobs WHERE event_id=? AND status='sent'),(SELECT count(*) FROM notification_jobs WHERE event_id=? AND status IN ('failed','skipped'))", e.ID, e.ID, e.ID).Scan(&e.JobsPending, &e.JobsSent, &e.JobsFailed); err != nil {
		web.Error(w, err)
		return
	}
	rows, err := h.Service.DB.QueryContext(r.Context(), "SELECT u.id,u.username,r.status FROM event_registrations r JOIN users u ON u.id=r.user_id WHERE r.event_id=? ORDER BY r.created_at LIMIT 1000", e.ID)
	if err != nil {
		web.Error(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var a Registration
		if err = rows.Scan(&a.UserID, &a.Username, &a.Status); err != nil {
			web.Error(w, err)
			return
		}
		e.Attendees = append(e.Attendees, a)
	}
	if err = rows.Err(); err != nil {
		web.Error(w, err)
		return
	}
	manageView.Render(w, r, 200, "مدیریت "+e.Title, "admin", e, "")
}
func (h Handler) upload(w http.ResponseWriter, r *http.Request) {
	e, err := h.load(r, false)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	if e.Status == "draft" {
		http.Error(w, "برای بارگذاری تصویر ابتدا رویداد را منتشر کنید", 409)
		return
	}
	f, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "تصویر لازم است", 400)
		return
	}
	defer f.Close()
	caption := strings.TrimSpace(r.PostForm.Get("caption"))
	if header.Size > 8<<20 || !web.Text(caption, 400, false) {
		http.Error(w, "حداکثر حجم تصویر ۸ مگابایت است", 400)
		return
	}
	name, err := h.Images.Save(f)
	if err != nil {
		http.Error(w, "تصویر JPEG یا PNG معتبر لازم است", 400)
		return
	}
	_, err = h.Service.DB.ExecContext(r.Context(), "INSERT INTO event_gallery(event_id,filename,caption) VALUES(?,?,?)", e.ID, name, caption)
	if err != nil {
		_ = h.Images.Remove(name)
		web.Error(w, err)
		return
	}
	web.Redirect(w, r, "/admin/events/"+strconv.FormatInt(e.ID, 10))
}
func (h Handler) deleteImage(w http.ResponseWriter, r *http.Request) {
	var name string
	err := h.Service.DB.QueryRowContext(r.Context(), "DELETE FROM event_gallery WHERE id=? AND event_id=? RETURNING filename", r.PathValue("image"), r.PathValue("id")).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	_ = h.Images.Remove(name)
	web.Redirect(w, r, "/admin/events/"+r.PathValue("id"))
}
func (h Handler) media(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	path, err := h.Images.Path(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var found int
	err = h.Service.DB.QueryRowContext(r.Context(), "SELECT 1 FROM event_gallery g JOIN events e ON e.id=g.event_id WHERE g.filename=? AND e.status!='draft'", name).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		web.Error(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, path)
}
func (h Handler) checkin(w http.ResponseWriter, r *http.Request) {
	res, err := h.Service.DB.ExecContext(r.Context(), "UPDATE event_registrations SET status='attended',updated_at=unixepoch() WHERE event_id=? AND user_id=? AND status='registered' AND EXISTS(SELECT 1 FROM events WHERE id=? AND starts_at<=unixepoch() AND status IN ('published','completed'))", r.PathValue("id"), r.PathValue("user"), r.PathValue("id"))
	if err != nil {
		web.Error(w, err)
		return
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		http.Error(w, "ثبت حضور در این وضعیت ممکن نیست", 409)
		return
	}
	web.Redirect(w, r, "/admin/events/"+r.PathValue("id"))
}
