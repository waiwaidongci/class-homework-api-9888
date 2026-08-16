package service

import (
	"context"
	"testing"
	"time"

	"class-homework-api/internal/model"
	"class-homework-api/internal/pkg/auth"
)

func TestStudentSubmissionListKeepsOnlyOwnEntries(t *testing.T) {
	repo := &fakeRepo{
		class:    model.Class{ID: 10, TeacherID: 1},
		member:   true,
		homework: model.Homework{ID: 20, ClassID: 10, Deadline: time.Now().Add(time.Hour)},
		submissions: []model.SubmissionWithStudent{
			{Submission: model.Submission{ID: 30, HomeworkID: 20, StudentID: 2, Content: "mine"}},
			{Submission: model.Submission{ID: 31, HomeworkID: 20, StudentID: 3, Content: "other"}},
		},
		ownSubmissions: []model.SubmissionWithStudent{
			{Submission: model.Submission{ID: 30, HomeworkID: 20, StudentID: 2, Content: "mine"}},
		},
	}
	svc := New(repo, auth.NewTokenManager("test-secret", time.Hour))

	got, err := svc.ListSubmissions(context.Background(), 2, model.RoleStudent, 10, 20, nil, nil)
	if err != nil {
		t.Fatalf("ListSubmissions() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("ListSubmissions() returned %d entries, want 1: %#v", len(got), got)
	}
	if got[0].StudentID != 2 || got[0].Content != "mine" {
		t.Fatalf("ListSubmissions() returned unexpected entry: %#v", got[0])
	}
}
