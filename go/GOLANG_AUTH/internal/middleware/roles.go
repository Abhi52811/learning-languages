package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func RequireAdmin() gin.HandlerFunc {
	return RoleRequired("admin")
}

func RoleRequired(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		r, exists := GetRole(c)
		if !exists || r != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "forbidden",
			})
			return
		}

		if !strings.EqualFold(r, role) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "forbidden",
			})
			return
		}
		c.Next()
	}
}
