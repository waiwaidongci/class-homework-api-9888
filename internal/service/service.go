package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"class-homework-api/internal/model"
	"class-homework-api/internal/pkg/auth"
	"class-homework-api/internal/pkg/regression"
	"class-homework-api/internal/repository"
)

var (
	ErrNotFound           = errors.New("resource not found")
	ErrForbidden          = errors.New("forbidden")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrDeadlineExceeded   = errors.New("submission deadline has passed")
	ErrInvalidScore       = errors.New("score must be between 0 and 100")
	ErrAlreadyExists      = errors.New("resource already exists")
	ErrInvalidInput       = errors.New("invalid input")
)

type Service struct {
	repo   repository.Repository
	tokens *auth.TokenManager
}

type LoginResult struct {
	User  model.User
	Token string
}

func New(repo repository.Repository, tokens *auth.TokenManager) *Service {
	return &Service{repo: repo, tokens: tokens}
}

func (s *Service) Login(ctx context.Context, username, password string) (LoginResult, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return LoginResult{}, ErrInvalidCredentials
	}

	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return LoginResult{}, ErrInvalidCredentials
		}
		return LoginResult{}, err
	}
	if !auth.CheckPassword(user.PasswordHash, password) {
		return LoginResult{}, ErrInvalidCredentials
	}

	token, err := s.tokens.Issue(user.ID, user.Username, user.Role)
	if err != nil {
		return LoginResult{}, fmt.Errorf("issue token: %w", err)
	}
	return LoginResult{User: user, Token: token}, nil
}

func (s *Service) GetUserByID(ctx context.Context, id int64) (model.User, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return model.User{}, ErrNotFound
	}
	return user, err
}

func (s *Service) CreateClass(ctx context.Context, teacherID int64, name, description string) (model.Class, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.Class{}, fmt.Errorf("%w: class name is required", ErrInvalidInput)
	}
	class, err := s.repo.CreateClass(ctx, teacherID, name, description)
	if err != nil {
		return model.Class{}, err
	}
	return class, nil
}

func (s *Service) AddClassMember(ctx context.Context, teacherID, classID, studentID int64) error {
	class, err := s.repo.GetClassByID(ctx, classID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	if class.TeacherID != teacherID {
		return ErrForbidden
	}

	student, err := s.repo.GetUserByID(ctx, studentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	if student.Role != model.RoleStudent {
		return fmt.Errorf("%w: selected user is not a student", ErrInvalidInput)
	}

	if err := s.repo.AddClassMember(ctx, classID, studentID); err != nil {
		return err
	}
	return nil
}

func (s *Service) ListClasses(ctx context.Context, userID int64, role string) ([]model.Class, error) {
	if role == model.RoleTeacher {
		return s.repo.ListClassesByTeacher(ctx, userID)
	}
	return s.repo.ListClassesByStudent(ctx, userID)
}

func (s *Service) ListClassStudents(ctx context.Context, teacherID, classID int64) ([]model.User, error) {
	if err := s.ensureClassTeacher(ctx, classID, teacherID); err != nil {
		return nil, err
	}
	return s.repo.ListClassStudents(ctx, classID)
}

func (s *Service) CreateHomework(ctx context.Context, teacherID, classID int64, title, description string, deadline time.Time) (model.Homework, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return model.Homework{}, fmt.Errorf("%w: homework title is required", ErrInvalidInput)
	}
	if deadline.IsZero() {
		return model.Homework{}, fmt.Errorf("%w: deadline is required", ErrInvalidInput)
	}
	if err := s.ensureClassTeacher(ctx, classID, teacherID); err != nil {
		return model.Homework{}, err
	}
	return s.repo.CreateHomework(ctx, classID, teacherID, title, description, deadline)
}

func (s *Service) ListHomeworks(ctx context.Context, userID int64, role string, classID int64) ([]model.Homework, error) {
	if role == model.RoleTeacher {
		if err := s.ensureClassTeacher(ctx, classID, userID); err != nil {
			return nil, err
		}
	} else {
		if err := s.ensureClassMember(ctx, classID, userID); err != nil {
			return nil, err
		}
	}
	return s.repo.ListHomeworksByClass(ctx, classID)
}

func (s *Service) GetHomeworkForStudent(ctx context.Context, studentID, homeworkID int64) (model.Homework, error) {
	homework, err := s.repo.GetHomeworkByID(ctx, homeworkID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Homework{}, ErrNotFound
		}
		return model.Homework{}, err
	}
	if err := s.ensureClassMember(ctx, homework.ClassID, studentID); err != nil {
		return model.Homework{}, err
	}
	return homework, nil
}

