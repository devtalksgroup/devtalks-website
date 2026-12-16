package web

import (
 "context"
 "net/http"
)
type MenuItem struct{ID int64;Placement,Label,URL string;Position,Enabled int}
type Site struct{Name,Tagline,Description,Accent,Logo,HeroTitle,HeroBody,ContactEmail string;Header,Footer []MenuItem}
type SEO struct{Title,Description string}
const(siteKey contextKey=100+iota;seoKey)
func DefaultSite()Site{return Site{Name:"کرمان دولوپرز",Tagline:"با هم یاد می‌گیریم؛ با هم می‌سازیم.",Description:"انجمن برنامه‌نویسان کرمان؛ یادگیری، ارتباط و ساختن",Accent:"#58a6ff",HeroTitle:"از کرمان، با هم می‌سازیم.",HeroBody:"فضایی برای ارتباط برنامه‌نویسان، اشتراک دانش، پروژه‌های مشترک و رویدادهای تخصصی.",Header:[]MenuItem{{Label:"اعضا",URL:"/members"},{Label:"پروژه‌ها",URL:"/projects"},{Label:"مقالات",URL:"/blog"},{Label:"رویدادها",URL:"/events"},{Label:"درباره ما",URL:"/p/about"}},Footer:[]MenuItem{{Label:"قوانین",URL:"/p/rules"},{Label:"ارتباط با ما",URL:"/contact"}}}}
func WithSite(r *http.Request,s Site)*http.Request{return r.WithContext(context.WithValue(r.Context(),siteKey,s))}
func SiteFrom(r *http.Request)Site{if s,ok:=r.Context().Value(siteKey).(Site);ok{return s};return DefaultSite()}
func WithSEO(r *http.Request,s SEO)*http.Request{return r.WithContext(context.WithValue(r.Context(),seoKey,s))}
func SEOFrom(r *http.Request)SEO{s,_:=r.Context().Value(seoKey).(SEO);return s}
