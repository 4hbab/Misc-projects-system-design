package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/4hbab/Misc-projects-system-design/url-shortner/internal/config"
	"github.com/4hbab/Misc-projects-system-design/url-shortner/internal/database"
	"github.com/4hbab/Misc-projects-system-design/url-shortner/internal/handler"
	"github.com/4hbab/Misc-projects-system-design/url-shortner/internal/repository"
	"github.com/4hbab/Misc-projects-system-design/url-shortner/internal/service"
)

func main() {
	log.Println("Starting URL Shortener API...")

	cfg := config.Load()

	db, err := database.New(cfg.DBUrl)
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Database connection established")

	repo := repository.NewURLRepository(db)
	svc := service.NewURLService(repo)
	httpHandler := handler.NewURLHandler(svc)

	router := http.NewServeMux()
	httpHandler.RegisterRoutes(router)

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router,
	}

	go func() {
		log.Printf("Server is starting on Port %s...", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Listen and serve error: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	log.Println("Shutdown signal received. Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server gracefully stopped")
}