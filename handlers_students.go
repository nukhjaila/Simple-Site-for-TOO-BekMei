package main

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type studentsListData struct {
	Students   []Student
	Query      string
	Total      int
	Pagination Pagination
}

func (a *App) handleStudentsList(w http.ResponseWriter, r *http.Request) {
	lang := langFromRequest(r)
	q := r.URL.Query().Get("q")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))

	filtered := a.store.SearchStudents(q)
	query := url.Values{}
	if q != "" {
		query.Set("q", q)
	}
	pageItems, pag := paginate(filtered, page, "/students", query)

	a.render(w, r, http.StatusOK, "students.html", PageData{
		Title:   T(lang, "students_title"),
		Active:  "students",
		Success: r.URL.Query().Get("msg"),
		Data: studentsListData{
			Students:   pageItems,
			Query:      q,
			Total:      len(filtered),
			Pagination: pag,
		},
	})
}

type studentFormData struct {
	Action  string
	Student Student
}

func (a *App) handleStudentNewForm(w http.ResponseWriter, r *http.Request) {
	lang := langFromRequest(r)
	a.render(w, r, http.StatusOK, "student_form.html", PageData{
		Title:  T(lang, "student_form_add_title"),
		Active: "students",
		Data:   studentFormData{Action: "/students/new", Student: Student{}},
	})
}

func studentFromForm(r *http.Request) Student {
	return Student{
		FullName: strings.TrimSpace(r.FormValue("full_name")),
		Position: strings.TrimSpace(r.FormValue("position")),
		Company:  strings.TrimSpace(r.FormValue("company")),
	}
}

func (a *App) handleStudentCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form submission.", http.StatusBadRequest)
		return
	}
	st := studentFromForm(r)
	created, err := a.store.CreateStudent(st)
	if err != nil {
		a.renderStudentFormError(w, r, "/students/new", "student_form_add_title", st, err)
		return
	}
	http.Redirect(w, r, "/students/"+strconv.Itoa(created.ID)+"?msg=flash_student_added", http.StatusSeeOther)
}

func (a *App) handleStudentEditForm(w http.ResponseWriter, r *http.Request) {
	lang := langFromRequest(r)
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		a.renderNotFound(w, r)
		return
	}
	st, ok := a.store.FindStudent(id)
	if !ok {
		a.renderNotFound(w, r)
		return
	}
	a.render(w, r, http.StatusOK, "student_form.html", PageData{
		Title:  T(lang, "student_form_edit_title"),
		Active: "students",
		Data:   studentFormData{Action: "/students/" + r.PathValue("id") + "/edit", Student: st},
	})
}

func (a *App) handleStudentUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		a.renderNotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form submission.", http.StatusBadRequest)
		return
	}
	st := studentFromForm(r)
	updated, err := a.store.UpdateStudent(id, st)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			a.renderNotFound(w, r)
			return
		}
		a.renderStudentFormError(w, r, "/students/"+r.PathValue("id")+"/edit", "student_form_edit_title", st, err)
		return
	}
	http.Redirect(w, r, "/students/"+strconv.Itoa(updated.ID)+"?msg=flash_student_updated", http.StatusSeeOther)
}

func (a *App) renderStudentFormError(w http.ResponseWriter, r *http.Request, action, titleKey string, st Student, err error) {
	lang := langFromRequest(r)
	msg := "err_save_student"
	var ve *ErrValidation
	if errors.As(err, &ve) {
		msg = ve.Msg
	}
	a.render(w, r, http.StatusBadRequest, "student_form.html", PageData{
		Title:  T(lang, titleKey),
		Active: "students",
		Error:  msg,
		Data:   studentFormData{Action: action, Student: st},
	})
}

func (a *App) handleStudentDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		a.renderNotFound(w, r)
		return
	}
	if err := a.store.DeleteStudent(id); err != nil && !errors.Is(err, ErrNotFound) {
		http.Error(w, "Could not delete employee.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/students?msg=flash_student_removed", http.StatusSeeOther)
}

type studentViewData struct {
	Student Student
	Certs   []CertRow
}

func (a *App) handleStudentView(w http.ResponseWriter, r *http.Request) {
	lang := langFromRequest(r)
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		a.renderNotFound(w, r)
		return
	}
	st, ok := a.store.FindStudent(id)
	if !ok {
		a.renderNotFound(w, r)
		return
	}
	a.render(w, r, http.StatusOK, "student_view.html", PageData{
		Title:   st.FullName,
		Active:  "students",
		Success: r.URL.Query().Get("msg"),
		Data: studentViewData{
			Student: st,
			Certs:   a.store.toCertRows(a.store.CertificatesForStudent(id), lang),
		},
	})
}
