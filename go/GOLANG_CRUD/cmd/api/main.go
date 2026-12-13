// config -> db -> router -> run server
// config - load environment variables and configuration settings
// db - connect to the database
// router - set up the HTTP routes
// run server - start the HTTP server

package main

import (
	"log"

	"github.com/Abhi52811/learning-go/GOLANG_CRUD/internal/config"
	"github.com/Abhi52811/learning-go/GOLANG_CRUD/internal/db"
	"github.com/Abhi52811/learning-go/GOLANG_CRUD/internal/server"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to the database
	client, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer func() {
		if err := db.Disconnect(client); err != nil {
			log.Printf("Failed to disconnect from database: %v", err)
		}
	}()
	database := client.Database(cfg.MongoDB)

	// Set up the router
	router := server.SetupRouter(database)

	// Run the server
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
