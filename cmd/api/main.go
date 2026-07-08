package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rest-api/internal/config"
	"rest-api/internal/pkg/database"
	"rest-api/internal/pkg/logger"
	"rest-api/internal/pkg/middleware"

	// Modules
	authHttp "rest-api/internal/modules/auth/delivery/http"
	authPostgres "rest-api/internal/modules/auth/repository/postgres"
	authUsecase "rest-api/internal/modules/auth/usecase"
	healthHttp "rest-api/internal/modules/health/delivery/http"
	healthUsecase "rest-api/internal/modules/health/usecase"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Info("No .env file found")
	}

	// 1. Load configuration
	cfg := config.LoadConfig()

	// 2. Setup logger
	logger.Setup(cfg.AppEnv)
	slog.Info("Starting server", "env", cfg.AppEnv, "port", cfg.AppPort)

	// 3. Initialize database connection (Postgres)
	db, err := database.NewPostgresDB(
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
	)
	if err != nil {
		slog.Error("Database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Set Gin mode based on env
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 4. Initialize Gin Router
	r := gin.New()

	// 5. Register global middlewares
	r.Use(gin.Logger())              // Default gin logger (can be replaced with slog if preferred)
	r.Use(middleware.TraceIDMiddleware()) // Adds trace_id to all requests
	r.Use(middleware.ErrorHandler()) // Our custom error and panic handler

	// 6. Dependency Injection & Routes Setup

	// Setup Health Module
	healthUs := healthUsecase.NewHealthUsecase()
	healthHttp.NewHealthHandler(r, healthUs)

	// Setup Auth Module
	userRepo := authPostgres.NewUserRepository(db)
	authUs := authUsecase.NewAuthUsecase(userRepo, cfg.JWTSecret)
	authMiddleware := middleware.RequireAuth(cfg.JWTSecret)
	authHttp.NewAuthHandler(r, authUs, authMiddleware)

	// 7. Setup Graceful Shutdown
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.AppPort),
		Handler: r,
	}

	// Run server in a goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server listen error", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	// kill (no param) default send syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall.SIGKILL but can't be caught, so don't need to add it
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("Shutting down server...")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	slog.Info("Server exiting")
}
