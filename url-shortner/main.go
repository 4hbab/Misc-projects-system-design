package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	router := http.NewServeMux()

	router.HandleFunc("POST /shorten", shortenUrl)
	router.HandleFunc("GET /{short_code}", redirectWebsite)

	srv := &http.Server{
		Addr: ":8000",
		Handler: router,
	}

	go func() {
		log.Println("Server is starting on Port 8080...")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Listen and serve error: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	log.Println("Shutdown signal recieved. Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second) 
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server gracefully stopped")

}

func shortenUrl(w http.ResponseWriter, r *http.Request) {}

func redirectWebsite(w http.ResponseWriter, r *http.Request) {}