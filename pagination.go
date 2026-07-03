package main

import (
	"net/url"
	"strconv"
)

const pageSize = 20
const pageWindow = 10

type PageLink struct {
	Num    int
	URL    string
	Active bool
}

type Pagination struct {
	Links       []PageLink
	PrevURL     string
	NextURL     string
	HasPrev     bool
	HasNext     bool
	CurrentPage int
	TotalPages  int
	Show        bool
}

func paginate[T any](items []T, page int, basePath string, query url.Values) ([]T, Pagination) {
	total := len(items)
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * pageSize
	end := start + pageSize
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	pageItems := items[start:end]

	linkFor := func(p int) string {
		q := url.Values{}
		for k, v := range query {
			q[k] = v
		}
		q.Set("page", strconv.Itoa(p))
		return basePath + "?" + q.Encode()
	}

	windowStart := ((page - 1) / pageWindow) * pageWindow
	windowEnd := windowStart + pageWindow
	if windowEnd > totalPages {
		windowEnd = totalPages
	}

	var links []PageLink
	for p := windowStart + 1; p <= windowEnd; p++ {
		links = append(links, PageLink{Num: p, URL: linkFor(p), Active: p == page})
	}

	pag := Pagination{
		Links:       links,
		CurrentPage: page,
		TotalPages:  totalPages,
		Show:        totalPages > 1,
	}
	if page > 1 {
		pag.HasPrev = true
		pag.PrevURL = linkFor(page - 1)
	}
	if page < totalPages {
		pag.HasNext = true
		pag.NextURL = linkFor(page + 1)
	}
	return pageItems, pag
}
