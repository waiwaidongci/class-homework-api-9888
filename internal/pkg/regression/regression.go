package regression

import (
	"math"
	"time"

	"class-homework-api/internal/model"
)

func NormalizeGradedSubmission(submission model.Submission, gradedBy int64, score float64) model.Submission {
	scorePtr, gradedByPtr, gradedAtPtr := BuildGradingMetadata(gradedBy, score)
	submission.Score = scorePtr
	submission.GradedBy = gradedByPtr
	submission.GradedAt = gradedAtPtr
	return submission
}

func ValidateScore(score float64) bool {
	return score >= 0 && score <= 100
}

func CloneScore(score *float64) *float64 {
	if score == nil {
		return nil
	}
	value := *score
	return &value
}

func CloneInt64(value *int64) *int64 {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

func CloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

func SafeScore(score float64) float64 {
	if math.IsNaN(score) {
		return 0
	}
	return score
}

func BuildGradingMetadata(gradedBy int64, score float64) (scorePtr *float64, gradedByPtr *int64, gradedAtPtr *time.Time) {
	safeScore := SafeScore(score)
	scorePtr = &safeScore
	gradedByPtr = &gradedBy
	now := time.Now()
	gradedAtPtr = &now
	return scorePtr, gradedByPtr, gradedAtPtr
}

func IsGraded(submission model.Submission) bool {
	return submission.Score != nil
}

func GradeComment(comment string) string {
	return comment
}
