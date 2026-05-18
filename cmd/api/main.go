package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/abrahamvado/gmail-raw-ingestion-api/internal/app"
	"github.com/abrahamvado/gmail-raw-ingestion-api/internal/config"
	"github.com/abrahamvado/gmail-raw-ingestion-api/internal/database"
	"github.com/abrahamvado/gmail-raw-ingestion-api/internal/migrations"
)

func main() {
	flag.Parse()

	command := "serve"
	if flag.NArg() > 0 {
		command = flag.Arg(0)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer pool.Close()

	switch command {
	case "serve":
		server := app.NewServer(cfg, pool)
		if err := server.Run(); err != nil {
			log.Fatalf("server error: %v", err)
		}
	case "migrate":
		if err := migrations.Up(ctx, pool, "migrations"); err != nil {
			log.Fatalf("migration error: %v", err)
		}
		log.Println("migrations completed")
	default:
		log.Printf("unknown command: %s", command)
		os.Exit(1)
	}
}
