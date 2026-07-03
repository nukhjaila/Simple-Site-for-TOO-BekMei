package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

type certsListData struct {
	Certs      []CertRow
	Query      string
	Total      int
	Pagination Pagination
}

func (a *App) handleCertsList(w http.ResponseWriter, r *http.Request) {
	lang := langFromRequest(r)
	q := r.URL.Query().Get("q")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))

	filtered := a.store.SearchCertificates(q)
	query := url.Values{}
	if q != "" {
		query.Set("q", q)
	}
	pageItems, pag := paginate(filtered, page, "/certificates", query)

	a.render(w, r, http.StatusOK, "certs.html", PageData{
		Title:   T(lang, "certs_title"),
		Active:  "certificates",
		Success: r.URL.Query().Get("msg"),
		Data: certsListData{
			Certs:      a.store.toCertRows(pageItems, lang),
			Query:      q,
			Total:      len(filtered),
			Pagination: pag,
		},
	})
}

type certFormData struct {
	Students []Student
	Courses  []Course
	Lang     string
}

func (a *App) handleCertNewForm(w http.ResponseWriter, r *http.Request) {
	lang := langFromRequest(r)
	a.render(w, r, http.StatusOK, "cert_form.html", PageData{
		Title:  T(lang, "cert_form_title"),
		Active: "certificates",
		Data: certFormData{
			Students: a.store.AllStudents(),
			Courses:  a.store.AllCourses(),
			Lang:     lang,
		},
	})
}

func (a *App) handleCertCreate(w http.ResponseWriter, r *http.Request) {
	lang := langFromRequest(r)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form submission.", http.StatusBadRequest)
		return
	}
	sid, _ := strconv.Atoi(r.FormValue("student_id"))
	cid, _ := strconv.Atoi(r.FormValue("course_id"))
	validYears, _ := strconv.Atoi(r.FormValue("valid_years"))
	issued := r.FormValue("issued_at")

	cert, err := a.store.CreateCertificate(sid, cid, issued, validYears)
	if err != nil {
		msg := "err_issue_cert"
		var ve *ErrValidation
		if errors.As(err, &ve) {
			msg = ve.Msg
		}
		a.render(w, r, http.StatusBadRequest, "cert_form.html", PageData{
			Title:  T(lang, "cert_form_title"),
			Active: "certificates",
			Error:  msg,
			Data: certFormData{
				Students: a.store.AllStudents(),
				Courses:  a.store.AllCourses(),
				Lang:     lang,
			},
		})
		return
	}
	http.Redirect(w, r, "/certificates/"+strconv.Itoa(cert.ID)+"?msg=flash_cert_issued", http.StatusSeeOther)
}

func (a *App) handleCertView(w http.ResponseWriter, r *http.Request) {
	lang := langFromRequest(r)
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		a.renderNotFound(w, r)
		return
	}
	cert, ok := a.store.FindCertificate(id)
	if !ok {
		a.renderNotFound(w, r)
		return
	}
	a.render(w, r, http.StatusOK, "cert_view.html", PageData{
		Title:   cert.Number,
		Active:  "certificates",
		Success: r.URL.Query().Get("msg"),
		Data:    a.store.toCertRow(cert, lang),
	})
}

func (a *App) handleCertDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		a.renderNotFound(w, r)
		return
	}
	if err := a.store.DeleteCertificate(id); err != nil && !errors.Is(err, ErrNotFound) {
		http.Error(w, "Could not delete certificate.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/certificates?msg=flash_cert_removed", http.StatusSeeOther)
}

func (a *App) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	lang := langFromRequest(r)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=certificates.csv")

	bw := bufio.NewWriter(w)
	bw.Write([]byte{0xEF, 0xBB, 0xBF})

	cw := csv.NewWriter(bw)
	cw.Write([]string{
		T(lang, "th_number"), T(lang, "th_student"), T(lang, "th_course"),
		T(lang, "th_issued"), T(lang, "th_expires"), T(lang, "th_status"),
	})
	for _, c := range a.store.toCertRows(a.store.AllCertificates(), lang) {
		cw.Write([]string{c.Number, c.StudentName, c.CourseName, c.IssuedAt, c.ExpiresAt, T(lang, c.StatusLabel)})
	}
	cw.Flush()
	bw.Flush()
}
