package router

import (
	"net/http"

	"class-homework-api/internal/handler"
	"class-homework-api/internal/middleware"
	"class-homework-api/internal/pkg/auth"
	"class-homework-api/internal/service"

	"github.com/gin-gonic/gin"
)

func New(service *service.Service, tokenManager *auth.TokenManager) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())

	authHandler := handler.NewAuthHandler(service)
	classHandler := handler.NewClassHandler(service)
	homeworkHandler := handler.NewHomeworkHandler(service)
	submissionHandler := handler.NewSubmissionHandler(service)

	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := engine.Group("/api/v1")
	api.POST("/auth/login", authHandler.Login)

	protected := api.Group("")
	protected.Use(middleware.AuthRequired(tokenManager))
	protected.GET("/me", authHandler.Me)

	protected.POST("/classes", middleware.TeacherRequired(), classHandler.CreateClass)
	protected.GET("/classes", classHandler.ListClasses)
	protected.POST("/classes/:id/students", middleware.TeacherRequired(), classHandler.AddClassMember)
	protected.GET("/classes/:id/students", middleware.TeacherRequired(), classHandler.ListClassStudents)
	protected.POST("/classes/:id/homeworks", middleware.TeacherRequired(), homeworkHandler.CreateHomework)
	protected.GET("/classes/:id/homeworks", homeworkHandler.ListHomeworks)
	protected.GET("/classes/:id/submissions/stats", middleware.TeacherRequired(), submissionHandler.GetHomeworkStats)
	protected.GET("/classes/:id/submissions", middleware.TeacherRequired(), submissionHandler.ListSubmissionsByClass)

	protected.GET("/homeworks/:id", homeworkHandler.GetHomework)
	protected.GET("/homeworks/:id/submissions", submissionHandler.ListSubmissionsByHomework)
	protected.POST("/homeworks/:id/submissions", middleware.RoleRequired("student"), submissionHandler.SubmitHomework)

	protected.GET("/submissions/:id", submissionHandler.GetSubmission)
	protected.GET("/submissions/:id/history", submissionHandler.ListSubmissionHistory)
	protected.PUT("/submissions/:id", middleware.RoleRequired("student"), submissionHandler.UpdateSubmission)
	protected.PATCH("/submissions/:id/grade", middleware.TeacherRequired(), submissionHandler.GradeSubmission)

	return engine
}
