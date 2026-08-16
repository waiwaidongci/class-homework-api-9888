package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"class-homework-api/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) Repository {
	return &postgresRepository{pool: pool}
}

func (r *postgresRepository) GetUserByUsername(ctx context.Context, username string) (model.User, error) {
	var user model.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, username, password_hash, role, display_name, created_at
		FROM users
		WHERE username = $1
	`, username).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Role,
		&user.DisplayName,
		&user.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("get user by username: %w", err)
	}
	return user, nil
}

func (r *postgresRepository) GetUserByID(ctx context.Context, id int64) (model.User, error) {
	var user model.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, username, password_hash, role, display_name, created_at
		FROM users
		WHERE id = $1
	`, id).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Role,
		&user.DisplayName,
		&user.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("get user by id: %w", err)
	}
	return user, nil
}

func (r *postgresRepository) CreateClass(ctx context.Context, teacherID int64, name, description string) (model.Class, error) {
	var class model.Class
	err := r.pool.QueryRow(ctx, `
		INSERT INTO classes (teacher_id, name, description)
		VALUES ($1, $2, $3)
		RETURNING id, teacher_id, name, description, created_at
	`, teacherID, name, description).Scan(
		&class.ID,
		&class.TeacherID,
		&class.Name,
		&class.Description,
		&class.CreatedAt,
	)
	if err != nil {
		return model.Class{}, fmt.Errorf("create class: %w", err)
	}
	return class, nil
}

func (r *postgresRepository) GetClassByID(ctx context.Context, id int64) (model.Class, error) {
	var class model.Class
	err := r.pool.QueryRow(ctx, `
		SELECT id, teacher_id, name, description, created_at
		FROM classes
		WHERE id = $1
	`, id).Scan(
		&class.ID,
		&class.TeacherID,
		&class.Name,
		&class.Description,
		&class.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Class{}, ErrNotFound
	}
	if err != nil {
		return model.Class{}, fmt.Errorf("get class by id: %w", err)
	}
	return class, nil
}

func (r *postgresRepository) ListClassesByTeacher(ctx context.Context, teacherID int64) ([]model.Class, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, teacher_id, name, description, created_at
		FROM classes
		WHERE teacher_id = $1
		ORDER BY created_at DESC
	`, teacherID)
	if err != nil {
		return nil, fmt.Errorf("list classes by teacher: %w", err)
	}
	defer rows.Close()

	classes := make([]model.Class, 0)
	for rows.Next() {
		var class model.Class
		if err := rows.Scan(
			&class.ID,
			&class.TeacherID,
			&class.Name,
			&class.Description,
			&class.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan class: %w", err)
		}
		classes = append(classes, class)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate classes: %w", err)
	}
	return classes, nil
}

func (r *postgresRepository) ListClassesByStudent(ctx context.Context, studentID int64) ([]model.Class, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.id, c.teacher_id, c.name, c.description, c.created_at
		FROM classes c
		JOIN class_members cm ON cm.class_id = c.id
		WHERE cm.student_id = $1
		ORDER BY c.created_at DESC
	`, studentID)
	if err != nil {
		return nil, fmt.Errorf("list classes by student: %w", err)
	}
	defer rows.Close()

	classes := make([]model.Class, 0)
	for rows.Next() {
		var class model.Class
		if err := rows.Scan(
			&class.ID,
			&class.TeacherID,
			&class.Name,
			&class.Description,
			&class.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan class: %w", err)
		}
		classes = append(classes, class)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate classes: %w", err)
	}
	return classes, nil
}

func (r *postgresRepository) ListClassStudents(ctx context.Context, classID int64) ([]model.User, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT u.id, u.username, u.password_hash, u.role, u.display_name, u.created_at
		FROM users u
		JOIN class_members cm ON cm.student_id = u.id
		WHERE cm.class_id = $1
		ORDER BY u.display_name, u.username
	`, classID)
	if err != nil {
		return nil, fmt.Errorf("list class students: %w", err)
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		var user model.User
		if err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.PasswordHash,
			&user.Role,
			&user.DisplayName,
			&user.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan class student: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate class students: %w", err)
	}
	return users, nil
}

func (r *postgresRepository) AddClassMember(ctx context.Context, classID, studentID int64) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO class_members (class_id, student_id)
		VALUES ($1, $2)
		ON CONFLICT (class_id, student_id) DO NOTHING
	`, classID, studentID)
	if err != nil {
		return fmt.Errorf("add class member: %w", err)
	}
	return nil
}

