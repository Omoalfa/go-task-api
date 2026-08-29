package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Omoalfa/task-api/internal/config"
	"github.com/Omoalfa/task-api/internal/database"
	"github.com/Omoalfa/task-api/internal/modules/auth"
	"github.com/Omoalfa/task-api/internal/modules/task"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	fmt.Printf("Configuration loaded: %+v\n", cfg)

	ctx := context.Background()

	db, err := database.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.Close()

	fmt.Println("DB Connected Successfully")

	userRepo := auth.NewPGRepository(db)
	taskRepo := task.NewPGRepository(db)

	tokenService := auth.NewJWTService([]byte(cfg.JWTSecret))

	authService := auth.NewService(userRepo, tokenService)
	taskService := task.NewService(taskRepo)

	authHandler := auth.NewHandler(authService)
	taskHandler := task.NewHandler(taskService)

	authMiddleware := auth.AuthMiddleware(tokenService)

	mux := http.NewServeMux()

	mux.HandleFunc(
		"POST /api/auth/register",
		authHandler.RegisterUser,
	)

	mux.HandleFunc(
		"POST /api/auth/login",
		authHandler.LoginUser,
	)

	mux.Handle(
		"POST /api/tasks",
		authMiddleware(
			http.HandlerFunc(taskHandler.Create),
		),
	)

	mux.Handle(
		"GET /api/tasks",
		authMiddleware(
			http.HandlerFunc(taskHandler.GetAllByUserID),
		),
	)

	mux.Handle(
		"GET /api/tasks/{id}",
		authMiddleware(
			http.HandlerFunc(taskHandler.GetByID),
		),
	)

	mux.Handle(
		"PUT /api/tasks/{id}",
		authMiddleware(
			http.HandlerFunc(taskHandler.Update),
		),
	)

	mux.Handle(
		"DELETE /api/tasks/{id}",
		authMiddleware(
			http.HandlerFunc(taskHandler.Delete),
		),
	)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server is running on port %d", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Could not listen on port %d: %v", cfg.Port, err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatal(err)
	}
}
