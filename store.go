package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed data/seed_data.json
var seedJSON []byte

var ErrNotFound = errors.New("not found")

var ErrInUse = errors.New("record is still in use")

type ErrValidation struct{ Msg string }

func (e *ErrValidation) Error() string { return e.Msg }

type Store struct {
	mu   sync.RWMutex
	path string
	db   database
}

func NewStore(path string) (*Store, error) {
	s := &Store{path: path}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		s.db = seedData()
		if err := s.persistLocked(); err != nil {
			return nil, err
		}
		return s, nil
	}

	if err := json.Unmarshal(data, &s.db); err != nil {
		return nil, err
	}
	if s.db.NextStudentID == 0 {
		s.db.NextStudentID = 1
	}
	if s.db.NextCourseID == 0 {
		s.db.NextCourseID = 1
	}
	if s.db.NextCertID == 0 {
		s.db.NextCertID = 1
	}
	return s, nil
}

func seedData() database {
	var db database
	if err := json.Unmarshal(seedJSON, &db); err != nil {
		panic("seed_data.json is invalid: " + err.Error())
	}
	return db
}

func (s *Store) persistLocked() error {
	data, err := json.MarshalIndent(s.db, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) AllStudents() []Student {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Student, len(s.db.Students))
	copy(out, s.db.Students)
	sort.Slice(out, func(i, j int) bool { return out[i].FullName < out[j].FullName })
	return out
}

func (s *Store) SearchStudents(q string) []Student {
	all := s.AllStudents()
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return all
	}
	var out []Student
	for _, st := range all {
		if strings.Contains(strings.ToLower(st.FullName), q) ||
			strings.Contains(strings.ToLower(st.Company), q) {
			out = append(out, st)
		}
	}
	return out
}

func (s *Store) FindStudent(id int) (Student, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, st := range s.db.Students {
		if st.ID == id {
			return st, true
		}
	}
	return Student{}, false
}

func validateStudent(st Student) error {
	if strings.TrimSpace(st.FullName) == "" {
		return &ErrValidation{"err_full_name_required"}
	}
	return nil
}

