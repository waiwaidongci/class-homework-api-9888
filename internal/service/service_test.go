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

type fakeRepo struct {
	repository.Repository

	user    model.User
	userErr error

	class    model.Class
	classErr error

	member    bool
	memberErr error

	homework    model.Homework
	homeworkErr error

	listHomeworksCtx context.Context
	listHomeworks    []model.Homework
	listHomeworksErr error

	existingSubmission    model.Submission
	existingSubmissionErr error

	createdSubmission    model.Submission
	createdSubmissionErr error
	createCalls          int

	updatedSubmission    model.Submission
	updatedSubmissionErr error
	updateCalls          int
	updatedContent       string
	updatedAttachment    string

	submissionByID    model.SubmissionWithStudent
	submissionByIDErr error

	submissions    []model.SubmissionWithStudent
	submissionsErr error

	gradeSubmission    model.Submission
	gradeSubmissionErr error
	gradeCalls         int
	lastScore          float64
	lastComment        string
}

func (f *fakeRepo) GetUserByUsername(_ context.Context, _ string) (model.User, error) {
	return f.user, f.userErr
}

func (f *fakeRepo) GetUserByID(_ context.Context, _ int64) (model.User, error) {
	return f.user, f.userErr
}

func (f *fakeRepo) GetClassByID(_ context.Context, _ int64) (model.Class, error) {
	return f.class, f.classErr
}

func (f *fakeRepo) IsClassMember(_ context.Context, _, _ int64) (bool, error) {
	return f.member, f.memberErr
}

func (f *fakeRepo) GetHomeworkByID(_ context.Context, _ int64) (model.Homework, error) {
	return f.homework, f.homeworkErr
}

func (f *fakeRepo) ListHomeworksByClass(ctx context.Context, _ int64) ([]model.Homework, error) {
	f.listHomeworksCtx = ctx
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return f.listHomeworks, f.listHomeworksErr
}

func (f *fakeRepo) GetSubmissionByHomeworkAndStudent(_ context.Context, _, _ int64) (model.Submission, error) {
	return f.existingSubmission, f.existingSubmissionErr
}

func (f *fakeRepo) CreateSubmission(_ context.Context, _, _ int64, _, _ string) (model.Submission, error) {
	f.createCalls++
	return f.createdSubmission, f.createdSubmissionErr
}

func (f *fakeRepo) UpdateSubmission(_ context.Context, _, _ int64, content, attachment string) (model.Submission, error) {
	f.updateCalls++
	f.updatedContent = content
	f.updatedAttachment = attachment
	return f.updatedSubmission, f.updatedSubmissionErr
}

func (f *fakeRepo) GetSubmissionByID(_ context.Context, _ int64) (model.SubmissionWithStudent, error) {
	return f.submissionByID, f.submissionByIDErr
}

func (f *fakeRepo) ListSubmissionsByHomework(_ context.Context, _ int64, _, _ *float64) ([]model.SubmissionWithStudent, error) {
	return f.submissions, f.submissionsErr
}

func (f *fakeRepo) ListSubmissionsByClassAndHomework(_ context.Context, _, _ int64, _, _ *float64) ([]model.SubmissionWithStudent, error) {
	return f.submissions, f.submissionsErr
}

func (f *fakeRepo) GradeSubmission(_ context.Context, _, _ int64, score float64, comment string) (model.Submission, error) {
	f.gradeCalls++
	f.lastScore = score
	f.lastComment = comment
	return f.gradeSubmission, f.gradeSubmissionErr
}

func TestLogin(t *testing.T) {
	hash, err := auth.HashPassword("teacher123")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	repo := &fakeRepo{user: model.User{
		ID:           1,
		Username:     "teacher",
		PasswordHash: hash,
		Role:         model.RoleTeacher,
		DisplayName:  "Demo Teacher",
	}}
	svc := New(repo, auth.NewTokenManager("test-secret", time.Hour))

	result, err := svc.Login(context.Background(), "teacher", "teacher123")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if result.Token == "" {
		t.Fatal("Login() returned an empty token")
	}
	if result.User.ID != 1 || result.User.Role != model.RoleTeacher {
		t.Fatalf("Login() returned unexpected user: %#v", result.User)
	}

	if _, err := svc.Login(context.Background(), "teacher", "wrong"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() with wrong password error = %v, want ErrInvalidCredentials", err)
	}
}

