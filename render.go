package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"time"
)

var tmpl *template.Template

var funcMap = template.FuncMap{
	"today": func() string { return time.Now().Format("2006-01-02") },
}

func loadTemplates() {
	merged := template.FuncMap{}
	for k, v := range funcMap {
		merged[k] = v
	}
	for k, v := range i18nFuncMap {
		merged[k] = v
	}
	tmpl = template.Must(template.New("").Funcs(merged).ParseGlob("templates/*.html"))
}

type PageData struct {
	Title    string
	Active   string
	Error    string
	Success  string
	Data     interface{}
	Content  template.HTML
	TopBar   DashboardStats
	Greeting string
	DateLine string
	Lang     string
}

func (a *App) render(w http.ResponseWriter, r *http.Request, status int, name string, pd PageData) {
	lang := langFromRequest(r)
	pd.Lang = lang
	pd.TopBar = a.store.DashboardStats(lang)
	pd.Greeting = greetingKey()
	pd.DateLine = time.Now().Format("Mon, Jan 2")

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, name, pd); err != nil {
		log.Printf("template error rendering %s: %v", name, err)
		http.Error(w, "Something went wrong rendering this page.", http.StatusInternalServerError)
		return
	}
	pd.Content = template.HTML(buf.String())

	var page bytes.Buffer
	if err := tmpl.ExecuteTemplate(&page, "layout.html", pd); err != nil {
		log.Printf("template error rendering layout: %v", err)
		http.Error(w, "Something went wrong rendering this page.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	page.WriteTo(w)
}

func (a *App) renderNotFound(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, http.StatusNotFound, "404.html", PageData{Title: "Not Found"})
}

func greetingKey() string {
	h := time.Now().Hour()
	switch {
	case h < 12:
		return "greeting_morning"
	case h < 18:
		return "greeting_afternoon"
	default:
		return "greeting_evening"
	}
}
