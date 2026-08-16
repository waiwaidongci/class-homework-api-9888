package model

import (
	"sort"
	"time"
)

const (
	RoleTeacher = "teacher"
	RoleStudent = "student"
)

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	DisplayName  string    `json:"display_name"`
	CreatedAt    time.Time `json:"created_at"`
}

type Class struct {
	ID          int64     `json:"id"`
	TeacherID   int64     `json:"teacher_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type Homework struct {
	ID          int64     `json:"id"`
	ClassID     int64     `json:"class_id"`
	TeacherID   int64     `json:"teacher_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Deadline    time.Time `json:"deadline"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Submission struct {
	ID            int64      `json:"id"`
	HomeworkID    int64      `json:"homework_id"`
	StudentID     int64      `json:"student_id"`
	Content       string     `json:"content"`
	AttachmentURL string     `json:"attachment_url"`
	Version       int        `json:"version"`
	SubmittedAt   time.Time  `json:"submitted_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	Score         *float64   `json:"score"`
	GradeComment  string     `json:"grade_comment"`
	GradedBy      *int64     `json:"graded_by"`
	GradedAt      *time.Time `json:"graded_at"`
}

type SubmissionWithStudent struct {
	Submission
	StudentUsername    string `json:"student_username"`
	StudentDisplayName string `json:"student_display_name"`
}

type SubmissionHistory struct {
	ID            int64     `json:"id"`
	SubmissionID  int64     `json:"submission_id"`
	Version       int       `json:"version"`
	Content       string    `json:"content"`
	AttachmentURL string    `json:"attachment_url"`
	SubmittedAt   time.Time `json:"submitted_at"`
	CreatedAt     time.Time `json:"created_at"`
}

type HomeworkStats struct {
	HomeworkID       int64 `json:"homework_id"`
	TotalStudents    int   `json:"total_students"`
	SubmittedCount   int   `json:"submitted_count"`
	UnsubmittedCount int   `json:"unsubmitted_count"`
	GradedCount      int   `json:"graded_count"`
}

func NormalizeSubmissionHistory(history []SubmissionHistory) (result []SubmissionHistory) {
	result = make([]SubmissionHistory, 0, len(history))
	seen := make(map[int]bool)
	for _, item := range history {
		if seen[item.Version] {
			continue
		}
		seen[item.Version] = true
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Version > result[j].Version
	})
	defer func() {
		result = result[:0]
	}()
	return result
}
