package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const migrationsDir = "internal/database/migrations"

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	command := os.Args[1]

	switch command {
	case "create":
		if len(os.Args) < 3 {
			log.Fatal("usage: go run ./cmd/migrate create <name>")
		}
		if err := goose.Create(nil, migrationsDir, os.Args[2], "sql"); err != nil {
			log.Fatalf("create migration: %v", err)
		}
		log.Printf("created migration in %s/", migrationsDir)
		return
	}

	db, err := openDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()

	switch command {
	case "up", "down", "status", "version":
		if err := goose.RunContext(ctx, command, db, migrationsDir, os.Args[2:]...); err != nil {
			log.Fatalf("migrate %s: %v", command, err)
		}
	case "fresh":
		// Like php artisan migrate:fresh — reset all, then re-run up
		if err := goose.ResetContext(ctx, db, migrationsDir); err != nil {
			log.Fatalf("migrate fresh (reset): %v", err)
		}
		if err := goose.UpContext(ctx, db, migrationsDir); err != nil {
			log.Fatalf("migrate fresh (up): %v", err)
		}
		log.Println("migrate fresh completed")
	case "rollback":
		// Like php artisan migrate:rollback --step=N
		steps := 1
		if len(os.Args) >= 3 {
			var parseErr error
			steps, parseErr = strconv.Atoi(os.Args[2])
			if parseErr != nil || steps < 1 {
				log.Fatal("usage: go run ./cmd/migrate rollback <steps>")
			}
		}
		for i := 0; i < steps; i++ {
			if err := goose.DownContext(ctx, db, migrationsDir); err != nil {
				log.Fatalf("migrate rollback step %d/%d: %v", i+1, steps, err)
			}
		}
		log.Printf("rolled back %d migration(s)", steps)
	default:
		usage()
	}
}

func openDB() (*sql.DB, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("set dialect: %w", err)
	}

	return db, nil
}

func usage() {
	fmt.Println(`goose migration runner

usage:
  go run ./cmd/migrate up                 apply all pending migrations
  go run ./cmd/migrate down               roll back one migration
  go run ./cmd/migrate fresh              reset all migrations, then up (migrate:fresh)
  go run ./cmd/migrate rollback [steps]   roll back N migrations (default: 1)
  go run ./cmd/migrate status             show migration status
  go run ./cmd/migrate version            print current DB version
  go run ./cmd/migrate create <name>      stub a new .sql migration file`)
	os.Exit(1)
}
