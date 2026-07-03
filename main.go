package main

import (
	"log"
	"net/http"
	"os"
)

type App struct {
	store *Store
}

func main() {
	store, err := NewStore("data/db.json")
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	loadTemplates()

	a := &App{store: store}
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	mux.HandleFunc("GET /{$}", a.handleIndex)

	mux.HandleFunc("GET /students", a.handleStudentsList)
	mux.HandleFunc("GET /students/new", a.handleStudentNewForm)
	mux.HandleFunc("POST /students/new", a.handleStudentCreate)
	mux.HandleFunc("GET /students/{id}", a.handleStudentView)
	mux.HandleFunc("GET /students/{id}/edit", a.handleStudentEditForm)
	mux.HandleFunc("POST /students/{id}/edit", a.handleStudentUpdate)
	mux.HandleFunc("POST /students/{id}/delete", a.handleStudentDelete)

	mux.HandleFunc("GET /courses", a.handleCoursesList)
	mux.HandleFunc("GET /courses/new", a.handleCourseNewForm)
	mux.HandleFunc("POST /courses/new", a.handleCourseCreate)
	mux.HandleFunc("GET /courses/{id}/edit", a.handleCourseEditForm)
	mux.HandleFunc("POST /courses/{id}/edit", a.handleCourseUpdate)
	mux.HandleFunc("POST /courses/{id}/delete", a.handleCourseDelete)

	mux.HandleFunc("GET /certificates", a.handleCertsList)
	mux.HandleFunc("GET /certificates/new", a.handleCertNewForm)
	mux.HandleFunc("POST /certificates/new", a.handleCertCreate)
	mux.HandleFunc("GET /certificates/export", a.handleExportCSV)
	mux.HandleFunc("GET /certificates/{id}", a.handleCertView)
	mux.HandleFunc("POST /certificates/{id}/delete", a.handleCertDelete)

	mux.HandleFunc("GET /lang/{code}", a.handleLangSwitch)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		a.renderNotFound(w, r)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("BekMei server running at http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
