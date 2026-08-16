package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"class-homework-api/internal/model"
	"class-homework-api/internal/pkg/auth"
)

func TestListHomeworksHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	repo := &fakeRepo{
		class:  model.Class{ID: 10, TeacherID: 1},
		member: true,
		listHomeworks: []model.Homework{
			{ID: 20, ClassID: 10, Title: "Math", Deadline: time.Now().Add(time.Hour)},
		},
	}
	svc := New(repo, auth.NewTokenManager("test-secret", time.Hour))

	_, err := svc.ListHomeworks(ctx, 2, model.RoleStudent, 10)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ListHomeworks() error = %v, want context.Canceled", err)
	}
}
