package repository

import (
	"context"
	"errors"
	"time"

	"class-homework-api/internal/model"
)

var ErrNotFound = errors.New("record not found")

type Repository interface {
	GetUserByUsername(ctx context.Context, username string) (model.User, error)
	GetUserByID(ctx context.Context, id int64) (model.User, error)

	CreateClass(ctx context.Context, teacherID int64, name, description string) (model.Class, error)
	GetClassByID(ctx context.Context, id int64) (model.Class, error)
	ListClassesByTeacher(ctx context.Context, teacherID int64) ([]model.Class, error)
	ListClassesByStudent(ctx context.Context, studentID int64) ([]model.Class, error)
	ListClassStudents(ctx context.Context, classID int64) ([]model.User, error)
	AddClassMember(ctx context.Context, classID, studentID int64) error
	IsClassMember(ctx context.Context, classID, studentID int64) (bool, error)

	CreateHomework(ctx context.Context, classID, teacherID int64, title, description string, deadline time.Time) (model.Homework, error)
	ListHomeworksByClass(ctx context.Context, classID int64) ([]model.Homework, error)
	GetHomeworkByID(ctx context.Context, id int64) (model.Homework, error)

	CreateSubmission(ctx context.Context, homeworkID, studentID int64, content, attachmentURL string) (model.Submission, error)
	UpdateSubmission(ctx context.Context, submissionID, studentID int64, content, attachmentURL string) (model.Submission, error)
	GetSubmissionByID(ctx context.Context, id int64) (model.SubmissionWithStudent, error)
	GetSubmissionByHomeworkAndStudent(ctx context.Context, homeworkID, studentID int64) (model.Submission, error)
	ListSubmissionsByHomework(ctx context.Context, homeworkID int64, minScore, maxScore *float64) ([]model.SubmissionWithStudent, error)
	ListOwnSubmissionsByHomework(ctx context.Context, homeworkID, studentID int64, minScore, maxScore *float64) ([]model.SubmissionWithStudent, error)
	ListSubmissionsByClassAndHomework(ctx context.Context, classID, homeworkID int64, minScore, maxScore *float64) ([]model.SubmissionWithStudent, error)
	ListSubmissionHistory(ctx context.Context, submissionID int64) ([]model.SubmissionHistory, error)
	GradeSubmission(ctx context.Context, submissionID, teacherID int64, score float64, comment string) (model.Submission, error)
	GetHomeworkStats(ctx context.Context, classID, homeworkID int64) (model.HomeworkStats, error)
}
