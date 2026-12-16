package events

import (
 "net/http"
 "strings"
 "github.com/smae1993/kerman_dev_community/internal/platform/web"
)
type EventCatalog struct{Items []ViewEvent; Query,Period,Format string; web.Pagination}
func(h Handler)catalog(w http.ResponseWriter,r *http.Request){
 q:=r.URL.Query();d:=EventCatalog{Query:strings.TrimSpace(q.Get("q")),Period:q.Get("period"),Format:q.Get("format"),Pagination:web.Paginate(r,24)}
 if d.Period==""{d.Period="upcoming"}
 if len(d.Query)>160||(d.Period!="upcoming"&&d.Period!="past"&&d.Period!="all")||(d.Format!=""&&d.Format!="in-person"&&d.Format!="online"&&d.Format!="hybrid"){http.Error(w,"فیلتر نامعتبر",400);return}
 where:=" WHERE e.status!='draft' AND (?='' OR e.format=?) AND (e.title LIKE ? OR e.summary LIKE ? OR e.venue LIKE ?)"
 order:=" ORDER BY e.starts_at DESC,e.id DESC"
 switch d.Period{case "upcoming":where+=" AND e.status='published' AND e.ends_at>unixepoch()";order=" ORDER BY e.starts_at ASC,e.id ASC";case "past":where+=" AND (e.ends_at<=unixepoch() OR e.status IN ('completed','cancelled'))"}
 pattern:="%"+d.Query+"%"
 rows,err:=h.Service.DB.QueryContext(r.Context(),"SELECT "+cols+",e.format,COALESCE((SELECT id FROM media_assets WHERE id=e.cover_id AND visibility='public' AND mime='image/jpeg'),0) FROM events e"+where+order+" LIMIT ? OFFSET ?",d.Format,d.Format,pattern,pattern,pattern,d.Limit+1,d.Offset)
 if err!=nil{web.Error(w,err);return};defer rows.Close()
 for rows.Next(){var e ViewEvent;err=rows.Scan(&e.ID,&e.Title,&e.Summary,&e.Body,&e.Venue,&e.StartsAt,&e.EndsAt,&e.RegistrationUntil,&e.Capacity,&e.Status,&e.Registered,&e.Details.Format,&e.Details.CoverID);if err!=nil{web.Error(w,err);return};d.Items=append(d.Items,decorate(e))}
 if err=rows.Err();err!=nil{web.Error(w,err);return}
 more:=len(d.Items)>d.Limit;if more{d.Items=d.Items[:d.Limit]};d.Links(r,more)
 indexView.Render(w,r,200,"رویدادها","",d,"")
}
