package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/quondem/job-tracker/internal/auth"
	"github.com/quondem/job-tracker/internal/config"
	"github.com/quondem/job-tracker/internal/database"
	"github.com/quondem/job-tracker/internal/handler"
	"github.com/quondem/job-tracker/internal/logger"
	"github.com/quondem/job-tracker/internal/middleware"
	"github.com/quondem/job-tracker/internal/repository"
	"github.com/quondem/job-tracker/internal/service"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", slog.Any("error", err))
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)

	startupCtx, cancelStartup := context.WithTimeout(ctx, 15*time.Second)
	defer cancelStartup()

	pool, err := database.Connect(startupCtx, cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to connect to database", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	if err := database.Migrate(startupCtx, pool); err != nil {
		log.Error("failed to run migrations", slog.Any("error", err))
		os.Exit(1)
	}

	log.Info("connected to database")

	tokenManager := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)

	userRepo := repository.NewUserRepository(pool)
	authService := service.NewAuthService(userRepo, tokenManager)
	authHandler := handler.NewAuthHandler(authService, log)

	appRepo := repository.NewApplicationRepository(pool)
	appService := service.NewApplicationService(appRepo)
	appHandler := handler.NewApplicationHandler(appService, log)

	authMW := middleware.Auth(tokenManager)

	mux := http.NewServeMux()
	authHandler.RegisterRoutes(mux)
	appHandler.RegisterRoutes(mux, authMW)

	var h http.Handler = mux
	h = middleware.Recover(log)(h)
	h = middleware.Logging(log)(h)

	serverAddr := ":" + cfg.ServerPort

	srv := &http.Server{
		Addr:         serverAddr,
		Handler:      h,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("starting server", slog.String("addr", serverAddr), slog.String("log_level", cfg.LogLevel))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		log.Error("server failed", slog.Any("error", err))
		pool.Close()
		os.Exit(1)
	case <-ctx.Done():
		log.Info("shutting down server")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("server shutdown failed", slog.Any("error", err))
	}

	log.Info("server stopped")
}
