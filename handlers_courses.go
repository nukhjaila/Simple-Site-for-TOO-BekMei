package main

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type coursesListData struct {
	Courses []Course
	Lang    string
}

func (a *App) handleCoursesList(w http.ResponseWriter, r *http.Request) {
	lang := langFromRequest(r)
	a.render(w, r, http.StatusOK, "courses.html", PageData{
		Title:   T(lang, "courses_title"),
		Active:  "courses",
		Success: r.URL.Query().Get("msg"),
		Error:   r.URL.Query().Get("err"),
		Data:    coursesListData{Courses: a.store.AllCourses(), Lang: lang},
	})
}

type courseFormData struct {
	Action string
	Course Course
}

func (a *App) handleCourseNewForm(w http.ResponseWriter, r *http.Request) {
	lang := langFromRequest(r)
	a.render(w, r, http.StatusOK, "course_form.html", PageData{
		Title:  T(lang, "course_form_add_title"),
		Active: "courses",
		Data:   courseFormData{Action: "/courses/new", Course: Course{}},
	})
}

func courseFromForm(r *http.Request) Course {
	return Course{
		Title:       strings.TrimSpace(r.FormValue("title")),
		Duration:    strings.TrimSpace(r.FormValue("duration")),
		Description: strings.TrimSpace(r.FormValue("description")),
	}
}

func (a *App) handleCourseCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form submission.", http.StatusBadRequest)
		return
	}
	c := courseFromForm(r)
	_, err := a.store.CreateCourse(c)
	if err != nil {
		a.renderCourseFormError(w, r, "/courses/new", "course_form_add_title", c, err)
		return
	}
	http.Redirect(w, r, "/courses?msg=flash_course_added", http.StatusSeeOther)
}

func (a *App) handleCourseEditForm(w http.ResponseWriter, r *http.Request) {
	lang := langFromRequest(r)
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		a.renderNotFound(w, r)
		return
	}
	c, ok := a.store.FindCourse(id)
	if !ok {
		a.renderNotFound(w, r)
		return
	}
	a.render(w, r, http.StatusOK, "course_form.html", PageData{
		Title:  T(lang, "course_form_edit_title"),
		Active: "courses",
		Data:   courseFormData{Action: "/courses/" + r.PathValue("id") + "/edit", Course: c},
	})
}

func (a *App) handleCourseUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		a.renderNotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form submission.", http.StatusBadRequest)
		return
	}
	c := courseFromForm(r)
	_, err = a.store.UpdateCourse(id, c)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			a.renderNotFound(w, r)
			return
		}
		a.renderCourseFormError(w, r, "/courses/"+r.PathValue("id")+"/edit", "course_form_edit_title", c, err)
		return
	}
	http.Redirect(w, r, "/courses?msg=flash_course_updated", http.StatusSeeOther)
}

func (a *App) renderCourseFormError(w http.ResponseWriter, r *http.Request, action, titleKey string, c Course, err error) {
	lang := langFromRequest(r)
	msg := "err_save_course"
	var ve *ErrValidation
	if errors.As(err, &ve) {
		msg = ve.Msg
	}
	a.render(w, r, http.StatusBadRequest, "course_form.html", PageData{
		Title:  T(lang, titleKey),
		Active: "courses",
		Error:  msg,
		Data:   courseFormData{Action: action, Course: c},
	})
}

func (a *App) handleCourseDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		a.renderNotFound(w, r)
		return
	}
	if err := a.store.DeleteCourse(id); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			a.renderNotFound(w, r)
		case errors.Is(err, ErrInUse):
			http.Redirect(w, r, "/courses?err=flash_course_in_use", http.StatusSeeOther)
		default:
			http.Error(w, "Could not delete course.", http.StatusInternalServerError)
		}
		return
	}
	http.Redirect(w, r, "/courses?msg=flash_course_removed", http.StatusSeeOther)
}