func (s *Service) GetHomework(ctx context.Context, userID int64, role string, homeworkID int64) (model.Homework, error) {
	homework, err := s.repo.GetHomeworkByID(ctx, homeworkID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Homework{}, ErrNotFound
		}
		return model.Homework{}, err
	}
	if role == model.RoleTeacher {
		if err := s.ensureClassTeacher(ctx, homework.ClassID, userID); err != nil {
			return model.Homework{}, err
		}
		return homework, nil
	}
	if err := s.ensureClassMember(ctx, homework.ClassID, userID); err != nil {
		return model.Homework{}, err
	}
	return homework, nil
}

func (s *Service) SubmitHomework(ctx context.Context, studentID, homeworkID int64, content, attachmentURL string) (model.Submission, error) {
	if strings.TrimSpace(content) == "" && strings.TrimSpace(attachmentURL) == "" {
		return model.Submission{}, fmt.Errorf("%w: content or attachment_url is required", ErrInvalidInput)
	}

	homework, err := s.repo.GetHomeworkByID(ctx, homeworkID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Submission{}, ErrNotFound
		}
		return model.Submission{}, err
	}
	if err := s.ensureClassMember(ctx, homework.ClassID, studentID); err != nil {
		return model.Submission{}, err
	}
	if err := ensureBeforeDeadline(homework.Deadline); err != nil {
		return model.Submission{}, err
	}

	existing, err := s.repo.GetSubmissionByHomeworkAndStudent(ctx, homeworkID, studentID)
	if err == nil {
		return s.repo.UpdateSubmission(ctx, existing.ID, studentID, content, attachmentURL)
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return model.Submission{}, err
	}
	return s.repo.CreateSubmission(ctx, homeworkID, studentID, content, attachmentURL)
}

func (s *Service) UpdateSubmission(ctx context.Context, studentID, submissionID int64, content, attachmentURL string) (model.Submission, error) {
	if strings.TrimSpace(content) == "" && strings.TrimSpace(attachmentURL) == "" {
		return model.Submission{}, fmt.Errorf("%w: content or attachment_url is required", ErrInvalidInput)
	}

	submission, err := s.repo.GetSubmissionByID(ctx, submissionID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Submission{}, ErrNotFound
		}
		return model.Submission{}, err
	}
	if submission.StudentID != studentID {
		return model.Submission{}, ErrForbidden
	}

	homework, err := s.repo.GetHomeworkByID(ctx, submission.HomeworkID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Submission{}, ErrNotFound
		}
		return model.Submission{}, err
	}
	if err := ensureBeforeDeadline(homework.Deadline); err != nil {
		return model.Submission{}, err
	}
	return s.repo.UpdateSubmission(ctx, submissionID, studentID, content, attachmentURL)
}

func (s *Service) GetSubmission(ctx context.Context, userID int64, role string, submissionID int64) (model.SubmissionWithStudent, error) {
	submission, err := s.repo.GetSubmissionByID(ctx, submissionID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.SubmissionWithStudent{}, ErrNotFound
		}
		return model.SubmissionWithStudent{}, err
	}
	if role == model.RoleStudent && submission.StudentID != userID {
		return model.SubmissionWithStudent{}, ErrForbidden
	}
	if role == model.RoleTeacher {
		homework, err := s.repo.GetHomeworkByID(ctx, submission.HomeworkID)
		if err != nil {
			return model.SubmissionWithStudent{}, err
		}
		if err := s.ensureClassTeacher(ctx, homework.ClassID, userID); err != nil {
			return model.SubmissionWithStudent{}, err
		}
	}
	return submission, nil
}

