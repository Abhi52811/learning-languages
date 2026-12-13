package main

import (
	"log"
	"net/http"
	"time"
	"context"

	"github.com/Abhi52811/learning-go/GOLANG_AUTH/internal/app"
	"github.com/Abhi52811/learning-go/GOLANG_AUTH/internal/httpServer"
	"github.com/Abhi52811/learning-go/GOLANG_AUTH/internal/user"
)

func main() {
	// root context
	ctx := context.Background()

	a, err := app.New(ctx)
	if err != nil {
		log.Fatalf("Failed to initialize app: %v", err)
	}
	defer func() {
		if err := a.Close(ctx); err != nil {
			log.Printf("Failed to close app: %v", err)
		}
	}()

	userRepo := user.NewRepo(a.DB.DB)
	userService := user.NewService(userRepo, a.Config.JWTSecret)
	userHandler := user.NewHandler(userService)

	r := httpserver.NewRouter(userHandler, a.Config.JWTSecret)
	srvr := &http.Server{
		Addr:              ":5000",
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("Server configuration complete")
	log.Printf("API running on %s", srvr.Addr)
	log.Printf("Starting server on :5000")

	if err := srvr.ListenAndServe(); err != nil {
		if err == http.ErrServerClosed {
			log.Printf("Server closed")
			return
		}
		log.Fatalf("Server failed to start: %v", err)
	}
}
