package main

import (
	"strconv"
	"strings"
	"time"
)

type DashboardStats struct {
	Students     int
	Courses      int
	Certificates int

	ValidCerts   int
	ExpiringSoon int
	ExpiredCerts int
	ValidPct     int

	TotalHours int

	CertsThisWeek  int
	CertsThisMonth int

	DaysSinceLastCert int
	StudentsThisMonth int

	Recent       []CertRow
	ExpiringList []CertRow
}

func (s *Store) DashboardStats(lang string) DashboardStats {
	students := s.AllStudents()
	courses := s.AllCourses()
	certs := s.AllCertificates()

	stats := DashboardStats{
		Students:     len(students),
		Courses:      len(courses),
		Certificates: len(certs),
	}

	now := time.Now()
	weekAgo := now.AddDate(0, 0, -7)
	monthAgo := now.AddDate(0, -1, 0)

	hoursByCourse := make(map[int]int, len(courses))
	for _, c := range courses {
		hoursByCourse[c.ID] = parseLeadingHours(c.Duration)
	}

	for _, st := range students {
		if created, err := time.Parse("2006-01-02", st.CreatedAt); err == nil && created.After(monthAgo) {
			stats.StudentsThisMonth++
		}
	}

	var mostRecentIssued time.Time
	var expiring []CertRow

	for _, c := range certs {
		row := s.toCertRow(c, lang)
		switch row.StatusClass {
		case "status-valid":
			stats.ValidCerts++
		case "status-warning":
			stats.ExpiringSoon++
			expiring = append(expiring, row)
		case "status-expired":
			stats.ExpiredCerts++
			expiring = append(expiring, row)
		}

		stats.TotalHours += hoursByCourse[c.CourseID]

		if issued, err := time.Parse("2006-01-02", c.IssuedAt); err == nil {
			if issued.After(weekAgo) {
				stats.CertsThisWeek++
			}
			if issued.After(monthAgo) {
				stats.CertsThisMonth++
			}
			if issued.After(mostRecentIssued) {
				mostRecentIssued = issued
			}
		}
	}

	if stats.Certificates > 0 {
		stats.ValidPct = (stats.ValidCerts * 100) / stats.Certificates
	}

	if mostRecentIssued.IsZero() {
		stats.DaysSinceLastCert = -1
	} else {
		stats.DaysSinceLastCert = int(now.Sub(mostRecentIssued).Hours() / 24)
	}

	stats.Recent = s.toCertRows(s.RecentCertificates(5), lang)
	if len(expiring) > 6 {
		expiring = expiring[:6]
	}
	stats.ExpiringList = expiring

	return stats
}

func parseLeadingHours(duration string) int {
	fields := strings.Fields(duration)
	if len(fields) == 0 {
		return 0
	}
	digits := strings.TrimFunc(fields[0], func(r rune) bool { return r < '0' || r > '9' })
	n, err := strconv.Atoi(digits)
	if err != nil {
		return 0
	}
	return n
}
