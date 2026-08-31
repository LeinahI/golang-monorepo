package main

import (
	"context"
	"log"
	"time"

	seeder "golang-monorepo/internal/database/seeders"
	"golang-monorepo/internal/config"
	"golang-monorepo/internal/crypto"
	"golang-monorepo/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	seederCfg, err := config.LoadSeederConfig(config.DefaultSeederConfigPath)
	if err != nil {
		log.Fatalf("load seeder config: %v", err)
	}

	enc, err := crypto.NewEncrypter(cfg.AppKey, cfg.AppPreviousKeys)
	if err != nil {
		log.Fatalf("init encrypter: %v", err)
	}

	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := seeder.RunAll(ctx, seeder.Deps{
		DB:        db,
		Cfg:       cfg,
		SeederCfg: seederCfg,
		Enc:       enc,
	}); err != nil {
		log.Fatalf("seed failed: %v", err)
	}

	log.Println("seed completed")
}
