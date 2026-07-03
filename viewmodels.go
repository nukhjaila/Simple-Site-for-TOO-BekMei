package main

import "time"

type CertRow struct {
	Certificate
	StudentName string
	CourseName  string
	StatusLabel string
	StatusClass string
}

func certStatus(expiresAt string) (labelKey, class string) {
	exp, err := time.Parse("2006-01-02", expiresAt)
	if err != nil {
		return "status_unknown", "status-unknown"
	}
	daysLeft := int(time.Until(exp).Hours() / 24)
	switch {
	case daysLeft < 0:
		return "status_expired", "status-expired"
	case daysLeft <= 60:
		return "status_warning", "status-warning"
	default:
		return "status_valid", "status-valid"
	}
}

func (s *Store) toCertRow(c Certificate, lang string) CertRow {
	label, class := certStatus(c.ExpiresAt)
	return CertRow{
		Certificate: c,
		StudentName: s.StudentName(c.StudentID),
		CourseName:  s.CourseNameFor(c.CourseID, lang),
		StatusLabel: label,
		StatusClass: class,
	}
}

func (s *Store) toCertRows(certs []Certificate, lang string) []CertRow {
	rows := make([]CertRow, len(certs))
	for i, c := range certs {
		rows[i] = s.toCertRow(c, lang)
	}
	return rows
}
