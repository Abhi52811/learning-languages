package server

import (
	"net/http"

	"github.com/Abhi52811/learning-go/GOLANG_CRUD/notes"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupRouter(database *mongo.Database) *gin.Engine {
	// gin.Default() creates an engine with two built-in middlewares: a logger that prints each request,
	// and a recovery step that catches panics so the server doesn't crash.
	r := gin.Default()
	// Define your routes here
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"ok":      true,
			"message": "healthy",
		})
	})

	// Register note routes
	notes.RegisterRoutes(r, database)

	return r
}