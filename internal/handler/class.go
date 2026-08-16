package handler

import (
	"net/http"

	"class-homework-api/internal/middleware"
	"class-homework-api/internal/service"

	"github.com/gin-gonic/gin"
)

type ClassHandler struct {
	service *service.Service
}

func NewClassHandler(service *service.Service) *ClassHandler {
	return &ClassHandler{service: service}
}

type createClassRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

func (h *ClassHandler) CreateClass(c *gin.Context) {
	var req createClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	teacherID := middleware.MustUserID(c)
	class, err := h.service.CreateClass(c.Request.Context(), teacherID, req.Name, req.Description)
	if err != nil {
		respondError(c, err)
		return
	}
	respondCreated(c, class)
}

func (h *ClassHandler) ListClasses(c *gin.Context) {
	userID := middleware.MustUserID(c)
	role := middleware.MustRole(c)
	classes, err := h.service.ListClasses(c.Request.Context(), userID, role)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, gin.H{"classes": classes})
}

type addClassMemberRequest struct {
	StudentID int64 `json:"student_id" binding:"required"`
}

func (h *ClassHandler) AddClassMember(c *gin.Context) {
	classID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req addClassMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "student_id is required"})
		return
	}

	teacherID := middleware.MustUserID(c)
	if err := h.service.AddClassMember(c.Request.Context(), teacherID, classID, req.StudentID); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ClassHandler) ListClassStudents(c *gin.Context) {
	classID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	teacherID := middleware.MustUserID(c)
	students, err := h.service.ListClassStudents(c.Request.Context(), teacherID, classID)
	if err != nil {
		respondError(c, err)
		return
	}
	respondOK(c, gin.H{"students": students})
}
