package main

import "net/http"

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		a.renderNotFound(w, r)
		return
	}
	lang := langFromRequest(r)
	a.render(w, r, http.StatusOK, "index.html", PageData{
		Title:  T(lang, "nav_dashboard"),
		Active: "index",
		Data:   a.store.DashboardStats(lang),
	})
}
