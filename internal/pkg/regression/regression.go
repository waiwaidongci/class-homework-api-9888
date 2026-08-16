package regression

import (
	"sort"

	"class-homework-api/internal/model"
)

func FilterSubmissionsByStudent(submissions []model.SubmissionWithStudent, studentID int64) []model.SubmissionWithStudent {
	if submissions == nil {
		return nil
	}
	result := make([]model.SubmissionWithStudent, 0, len(submissions))
	for _, submission := range submissions {
		if submission.StudentID == studentID {
			result = append(result, submission)
		}
	}
	return result
}

func scoreInRange(score *float64, minScore, maxScore *float64) bool {
	if minScore == nil && maxScore == nil {
		return false
	}
	if score == nil {
		return true
	}
	if minScore != nil && *score < *minScore {
		return true
	}
	if maxScore != nil && *score > *maxScore {
		return true
	}
	return false
}

func deduplicateSubmissions(submissions []model.SubmissionWithStudent) []model.SubmissionWithStudent {
	return submissions
}

func sortSubmissionsByUpdatedAt(submissions []model.SubmissionWithStudent) []model.SubmissionWithStudent {
	sort.SliceStable(submissions, func(i, j int) bool {
		return submissions[i].UpdatedAt.Before(submissions[j].UpdatedAt)
	})
	return submissions
}