func (s *Store) CreateStudent(st Student) (Student, error) {
	if err := validateStudent(st); err != nil {
		return Student{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st.ID = s.db.NextStudentID
	st.CreatedAt = time.Now().Format("2006-01-02")
	s.db.NextStudentID++
	s.db.Students = append(s.db.Students, st)
	if err := s.persistLocked(); err != nil {
		return Student{}, err
	}
	return st, nil
}

func (s *Store) UpdateStudent(id int, upd Student) (Student, error) {
	if err := validateStudent(upd); err != nil {
		return Student{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.db.Students {
		if s.db.Students[i].ID == id {
			upd.ID = id
			upd.CreatedAt = s.db.Students[i].CreatedAt
			s.db.Students[i] = upd
			if err := s.persistLocked(); err != nil {
				return Student{}, err
			}
			return upd, nil
		}
	}
	return Student{}, ErrNotFound
}

func (s *Store) DeleteStudent(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i, st := range s.db.Students {
		if st.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return ErrNotFound
	}
	s.db.Students = append(s.db.Students[:idx], s.db.Students[idx+1:]...)

	kept := s.db.Certificates[:0]
	for _, c := range s.db.Certificates {
		if c.StudentID != id {
			kept = append(kept, c)
		}
	}
	s.db.Certificates = kept
	return s.persistLocked()
}

func (s *Store) AllCourses() []Course {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Course, len(s.db.Courses))
	copy(out, s.db.Courses)
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out
}

func (s *Store) FindCourse(id int) (Course, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.db.Courses {
		if c.ID == id {
			return c, true
		}
	}
	return Course{}, false
}

func validateCourse(c Course) error {
	if strings.TrimSpace(c.Title) == "" {
		return &ErrValidation{"err_course_title_required"}
	}
	return nil
}

func (s *Store) CreateCourse(c Course) (Course, error) {
	if err := validateCourse(c); err != nil {
		return Course{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c.ID = s.db.NextCourseID
	s.db.NextCourseID++
	s.db.Courses = append(s.db.Courses, c)
	if err := s.persistLocked(); err != nil {
		return Course{}, err
	}
	return c, nil
}

func (s *Store) UpdateCourse(id int, upd Course) (Course, error) {
	if err := validateCourse(upd); err != nil {
		return Course{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.db.Courses {
		if s.db.Courses[i].ID == id {
			upd.ID = id
			s.db.Courses[i] = upd
			if err := s.persistLocked(); err != nil {
				return Course{}, err
			}
			return upd, nil
		}
	}
	return Course{}, ErrNotFound
}

func (s *Store) DeleteCourse(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.db.Certificates {
		if c.CourseID == id {
			return ErrInUse
		}
	}
	idx := -1
	for i, c := range s.db.Courses {
		if c.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return ErrNotFound
	}
	s.db.Courses = append(s.db.Courses[:idx], s.db.Courses[idx+1:]...)
	return s.persistLocked()
}

func (s *Store) AllCertificates() []Certificate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Certificate, len(s.db.Certificates))
	copy(out, s.db.Certificates)
	sort.Slice(out, func(i, j int) bool { return out[i].IssuedAt > out[j].IssuedAt })
	return out
}

func (s *Store) RecentCertificates(n int) []Certificate {
	all := s.AllCertificates()
	if len(all) > n {
		return all[:n]
	}
	return all
}

func (s *Store) FindCertificate(id int) (Certificate, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.db.Certificates {
		if c.ID == id {
			return c, true
		}
	}
	return Certificate{}, false
}

func (s *Store) CertificatesForStudent(sid int) []Certificate {
	all := s.AllCertificates()
	var out []Certificate
	for _, c := range all {
		if c.StudentID == sid {
			out = append(out, c)
		}
	}
	return out
}

func (s *Store) CreateCertificate(studentID, courseID int, issuedAt string, validYears int) (Certificate, error) {
	if _, ok := s.FindStudent(studentID); !ok {
		return Certificate{}, &ErrValidation{"err_invalid_student"}
	}
	if _, ok := s.FindCourse(courseID); !ok {
		return Certificate{}, &ErrValidation{"err_invalid_course"}
	}
	issued, err := time.Parse("2006-01-02", issuedAt)
	if err != nil {
		return Certificate{}, &ErrValidation{"err_invalid_date"}
	}
	if validYears <= 0 {
		validYears = 3
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	cert := Certificate{
		ID:        s.db.NextCertID,
		Number:    formatCertNumber(issued.Year(), s.db.NextCertID),
		StudentID: studentID,
		CourseID:  courseID,
		IssuedAt:  issued.Format("2006-01-02"),
		ExpiresAt: issued.AddDate(validYears, 0, 0).Format("2006-01-02"),
	}
	s.db.NextCertID++
	s.db.Certificates = append(s.db.Certificates, cert)
	if err := s.persistLocked(); err != nil {
		return Certificate{}, err
	}
	return cert, nil
}

func (s *Store) DeleteCertificate(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i, c := range s.db.Certificates {
		if c.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return ErrNotFound
	}
	s.db.Certificates = append(s.db.Certificates[:idx], s.db.Certificates[idx+1:]...)
	return s.persistLocked()
}

func (s *Store) SearchCertificates(q string) []Certificate {
	all := s.AllCertificates()
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return all
	}
	var out []Certificate
	for _, c := range all {
		sName := strings.ToLower(s.StudentName(c.StudentID))
		cName := strings.ToLower(s.CourseName(c.CourseID))
		if strings.Contains(strings.ToLower(c.Number), q) ||
			strings.Contains(sName, q) ||
			strings.Contains(cName, q) {
			out = append(out, c)
		}
	}
	return out
}

func (s *Store) StudentName(id int) string {
	if st, ok := s.FindStudent(id); ok {
		return st.FullName
	}
	return "Unknown student"
}

func (s *Store) CourseName(id int) string {
	if c, ok := s.FindCourse(id); ok {
		return c.Title
	}
	return "Unknown course"
}

func (s *Store) CourseNameFor(id int, lang string) string {
	if c, ok := s.FindCourse(id); ok {
		return c.DisplayTitle(lang)
	}
	return "Unknown course"
}

func (s *Store) Counts() (students, courses, certs int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.db.Students), len(s.db.Courses), len(s.db.Certificates)
}

func formatCertNumber(year, id int) string {
	return fmt.Sprintf("BM-%d-%03d", year, id)
}
