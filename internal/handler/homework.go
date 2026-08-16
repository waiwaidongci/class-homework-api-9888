package handler

import (
	"net/http"
	"time"

	"class-homework-api/internal/middleware"
	"class-homework-api/internal/service"

	"github.com/gin-gonic/gin"
)

type HomeworkHandler struct {
	service *service.Service
}

func NewHomeworkHandler(service *service.Service) *HomeworkHandler {
	return &HomeworkHandler{service: service}
}

type createHomeworkRequest struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	Deadline    time.Time `json:"deadline" binding:"required"`
}

func (h *HomeworkHandler) CreateHomework(c *gin.Context) {
	classID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req createHomeworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title and deadline are required"})
		return
	}

	teacherID := middleware.MustUserID(c)
	homework, err := h.service.CreateHomework(
		c.Request.Context(),
		teacherID,
		classID,
		req.Title,
		req.Description,
		req.Deadline,
	)
	if err != nil {
		respondError(c, err)
		return
	}
	respondCreated(c, homework)
}

func (h *HomeworkHandler) ListHomeworks(c *gin.Context) {
	classID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	userID := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	homeworks, err := h.service.ListHomeworks(c.Request.Context(), userID, role, classID)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, gin.H{"homeworks": homeworks})
}

func (h *HomeworkHandler) GetHomework(c *gin.Context) {
	homeworkID, ok := parseIDParam(c, "id")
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
	respondOK(c, homework)
}
