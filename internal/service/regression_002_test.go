package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"class-homework-api/internal/model"
	"class-homework-api/internal/pkg/auth"
	"class-homework-api/internal/repository"
)

func TestSubmitHomeworkDoesNotMaskRepositoryFailure(t *testing.T) {
	dbErr := errors.New("database unavailable")
	repo := &fakeRepo{
		class:                 model.Class{ID: 10, TeacherID: 1},
		member:                true,
		homework:              model.Homework{ID: 20, ClassID: 10, Deadline: time.Now().Add(time.Hour)},
		existingSubmissionErr: dbErr,
		createdSubmission:     model.Submission{ID: 30, HomeworkID: 20, StudentID: 2, Version: 1},
	}
	svc := New(repo, auth.NewTokenManager("test-secret", time.Hour))

	_, err := svc.SubmitHomework(context.Background(), 2, 20, "answer", "")
	if !errors.Is(err, dbErr) {
		t.Fatalf("SubmitHomework() error = %v, want database error", err)
	}
	if repo.createCalls != 0 {
		t.Fatalf("SubmitHomework() created a submission despite repository error")
	}
}

func TestTeacherListSubmissionsMapsHomeworkNotFound(t *testing.T) {
	repo := &fakeRepo{
		class:       model.Class{ID: 10, TeacherID: 1},
		homeworkErr: repository.ErrNotFound,
	}
	svc := New(repo, auth.NewTokenManager("test-secret", time.Hour))

	_, err := svc.ListSubmissions(context.Background(), 1, model.RoleTeacher, 10, 20, nil, nil)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("ListSubmissions() error = %v, want ErrNotFound", err)
	}
}
