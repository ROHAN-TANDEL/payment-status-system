package main

import (
	"context"
	"log"

	"github.com/rohantandel/status-workflow-engine/config"
	"github.com/rohantandel/status-workflow-engine/seeds"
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

	log.Println("Running database seeders...")

	if err := seeds.Run(ctx, pool); err != nil {
		log.Fatalf("Seeding failed: %v", err)
	}

	log.Println("Database seeded successfully")
}
