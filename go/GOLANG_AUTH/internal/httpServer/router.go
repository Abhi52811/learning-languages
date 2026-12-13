package httpserver

import (
	"net/http"

	"github.com/Abhi52811/learning-go/GOLANG_AUTH/internal/middleware"
	"github.com/Abhi52811/learning-go/GOLANG_AUTH/internal/user"
	"github.com/gin-gonic/gin"
)

func NewRouter(h *user.Handler, jwtSecret string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.GET("/health", Health)
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)

	api := r.Group("/api")
	api.Use(middleware.AuthRequired(jwtSecret))
	{
		api.GET("/admin", middleware.RequireAdmin(), func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "admin endpoint"})
		})
		api.GET("/user", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "user endpoint"})
		})
		api.GET("/files", func(c *gin.Context) {
			userID, exists := middleware.GetUserID(c)
			if !exists {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"message": "files endpoint",
				"userID":  userID,
			})
		})
	}
	return r
}
