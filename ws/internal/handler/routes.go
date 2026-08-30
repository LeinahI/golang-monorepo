package handler

import (
	"database/sql"
	"net/http"

	"golang-monorepo/internal/config"
)

func NewRouter(cfg *config.Config, db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /up", Health(db))

	return mux
}