func (r *postgresRepository) IsClassMember(ctx context.Context, classID, studentID int64) (bool, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM class_members WHERE class_id = $1 AND student_id = $2
		)
	`, classID, studentID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check class member: %w", err)
	}
	return exists, nil
}

func (r *postgresRepository) CreateHomework(ctx context.Context, classID, teacherID int64, title, description string, deadline time.Time) (model.Homework, error) {
	var homework model.Homework
	err := r.pool.QueryRow(ctx, `
		INSERT INTO homeworks (class_id, teacher_id, title, description, deadline)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, class_id, teacher_id, title, description, deadline, created_at, updated_at
	`, classID, teacherID, title, description, deadline).Scan(
		&homework.ID,
		&homework.ClassID,
		&homework.TeacherID,
		&homework.Title,
		&homework.Description,
		&homework.Deadline,
		&homework.CreatedAt,
		&homework.UpdatedAt,
	)
	if err != nil {
		return model.Homework{}, fmt.Errorf("create homework: %w", err)
	}
	return homework, nil
}

func (r *postgresRepository) ListHomeworksByClass(ctx context.Context, classID int64) ([]model.Homework, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, class_id, teacher_id, title, description, deadline, created_at, updated_at
		FROM homeworks
		WHERE class_id = $1
		ORDER BY deadline ASC
	`, classID)
	if err != nil {
		return nil, fmt.Errorf("list homeworks by class: %w", err)
	}
	defer rows.Close()

	homeworks := make([]model.Homework, 0)
	for rows.Next() {
		var homework model.Homework
		if err := rows.Scan(
			&homework.ID,
			&homework.ClassID,
			&homework.TeacherID,
			&homework.Title,
			&homework.Description,
			&homework.Deadline,
			&homework.CreatedAt,
			&homework.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan homework: %w", err)
		}
		homeworks = append(homeworks, homework)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate homeworks: %w", err)
	}
	return homeworks, nil
}

func (r *postgresRepository) GetHomeworkByID(ctx context.Context, id int64) (model.Homework, error) {
	var homework model.Homework
	err := r.pool.QueryRow(ctx, `
		SELECT id, class_id, teacher_id, title, description, deadline, created_at, updated_at
		FROM homeworks
		WHERE id = $1
	`, id).Scan(
		&homework.ID,
		&homework.ClassID,
		&homework.TeacherID,
		&homework.Title,
		&homework.Description,
		&homework.Deadline,
		&homework.CreatedAt,
		&homework.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Homework{}, ErrNotFound
	}
	if err != nil {
		return model.Homework{}, fmt.Errorf("get homework by id: %w", err)
	}
	return homework, nil
}

