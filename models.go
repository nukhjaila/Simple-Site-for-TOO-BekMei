package main

type Student struct {
	ID        int    `json:"id"`
	FullName  string `json:"full_name"`
	Position  string `json:"position"`
	Company   string `json:"company"`
	CreatedAt string `json:"created_at"`
}

type Course struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	TitleEN     string `json:"title_en,omitempty"`
	Duration    string `json:"duration"`
	Description string `json:"description"`
}

func (c Course) DisplayTitle(lang string) string {
	if lang == "en" && c.TitleEN != "" {
		return c.TitleEN
	}
	return c.Title
}

type Certificate struct {
	ID        int    `json:"id"`
	Number    string `json:"number"`
	StudentID int    `json:"student_id"`
	CourseID  int    `json:"course_id"`
	IssuedAt  string `json:"issued_at"`
	ExpiresAt string `json:"expires_at"`
}

type database struct {
	Students      []Student     `json:"students"`
	Courses       []Course      `json:"courses"`
	Certificates  []Certificate `json:"certificates"`
	NextStudentID int           `json:"next_student_id"`
	NextCourseID  int           `json:"next_course_id"`
	NextCertID    int           `json:"next_cert_id"`
}
