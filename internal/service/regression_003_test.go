package service

import (
	"context"
	"testing"
	"time"

	"class-homework-api/internal/model"
	"class-homework-api/internal/pkg/auth"
)

func TestGradeSubmissionReturnsGradingMetadata(t *testing.T) {
	score := 88.5
	repo := &fakeRepo{
		class:           model.Class{ID: 10, TeacherID: 1},
		submissionByID:  model.SubmissionWithStudent{Submission: model.Submission{ID: 30, HomeworkID: 20, StudentID: 2, Version: 1}},
		homework:        model.Homework{ID: 20, ClassID: 10, Deadline: time.Now().Add(time.Hour)},
		gradeSubmission: model.Submission{ID: 30, HomeworkID: 20, StudentID: 2, Version: 1},
	}
	svc := New(repo, auth.NewTokenManager("test-secret", time.Hour))

	got, err := svc.GradeSubmission(context.Background(), 1, 30, score, "good")
	if err != nil {
		t.Fatalf("GradeSubmission() error = %v", err)
	}
	if got.Score == nil {
		t.Fatal("GradeSubmission() returned nil score")
	}
	if *got.Score != score {
		t.Fatalf("GradeSubmission() score = %v, want %v", *got.Score, score)
	}
	if got.GradedBy == nil || *got.GradedBy != 1 {
		t.Fatalf("GradeSubmission() graded_by = %v, want 1", got.GradedBy)
	}
}