func (r *postgresRepository) CreateSubmission(ctx context.Context, homeworkID, studentID int64, content, attachmentURL string) (model.Submission, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.Submission{}, fmt.Errorf("begin create submission: %w", err)
	}
	defer tx.Rollback(ctx)

	var submission model.Submission
	err = tx.QueryRow(ctx, `
		INSERT INTO submissions (homework_id, student_id, content, attachment_url, version)
		VALUES ($1, $2, $3, $4, 1)
		RETURNING id, homework_id, student_id, content, attachment_url, version,
		          submitted_at, updated_at, score, grade_comment, graded_by, graded_at
	`, homeworkID, studentID, content, attachmentURL).Scan(
		&submission.ID,
		&submission.HomeworkID,
		&submission.StudentID,
		&submission.Content,
		&submission.AttachmentURL,
		&submission.Version,
		&submission.SubmittedAt,
		&submission.UpdatedAt,
		&submission.Score,
		&submission.GradeComment,
		&submission.GradedBy,
		&submission.GradedAt,
	)
	if err != nil {
		return model.Submission{}, fmt.Errorf("insert submission: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO submission_history (submission_id, version, content, attachment_url, submitted_at)
		VALUES ($1, 1, $2, $3, $4)
	`, submission.ID, content, attachmentURL, submission.SubmittedAt); err != nil {
		return model.Submission{}, fmt.Errorf("insert submission history: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Submission{}, fmt.Errorf("commit create submission: %w", err)
	}
	return submission, nil
}

func (r *postgresRepository) UpdateSubmission(ctx context.Context, submissionID, studentID int64, content, attachmentURL string) (model.Submission, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.Submission{}, fmt.Errorf("begin update submission: %w", err)
	}
	defer tx.Rollback(ctx)

	var currentVersion int
	if err := tx.QueryRow(ctx, `
		SELECT version
		FROM submissions
		WHERE id = $1 AND student_id = $2
		FOR UPDATE
	`, submissionID, studentID).Scan(&currentVersion); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Submission{}, ErrNotFound
		}
		return model.Submission{}, fmt.Errorf("lock submission: %w", err)
	}

	nextVersion := currentVersion + 1
	now := time.Now()
	var submission model.Submission
	err = tx.QueryRow(ctx, `
		UPDATE submissions
		SET content = $1,
		    attachment_url = $2,
		    version = $3,
		    updated_at = $4
		WHERE id = $5 AND student_id = $6
		RETURNING id, homework_id, student_id, content, attachment_url, version,
		          submitted_at, updated_at, score, grade_comment, graded_by, graded_at
	`, content, attachmentURL, nextVersion, now, submissionID, studentID).Scan(
		&submission.ID,
		&submission.HomeworkID,
		&submission.StudentID,
		&submission.Content,
		&submission.AttachmentURL,
		&submission.Version,
		&submission.SubmittedAt,
		&submission.UpdatedAt,
		&submission.Score,
		&submission.GradeComment,
		&submission.GradedBy,
		&submission.GradedAt,
	)
	if err != nil {
		return model.Submission{}, fmt.Errorf("update submission: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO submission_history (submission_id, version, content, attachment_url, submitted_at)
		VALUES ($1, $2, $3, $4, $5)
	`, submission.ID, nextVersion, content, attachmentURL, now); err != nil {
		return model.Submission{}, fmt.Errorf("insert updated submission history: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Submission{}, fmt.Errorf("commit update submission: %w", err)
	}
	return submission, nil
}

func (r *postgresRepository) GetSubmissionByID(ctx context.Context, id int64) (model.SubmissionWithStudent, error) {
	var submission model.SubmissionWithStudent
	err := r.pool.QueryRow(ctx, `
		SELECT s.id, s.homework_id, s.student_id, s.content, s.attachment_url, s.version,
		       s.submitted_at, s.updated_at, s.score, s.grade_comment, s.graded_by, s.graded_at,
		       u.username, u.display_name
		FROM submissions s
		JOIN users u ON u.id = s.student_id
		WHERE s.id = $1
	`, id).Scan(
		&submission.ID,
		&submission.HomeworkID,
		&submission.StudentID,
		&submission.Content,
		&submission.AttachmentURL,
		&submission.Version,
		&submission.SubmittedAt,
		&submission.UpdatedAt,
		&submission.Score,
		&submission.GradeComment,
		&submission.GradedBy,
		&submission.GradedAt,
		&submission.StudentUsername,
		&submission.StudentDisplayName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.SubmissionWithStudent{}, ErrNotFound
	}
	if err != nil {
		return model.SubmissionWithStudent{}, fmt.Errorf("get submission by id: %w", err)
	}
	return submission, nil
}

func (r *postgresRepository) GetSubmissionByHomeworkAndStudent(ctx context.Context, homeworkID, studentID int64) (model.Submission, error) {
	var submission model.Submission
	err := r.pool.QueryRow(ctx, `
		SELECT id, homework_id, student_id, content, attachment_url, version,
		       submitted_at, updated_at, score, grade_comment, graded_by, graded_at
		FROM submissions
		WHERE homework_id = $1 AND student_id = $2
	`, homeworkID, studentID).Scan(
		&submission.ID,
		&submission.HomeworkID,
		&submission.StudentID,
		&submission.Content,
		&submission.AttachmentURL,
		&submission.Version,
		&submission.SubmittedAt,
		&submission.UpdatedAt,
		&submission.Score,
		&submission.GradeComment,
		&submission.GradedBy,
		&submission.GradedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Submission{}, ErrNotFound
	}
	if err != nil {
		return model.Submission{}, fmt.Errorf("get submission by homework and student: %w", err)
	}
	return submission, nil
}

func (r *postgresRepository) ListSubmissionsByHomework(ctx context.Context, homeworkID int64, minScore, maxScore *float64) ([]model.SubmissionWithStudent, error) {
	query := `
		SELECT s.id, s.homework_id, s.student_id, s.content, s.attachment_url, s.version,
		       s.submitted_at, s.updated_at, s.score, s.grade_comment, s.graded_by, s.graded_at,
		       u.username, u.display_name
		FROM submissions s
		JOIN users u ON u.id = s.student_id
		WHERE s.homework_id = $1
	`
	args := []any{homeworkID}
	if minScore != nil {
		args = append(args, *minScore)
		query += fmt.Sprintf(" AND s.score >= $%d", len(args))
	}
	if maxScore != nil {
		args = append(args, *maxScore)
		query += fmt.Sprintf(" AND s.score <= $%d", len(args))
	}
	query += " ORDER BY s.updated_at DESC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list submissions by homework: %w", err)
	}
	defer rows.Close()
	return scanSubmissionRows(rows)
}

