package web

import (
 "net/http"
 "strconv"
)
type Pagination struct{Page,Offset,Limit int;Prev,Next string}
func Paginate(r *http.Request,limit int)Pagination{
 page,err:=strconv.Atoi(r.URL.Query().Get("page"))
 if err!=nil||page<1||page>100000{page=1}
 return Pagination{Page:page,Offset:(page-1)*limit,Limit:limit}
}
func(p *Pagination) Links(r *http.Request,more bool){
 link:=func(page int)string{q:=r.URL.Query();q.Set("page",strconv.Itoa(page));return r.URL.Path+"?"+q.Encode()}
 if p.Page>1{p.Prev=link(p.Page-1)}
 if more{p.Next=link(p.Page+1)}
}

// PageList is used by bounded administrative lists without exposing SQL details to views.
type PageList[T any] struct {
 Items []T
 Pagination
}
func ListPage[T any](r *http.Request,p Pagination,items []T) PageList[T] {
 more:=len(items)>p.Limit
 if more {items=items[:p.Limit]}
 p.Links(r,more)
 return PageList[T]{Items:items,Pagination:p}
}
