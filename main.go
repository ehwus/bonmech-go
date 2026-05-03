package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ehwus/bonmech/server"
	"github.com/joho/godotenv"
)

//go:embed dist/*
var staticFiles embed.FS

func main() {
	// Load .env file if it exists (ignore error in production)
	_ = godotenv.Load()

	// Get configuration from environment
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize server dependencies
	emailSender := server.NewEmailSender()

	// Create HTTP server with routes
	mux := http.NewServeMux()
	
	// API routes
	mux.HandleFunc("/api/submit-form", server.SubmitFormHandler(emailSender))
	mux.HandleFunc("/health", server.HealthHandler())
	
	// Static file serving (SPA with fallback)
	mux.Handle("/", server.SPAHandler(staticFiles))

	// Wrap with middleware
	handler := server.LoggingMiddleware(
		server.SecurityHeadersMiddleware(
			server.CORSMiddleware(mux),
		),
	)

	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}