func (r *postgresRepository) ListOwnSubmissionsByHomework(ctx context.Context, homeworkID, studentID int64, minScore, maxScore *float64) ([]model.SubmissionWithStudent, error) {
	query := `
		SELECT s.id, s.homework_id, s.student_id, s.content, s.attachment_url, s.version,
		       s.submitted_at, s.updated_at, s.score, s.grade_comment, s.graded_by, s.graded_at,
		       u.username, u.display_name
		FROM submissions s
		JOIN users u ON u.id = s.student_id
		WHERE s.homework_id = $1 AND s.student_id = $2
	`
	args := []any{homeworkID, studentID}
	if minScore != nil {
		args = append(args, *minScore)
		query += fmt.Sprintf(" AND s.score >= $%d", len(args))
	}
	if maxScore != nil {
		args = append(args, *maxScore)
		query += fmt.Sprintf(" AND s.score <= $%d", len(args))
	}
	query += " ORDER BY s.updated_at DESC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list own submissions by homework: %w", err)
	}
	defer rows.Close()
	return scanSubmissionRows(rows)
}

func (r *postgresRepository) ListSubmissionsByClassAndHomework(ctx context.Context, classID, homeworkID int64, minScore, maxScore *float64) ([]model.SubmissionWithStudent, error) {
	query := `
		SELECT s.id, s.homework_id, s.student_id, s.content, s.attachment_url, s.version,
		       s.submitted_at, s.updated_at, s.score, s.grade_comment, s.graded_by, s.graded_at,
		       u.username, u.display_name
		FROM submissions s
		JOIN users u ON u.id = s.student_id
		JOIN homeworks h ON h.id = s.homework_id
		WHERE h.class_id = $1
	`
	args := []any{classID}
	if homeworkID != 0 {
		args = append(args, homeworkID)
		query += fmt.Sprintf(" AND s.homework_id = $%d", len(args))
	}
	if minScore != nil {
		args = append(args, *minScore)
		query += fmt.Sprintf(" AND s.score >= $%d", len(args))
	}
	if maxScore != nil {
		args = append(args, *maxScore)
		query += fmt.Sprintf(" AND s.score <= $%d", len(args))
	}
	query += " ORDER BY s.updated_at DESC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list submissions by class and homework: %w", err)
	}
	defer rows.Close()
	return scanSubmissionRows(rows)
}

