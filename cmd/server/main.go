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

	"github.com/rohantandel/status-workflow-engine/config"
	"github.com/rohantandel/status-workflow-engine/internal/api"
	"github.com/rohantandel/status-workflow-engine/internal/repository/postgres"
	"github.com/rohantandel/status-workflow-engine/internal/service"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	ctx := context.Background()
	pool, err := config.NewDatabasePool(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	log.Printf("Connected to PostgreSQL at %s:%d/%s", cfg.Database.Host, cfg.Database.Port, cfg.Database.Database)

	// Initialize repositories
	repos := postgres.NewRepositories(pool)

	// Initialize engine
	engine, err := service.NewEngine(service.EngineOptions{
		ConfigRepo:   repos.Config,
		InstanceRepo: repos.Instance,
		HistoryRepo:  repos.History,
	})
	if err != nil {
		log.Fatalf("Failed to initialize engine: %v", err)
	}

	// Setup HTTP server
	router := api.NewRouter(engine)
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.App.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Server starting on port %d (env: %s)", cfg.App.Port, cfg.App.Env)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}
