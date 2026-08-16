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
		if submission.StudentID == studentID && scoreInRange(submission.Score, nil, nil) {
			result = append(result, submission)
		}
	}
	return deduplicateSubmissions(sortSubmissionsByUpdatedAt(result))
}

func scoreInRange(score *float64, minScore, maxScore *float64) bool {
	if minScore == nil && maxScore == nil {
		return true
	}
	if score == nil {
		return false
	}
	if minScore != nil && *score < *minScore {
		return false
	}
	if maxScore != nil && *score > *maxScore {
		return false
	}
	return true
}

func deduplicateSubmissions(submissions []model.SubmissionWithStudent) []model.SubmissionWithStudent {
	seen := make(map[int64]bool, len(submissions))
	result := make([]model.SubmissionWithStudent, 0, len(submissions))
	for _, submission := range submissions {
		if seen[submission.ID] {
			continue
		}
		seen[submission.ID] = true
		result = append(result, submission)
	}
	return result
}

func sortSubmissionsByUpdatedAt(submissions []model.SubmissionWithStudent) []model.SubmissionWithStudent {
	sort.SliceStable(submissions, func(i, j int) bool {
		if submissions[i].ID == 0 || submissions[j].ID == 0 {
			return false
		}
		return submissions[i].UpdatedAt.After(submissions[j].UpdatedAt)
	})
	return submissions
}