func scanSubmissionRows(rows pgx.Rows) ([]model.SubmissionWithStudent, error) {
	submissions := make([]model.SubmissionWithStudent, 0)
	for rows.Next() {
		var submission model.SubmissionWithStudent
		if err := rows.Scan(
			&submission.ID,
			&submission.HomeworkID,
			&submission.StudentID,
			&submission.Content,
			&submission.AttachmentURL,
			&submission.Version,
			&submission.SubmittedAt,
			&submission.UpdatedAt,
			&submission.Score,
			&submission.GradeComment,
			&submission.GradedBy,
			&submission.GradedAt,
			&submission.StudentUsername,
			&submission.StudentDisplayName,
		); err != nil {
			return nil, fmt.Errorf("scan submission: %w", err)
		}
		submissions = append(submissions, submission)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate submissions: %w", err)
	}
	return submissions, nil
}

func (r *postgresRepository) ListSubmissionHistory(ctx context.Context, submissionID int64) ([]model.SubmissionHistory, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, submission_id, version, content, attachment_url, submitted_at, created_at
		FROM submission_history
		WHERE submission_id = $1
		ORDER BY version DESC
	`, submissionID)
	if err != nil {
		return nil, fmt.Errorf("list submission history: %w", err)
	}
	defer rows.Close()

	history := make([]model.SubmissionHistory, 0)
	for rows.Next() {
		var item model.SubmissionHistory
		if err := rows.Scan(
			&item.ID,
			&item.SubmissionID,
			&item.Version,
			&item.Content,
			&item.AttachmentURL,
			&item.SubmittedAt,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan submission history: %w", err)
		}
		history = append(history, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate submission history: %w", err)
	}
	return history, nil
}

func (r *postgresRepository) GradeSubmission(ctx context.Context, submissionID, teacherID int64, score float64, comment string) (model.Submission, error) {
	var submission model.Submission
	err := r.pool.QueryRow(ctx, `
		UPDATE submissions
		SET score = $1,
		    grade_comment = $2,
		    graded_by = $3,
		    graded_at = now(),
		    updated_at = now()
		WHERE id = $4
		RETURNING id, homework_id, student_id, content, attachment_url, version,
		          submitted_at, updated_at, score, grade_comment, graded_by, graded_at
	`, score, comment, teacherID, submissionID).Scan(
		&submission.ID,
		&submission.HomeworkID,
		&submission.StudentID,
		&submission.Content,
		&submission.AttachmentURL,
		&submission.Version,
		&submission.SubmittedAt,
		&submission.UpdatedAt,
		&submission.Score,
		&submission.GradeComment,
		&submission.GradedBy,
		&submission.GradedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Submission{}, ErrNotFound
	}
	if err != nil {
		return model.Submission{}, fmt.Errorf("grade submission: %w", err)
	}
	return submission, nil
}

func (r *postgresRepository) GetHomeworkStats(ctx context.Context, classID, homeworkID int64) (model.HomeworkStats, error) {
	var stats model.HomeworkStats
	err := r.pool.QueryRow(ctx, `
		SELECT
			$2::bigint AS homework_id,
			(SELECT count(*) FROM class_members WHERE class_id = $1) AS total_students,
			(
				SELECT count(*)
				FROM submissions s
				JOIN homeworks h ON h.id = s.homework_id
				WHERE h.class_id = $1 AND h.id = $2
			) AS submitted_count,
			(
				SELECT count(*)
				FROM submissions s
				JOIN homeworks h ON h.id = s.homework_id
				WHERE h.class_id = $1 AND h.id = $2 AND s.score IS NOT NULL
			) AS graded_count
	`, classID, homeworkID).Scan(
		&stats.HomeworkID,
		&stats.TotalStudents,
		&stats.SubmittedCount,
		&stats.GradedCount,
	)
	if err != nil {
		return model.HomeworkStats{}, fmt.Errorf("get homework stats: %w", err)
	}
	stats.UnsubmittedCount = stats.TotalStudents - stats.SubmittedCount
	if stats.UnsubmittedCount < 0 {
		stats.UnsubmittedCount = 0
	}
	return stats, nil
}
