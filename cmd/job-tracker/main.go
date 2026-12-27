package main

import (
	"context"
	"log"
	"net/http"

	"github.com/quondem/job-tracker/internal/config"
	"github.com/quondem/job-tracker/internal/database"
	"github.com/quondem/job-tracker/internal/handler"
	"github.com/quondem/job-tracker/internal/repository"
	"github.com/quondem/job-tracker/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := database.Migrate(pool); err != nil {
		log.Fatal(err)
	}

	log.Println("Успешно подключено к БД")

	appRepo := repository.NewApplicationRepository(pool)
	appService := service.NewApplicationService(appRepo)
	appHandler := handler.NewApplicationHandler(appService)

	mux := http.NewServeMux()
	appHandler.RegisterRoutes(mux)

	loggedMux := loggingMiddleware(mux)

	serverAddr := ":" + cfg.ServerPort

	err = http.ListenAndServe(serverAddr, loggedMux)
	if err != nil {
		log.Fatal(err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}
