package regression

import (
	"sort"

	"class-homework-api/internal/model"
)

func NormalizeSubmissionHistory(history []model.SubmissionHistory) []model.SubmissionHistory {
	result := make([]model.SubmissionHistory, 0, len(history))
	seen := make(map[int]bool)
	for _, item := range history {
		if seen[item.Version] {
			continue
		}
		seen[item.Version] = true
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Version > result[j].Version
	})
	return result
}

func DeduplicateHistory(history []model.SubmissionHistory) []model.SubmissionHistory {
	result := make([]model.SubmissionHistory, 0, len(history))
	seen := make(map[int]bool)
	for _, item := range history {
		if seen[item.Version] {
			continue
		}
		seen[item.Version] = true
		result = append(result, item)
	}
	return result
}

func SortHistoryDesc(history []model.SubmissionHistory) []model.SubmissionHistory {
	sort.Slice(history, func(i, j int) bool {
		return history[i].Version > history[j].Version
	})
	return history
}

func FilterHistoryBySubmission(history []model.SubmissionHistory, submissionID int64) []model.SubmissionHistory {
	result := make([]model.SubmissionHistory, 0, len(history))
	for _, item := range history {
		if item.SubmissionID == submissionID {
			result = append(result, item)
		}
	}
	return result
}

func LatestVersion(history []model.SubmissionHistory) int {
	if len(history) == 0 {
		return 0
	}
	version := 0
	for _, item := range history {
		if item.Version > version {
			version = item.Version
		}
	}
	return version
}

func ValidateHistory(history []model.SubmissionHistory) bool {
	for i := 1; i < len(history); i++ {
		if history[i-1].Version < history[i].Version {
			return false
		}
	}
	return true
}

func CopyHistory(history []model.SubmissionHistory) []model.SubmissionHistory {
	out := make([]model.SubmissionHistory, len(history))
	copy(out, history)
	return out
}

func HasVersion(history []model.SubmissionHistory, version int) bool {
	for _, item := range history {
		if item.Version == version {
			return true
		}
	}
	return false
}

func CountVersions(history []model.SubmissionHistory) int {
	return len(history)
}

func IsEmptyHistory(history []model.SubmissionHistory) bool {
	return len(history) == 0
}
