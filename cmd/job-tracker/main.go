package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/quondem/job-tracker/internal/config"
	"github.com/quondem/job-tracker/internal/database"
	"github.com/quondem/job-tracker/internal/handler"
	"github.com/quondem/job-tracker/internal/logger"
	"github.com/quondem/job-tracker/internal/middleware"
	"github.com/quondem/job-tracker/internal/repository"
	"github.com/quondem/job-tracker/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", slog.Any("error", err))
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)

	ctx := context.Background()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to connect to database", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	if err := database.Migrate(pool); err != nil {
		log.Error("failed to run migrations", slog.Any("error", err))
		os.Exit(1)
	}

	log.Info("connected to database")

	appRepo := repository.NewApplicationRepository(pool)
	appService := service.NewApplicationService(appRepo)
	appHandler := handler.NewApplicationHandler(appService, log)

	mux := http.NewServeMux()
	appHandler.RegisterRoutes(mux)

	var h http.Handler = mux
	h = middleware.Recover(log)(h)
	h = middleware.Logging(log)(h)

	serverAddr := ":" + cfg.ServerPort
	log.Info("starting server", slog.String("addr", serverAddr), slog.String("log_level", cfg.LogLevel))

	if err := http.ListenAndServe(serverAddr, h); err != nil {
		log.Error("server failed", slog.Any("error", err))
		os.Exit(1)
	}
}
