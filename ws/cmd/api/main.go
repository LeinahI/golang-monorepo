package main

import (
	"log"
	"net/http"

	"golang-monorepo/internal/config"
	"golang-monorepo/internal/database"
	"golang-monorepo/internal/handler"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	router := handler.NewRouter(cfg, db)

	log.Printf("listening on %s", cfg.Addr())

	if err := http.ListenAndServe(cfg.Addr(), router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