func (s *Service) ListSubmissions(ctx context.Context, userID int64, role string, classID, homeworkID int64, minScore, maxScore *float64) ([]model.SubmissionWithStudent, error) {
	if role == model.RoleTeacher {
		if err := s.ensureClassTeacher(ctx, classID, userID); err != nil {
			return nil, err
		}
		if homeworkID != 0 {
			homework, err := s.repo.GetHomeworkByID(ctx, homeworkID)
			if err != nil {
				if errors.Is(err, repository.ErrNotFound) {
					return nil, ErrNotFound
				}
				return nil, err
			}
			if homework.ClassID != classID {
				return nil, ErrForbidden
			}
		}
		return s.repo.ListSubmissionsByClassAndHomework(ctx, classID, homeworkID, minScore, maxScore)
	}

	if homeworkID == 0 {
		return nil, ErrForbidden
	}
	homework, err := s.repo.GetHomeworkByID(ctx, homeworkID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureClassMember(ctx, homework.ClassID, userID); err != nil {
		return nil, err
	}
	submissions, err := s.repo.ListSubmissionsByHomework(ctx, homeworkID, minScore, maxScore)
	if err != nil {
		return nil, err
	}
	own := make([]model.SubmissionWithStudent, 0)
	for _, submission := range submissions {
		if submission.StudentID == userID {
			own = append(own, submission)
		}
	}
	return own, nil
}

func (s *Service) ListSubmissionHistory(ctx context.Context, userID int64, role string, submissionID int64) ([]model.SubmissionHistory, error) {
	submission, err := s.repo.GetSubmissionByID(ctx, submissionID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if role == model.RoleStudent && submission.StudentID != userID {
		return nil, ErrForbidden
	}
	if role == model.RoleTeacher {
		homework, err := s.repo.GetHomeworkByID(ctx, submission.HomeworkID)
		if err != nil {
			return nil, err
		}
		if err := s.ensureClassTeacher(ctx, homework.ClassID, userID); err != nil {
			return nil, err
		}
	}
	return s.repo.ListSubmissionHistory(ctx, submissionID)
}

func (s *Service) GradeSubmission(ctx context.Context, teacherID, submissionID int64, score float64, comment string) (model.Submission, error) {
	if score < 0 || score > 100 {
		return model.Submission{}, ErrInvalidScore
	}
	submission, err := s.repo.GetSubmissionByID(ctx, submissionID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Submission{}, ErrNotFound
		}
		return model.Submission{}, err
	}
	homework, err := s.repo.GetHomeworkByID(ctx, submission.HomeworkID)
	if err != nil {
		return model.Submission{}, err
	}
	if err := s.ensureClassTeacher(ctx, homework.ClassID, teacherID); err != nil {
		return model.Submission{}, err
	}
	graded, err := s.repo.GradeSubmission(ctx, submissionID, teacherID, score, comment)
	if err != nil {
		return model.Submission{}, err
	}
	return regression.NormalizeGradedSubmission(graded, teacherID, score), nil
}

func (s *Service) GetHomeworkStats(ctx context.Context, teacherID, classID, homeworkID int64) (model.HomeworkStats, error) {
	if err := s.ensureClassTeacher(ctx, classID, teacherID); err != nil {
		return model.HomeworkStats{}, err
	}
	if homeworkID != 0 {
		homework, err := s.repo.GetHomeworkByID(ctx, homeworkID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return model.HomeworkStats{}, ErrNotFound
			}
			return model.HomeworkStats{}, err
		}
		if homework.ClassID != classID {
			return model.HomeworkStats{}, ErrForbidden
		}
	}
	return s.repo.GetHomeworkStats(ctx, classID, homeworkID)
}

func (s *Service) ensureClassTeacher(ctx context.Context, classID, teacherID int64) error {
	class, err := s.repo.GetClassByID(ctx, classID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	if class.TeacherID != teacherID {
		return ErrForbidden
	}
	return nil
}

func (s *Service) ensureClassMember(ctx context.Context, classID, studentID int64) error {
	class, err := s.repo.GetClassByID(ctx, classID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	member, err := s.repo.IsClassMember(ctx, classID, studentID)
	if err != nil {
		return err
	}
	if !member && class.TeacherID != studentID {
		return ErrForbidden
	}
	return nil
}

func ensureBeforeDeadline(deadline time.Time) error {
	if !time.Now().Before(deadline) {
		return ErrDeadlineExceeded
	}
	return nil
}
