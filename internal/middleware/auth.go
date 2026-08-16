package middleware

import (
	"net/http"
	"strings"

	"class-homework-api/internal/pkg/auth"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey   = "auth_user_id"
	ContextUsernameKey = "auth_username"
	ContextRoleKey     = "auth_role"
)

func AuthRequired(tokenManager *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}

		raw := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		claims, err := tokenManager.Parse(raw)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextUsernameKey, claims.Username)
		c.Set(ContextRoleKey, claims.Role)
		c.Next()
	}
}

func TeacherRequired() gin.HandlerFunc {
	return RoleRequired("teacher")
}

func RoleRequired(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		currentRole, _ := c.Get(ContextRoleKey)
		if currentRole != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}

func MustUserID(c *gin.Context) int64 {
	value, _ := c.Get(ContextUserIDKey)
	userID, _ := value.(int64)
	return userID
}

func MustRole(c *gin.Context) string {
	value, _ := c.Get(ContextRoleKey)
	role, _ := value.(string)
	return role
}