func TestSubmitHomeworkCreatesThenKeepsHistoryOnUpdate(t *testing.T) {
	deadline := time.Now().Add(time.Hour)
	repo := &fakeRepo{
		class:                 model.Class{ID: 10, TeacherID: 1},
		member:                true,
		homework:              model.Homework{ID: 20, ClassID: 10, Deadline: deadline},
		existingSubmissionErr: repository.ErrNotFound,
		createdSubmission:     model.Submission{ID: 30, HomeworkID: 20, StudentID: 2, Version: 1, Content: "first"},
	}
	svc := New(repo, auth.NewTokenManager("test-secret", time.Hour))

	first, err := svc.SubmitHomework(context.Background(), 2, 20, "first", "")
	if err != nil {
		t.Fatalf("SubmitHomework() first call error = %v", err)
	}
	if first.Version != 1 || repo.createCalls != 1 {
		t.Fatalf("first submission = %#v, createCalls = %d", first, repo.createCalls)
	}

	repo.existingSubmission = model.Submission{ID: 30, HomeworkID: 20, StudentID: 2, Version: 1}
	repo.existingSubmissionErr = nil
	repo.updatedSubmission = model.Submission{ID: 30, HomeworkID: 20, StudentID: 2, Version: 2, Content: "second"}

	second, err := svc.SubmitHomework(context.Background(), 2, 20, "second", "https://example.com/a.pdf")
	if err != nil {
		t.Fatalf("SubmitHomework() second call error = %v", err)
	}
	if second.Version != 2 || repo.updateCalls != 1 {
		t.Fatalf("second submission = %#v, updateCalls = %d", second, repo.updateCalls)
	}
	if repo.updatedContent != "second" || repo.updatedAttachment != "https://example.com/a.pdf" {
		t.Fatalf("update args = %q %q", repo.updatedContent, repo.updatedAttachment)
	}
}

func TestSubmitHomeworkRejectsAfterDeadline(t *testing.T) {
	repo := &fakeRepo{
		class:                 model.Class{ID: 10, TeacherID: 1},
		member:                true,
		homework:              model.Homework{ID: 20, ClassID: 10, Deadline: time.Now().Add(-time.Minute)},
		existingSubmissionErr: repository.ErrNotFound,
	}
	svc := New(repo, auth.NewTokenManager("test-secret", time.Hour))

	_, err := svc.SubmitHomework(context.Background(), 2, 20, "late", "")
	if !errors.Is(err, ErrDeadlineExceeded) {
		t.Fatalf("SubmitHomework() error = %v, want ErrDeadlineExceeded", err)
	}
	if repo.createCalls != 0 || repo.updateCalls != 0 {
		t.Fatalf("deadline rejection still wrote submission: createCalls=%d updateCalls=%d", repo.createCalls, repo.updateCalls)
	}
}

func TestCreateHomeworkRejectsNonOwner(t *testing.T) {
	repo := &fakeRepo{
		class: model.Class{ID: 10, TeacherID: 1},
	}
	svc := New(repo, auth.NewTokenManager("test-secret", time.Hour))

	_, err := svc.CreateHomework(context.Background(), 2, 10, "Math", "desc", time.Now().Add(time.Hour))
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("CreateHomework() error = %v, want ErrForbidden", err)
	}
}

func TestGradeSubmissionRejectsInvalidScore(t *testing.T) {
	repo := &fakeRepo{}
	svc := New(repo, auth.NewTokenManager("test-secret", time.Hour))

	_, err := svc.GradeSubmission(context.Background(), 1, 30, -1, "bad")
	if !errors.Is(err, ErrInvalidScore) {
		t.Fatalf("GradeSubmission() error = %v, want ErrInvalidScore", err)
	}
	if repo.gradeCalls != 0 {
		t.Fatalf("GradeSubmission() called repository with invalid score")
	}
}
