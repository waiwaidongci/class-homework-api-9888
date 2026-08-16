package handler

import (
	"net/http"

	"class-homework-api/internal/middleware"
	"class-homework-api/internal/service"

	"github.com/gin-gonic/gin"
)

type SubmissionHandler struct {
	service *service.Service
}

func NewSubmissionHandler(service *service.Service) *SubmissionHandler {
	return &SubmissionHandler{service: service}
}

type submissionRequest struct {
	Content       string `json:"content"`
	AttachmentURL string `json:"attachment_url"`
}

func (h *SubmissionHandler) SubmitHomework(c *gin.Context) {
	homeworkID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req submissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	studentID := middleware.MustUserID(c)
	submission, err := h.service.SubmitHomework(
		c.Request.Context(),
		studentID,
		homeworkID,
		req.Content,
		req.AttachmentURL,
	)
	if err != nil {
		respondError(c, err)
		return
	}
	respondCreated(c, submission)
}

func (h *SubmissionHandler) UpdateSubmission(c *gin.Context) {
	submissionID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req submissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	studentID := middleware.MustUserID(c)
	submission, err := h.service.UpdateSubmission(
		c.Request.Context(),
		studentID,
		submissionID,
		req.Content,
		req.AttachmentURL,
	)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, submission)
}

func (h *SubmissionHandler) GetSubmission(c *gin.Context) {
	submissionID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	userID := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	submission, err := h.service.GetSubmission(c.Request.Context(), userID, role, submissionID)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, submission)
}

func (h *SubmissionHandler) ListSubmissionsByClass(c *gin.Context) {
	classID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	homeworkID, ok := parseOptionalIDQuery(c, "homework_id")
	if !ok {
		return
	}
	minScore, ok := parseOptionalScoreQuery(c, "min_score")
	if !ok {
		return
	}
	maxScore, ok := parseOptionalScoreQuery(c, "max_score")
	if !ok {
		return
	}
	userID := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	submissions, err := h.service.ListSubmissions(
		c.Request.Context(),
		userID,
		role,
		classID,
		homeworkID,
		minScore,
		maxScore,
	)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, gin.H{"submissions": submissions})
}

func (h *SubmissionHandler) ListSubmissionsByHomework(c *gin.Context) {
	homeworkID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	minScore, ok := parseOptionalScoreQuery(c, "min_score")
	if !ok {
		return
	}
	maxScore, ok := parseOptionalScoreQuery(c, "max_score")
	if !ok {
		return
	}
	userID := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	homework, err := h.service.GetHomework(c.Request.Context(), userID, role, homeworkID)
	if err != nil {
		respondError(c, err)
		return
	}
	submissions, err := h.service.ListSubmissions(
		c.Request.Context(),
		userID,
		role,
		homework.ClassID,
		homeworkID,
		minScore,
		maxScore,
	)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, gin.H{"submissions": submissions})
}

func (h *SubmissionHandler) ListSubmissionHistory(c *gin.Context) {
	submissionID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	userID := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	history, err := h.service.ListSubmissionHistory(c.Request.Context(), userID, role, submissionID)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, gin.H{"history": history})
}

type gradeSubmissionRequest struct {
	Score   float64 `json:"score" binding:"required"`
	Comment string  `json:"comment"`
}

func (h *SubmissionHandler) GradeSubmission(c *gin.Context) {
	submissionID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req gradeSubmissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "score is required"})
		return
	}

	teacherID := middleware.MustUserID(c)
	submission, err := h.service.GradeSubmission(
		c.Request.Context(),
		teacherID,
		submissionID,
		req.Score,
		req.Comment,
	)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, submission)
}

func (h *SubmissionHandler) GetHomeworkStats(c *gin.Context) {
	classID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	homeworkID, ok := parseOptionalIDQuery(c, "homework_id")
	if !ok {
		return
	}
	if homeworkID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "homework_id is required"})
		return
	}
	teacherID := middleware.MustUserID(c)
	stats, err := h.service.GetHomeworkStats(c.Request.Context(), teacherID, classID, homeworkID)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, stats)
}
