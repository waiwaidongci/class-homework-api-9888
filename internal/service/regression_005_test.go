package service

import (
	"context"
	"testing"
	"time"

	"class-homework-api/internal/model"
	"class-homework-api/internal/pkg/auth"
)

func TestListSubmissionHistoryKeepsAllVersions(t *testing.T) {
	repo := &fakeRepo{
		submissionByID: model.SubmissionWithStudent{Submission: model.Submission{ID: 30, HomeworkID: 20, StudentID: 2}},
		history: []model.SubmissionHistory{
			{ID: 1, SubmissionID: 30, Version: 2, Content: "second"},
			{ID: 2, SubmissionID: 30, Version: 1, Content: "first"},
		},
	}
	svc := New(repo, auth.NewTokenManager("test-secret", time.Hour))

	got, err := svc.ListSubmissionHistory(context.Background(), 2, model.RoleStudent, 30)
	if err != nil {
		t.Fatalf("ListSubmissionHistory() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("ListSubmissionHistory() returned %d entries, want 2: %#v", len(got), got)
	}
	if got[0].Version != 2 || got[1].Version != 1 {
		t.Fatalf("ListSubmissionHistory() versions = %d,%d, want 2,1", got[0].Version, got[1].Version)
	}
}
