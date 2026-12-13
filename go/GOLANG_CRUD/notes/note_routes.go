package notes

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(r *gin.Engine, db *mongo.Database) {
	repo := NewRepo(db)
	handler := NewHandler(repo)

	notes := r.Group("/notes")
	{
		notes.POST("/", handler.CreateNote)
		notes.GET("/", handler.ListNotes)
		notes.GET("/:id", handler.GetNoteByID)
		notes.PUT("/:id", handler.UpdateNote)
		notes.DELETE("/:id", handler.DeleteNote)
	}
}
