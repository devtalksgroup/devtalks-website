package blog

import (
	"encoding/xml"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/smae1993/kerman_dev_community/internal/platform/web"
)

type RSS struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel RSSChannel `xml:"channel"`
}
type RSSChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Items       []RSSItem `xml:"item"`
}
type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	Date        string `xml:"pubDate"`
}

func (h Handler) rss(w http.ResponseWriter, r *http.Request) {
	base := strings.TrimRight(h.PublicURL, "/")
	if base == "" {
		base = "http://localhost:8080"
	}
	feed := RSS{Version: "2.0", Channel: RSSChannel{Title: "مقالات انجمن برنامه‌نویسان کرمان", Link: base + "/blog", Description: "آخرین مطالب فنی انجمن"}}
	rows, err := h.DB.QueryContext(r.Context(), "SELECT id,title,summary,updated_at FROM posts WHERE status='published' ORDER BY updated_at DESC LIMIT 30")
	if err != nil {
		web.Error(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id, ts int64
		var item RSSItem
		if err = rows.Scan(&id, &item.Title, &item.Description, &ts); err != nil {
			web.Error(w, err)
			return
		}
		item.Link = base + "/blog/" + strconv.FormatInt(id, 10)
		item.GUID = item.Link
		item.Date = time.Unix(ts, 0).UTC().Format(time.RFC1123Z)
		feed.Channel.Items = append(feed.Channel.Items, item)
	}
	if err = rows.Err(); err != nil {
		web.Error(w, err)
		return
	}
	body, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		web.Error(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Write([]byte(xml.Header))
	w.Write(body)
}
