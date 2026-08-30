# Step 01 — Initialize `ws/`

**Goal:** Turn the empty project-layout skeleton into a runnable Go API with a typed config and a `GET /up` health endpoint.

**Time:** ~30–45 minutes  
**Prerequisite:** Go 1.22+ installed (`go version`)

**Module path:** `golang-monorepo` — all imports use `golang-monorepo/internal/...`

---

## What you will have when done

```
ws/
├── cmd/
│   └── api/
│       └── main.go              # wires config + router + starts server
├── internal/
│   ├── config/
│   │   └── config.go            # loads env into Config struct
│   └── handler/
│       ├── health_handler.go    # GET /up
│       └── routes.go            # mux + route registration
├── deployments/                 # empty for now (Step 02: Docker)
├── migrations/                  # empty for now (Step 02: SQL migrations)
├── .env.example
├── go.mod
└── go.sum
```

---

## Checklist

- [ ] 1. Fix `go.mod` module path
- [ ] 2. Create `internal/` packages
- [ ] 3. Add `.env.example` and load config
- [ ] 4. Implement health check + router
- [ ] 5. Wire `cmd/api/main.go`
- [ ] 6. Run and verify with `curl`
- [ ] 7. (Optional) Remove unused project-layout folders

---

## 1. Fix `go.mod` module path

Open `ws/go.mod` and replace the entire file with:

```go
module golang-monorepo

go 1.22
```

From `ws/` run:

```bash
go mod tidy
```

---

## 2. Create folder structure

Inside `ws/`, run:

```bash
mkdir -p internal/config internal/handler migrations deployments
```

Create (or overwrite) these files — full code is in sections 3–5 below:

- `internal/config/config.go`
- `internal/handler/health_handler.go`
- `internal/handler/routes.go`
- `cmd/api/main.go`
- `.env.example`

---

## 3. Config

### `ws/.env.example`

Create this file:

```env
APP_ENV=development
HTTP_HOST=0.0.0.0
HTTP_PORT=8080
DATABASE_URL=postgres://app:secret@localhost:5433/ecommerce?sslmode=disable
```

Copy to `.env` for local use, or export vars in your terminal before running the server.

### `ws/internal/config/config.go`

Paste this entire file:

```go
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	AppEnv      string
	HTTPHost    string
	HTTPPort    string
	DatabaseURL string
}

func Load() (*Config, error) {
	cfg := &Config{
		AppEnv:      getEnv("APP_ENV", "development"),
		HTTPHost:    getEnv("HTTP_HOST", "0.0.0.0"),
		HTTPPort:    getEnv("HTTP_PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
	}

	if _, err := strconv.Atoi(cfg.HTTPPort); err != nil {
		return nil, fmt.Errorf("invalid HTTP_PORT %q: %w", cfg.HTTPPort, err)
	}

	return cfg, nil
}

func (c *Config) Addr() string {
	return c.HTTPHost + ":" + c.HTTPPort
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
```

| Env var | Default | Purpose |
|---------|---------|---------|
| `APP_ENV` | `development` | Environment name |
| `HTTP_HOST` | `0.0.0.0` | Bind address |
| `HTTP_PORT` | `8080` | Server port |
| `DATABASE_URL` | *(empty)* | Postgres DSN — used in Step 02 |

---

## 4. Handlers and router

### `ws/internal/handler/health_handler.go`

Paste this entire file:

```go
package handler

import (
	"encoding/json"
	"net/http"
)

type healthResponse struct {
	Status string `json:"status"`
}

func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(healthResponse{Status: "ok"})
}
```

### `ws/internal/handler/routes.go`

Paste this entire file:

```go
package handler

import (
	"net/http"

	"golang-monorepo/internal/config"
)

func NewRouter(cfg *config.Config) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /up", Health)

	return mux
}
```

> **Note:** `cfg` is passed in now so you can use it later (CORS, logging, DB). It is unused in Step 01 — that is intentional.

**Important:** Use method-aware patterns (`"GET /up"`), not the old `"/up"` style.

---

## 5. Entry point — `ws/cmd/api/main.go`

Replace the entire file (must be `package main`, not `package api`):

```go
package main

import (
	"log"
	"net/http"

	"golang-monorepo/internal/config"
	"golang-monorepo/internal/handler"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	router := handler.NewRouter(cfg)

	log.Printf("listening on %s", cfg.Addr())

	if err := http.ListenAndServe(cfg.Addr(), router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
```

Run from `ws/`:

```bash
go run ./cmd/api
```

---

## 6. Verify

In a second terminal:

```bash
curl -i http://localhost:8080/up
```

Expected output:

```http
HTTP/1.1 200 OK
Content-Type: application/json
...

{"status":"ok"}
```

Also confirm it compiles:

```bash
go build -o bin/api ./cmd/api
```

### Windows (PowerShell) — set env vars before run

```powershell
$env:HTTP_PORT="8080"
go run ./cmd/api
```

### Git Bash / Linux / macOS — set env vars before run

```bash
export HTTP_PORT=8080
go run ./cmd/api
```

If port `8080` is in use, change `HTTP_PORT` and retry.

---

## 7. (Optional) Clean up project-layout noise

The repo was cloned from [golang-standards/project-layout](https://github.com/golang-standards/project-layout). You can **delete** folders you will not use yet:

- `ws/website/`, `ws/web/`, `ws/vendor/`, `ws/pkg/`, `ws/init/`, `ws/examples/`, `ws/tools/`, `ws/third_party/`, `ws/assets/`, `ws/build/`, `ws/githooks/`

**Keep:** `cmd/`, `internal/`, `api/`, `configs/`, `deployments/`, `docs/`, `scripts/`, `test/`, `Makefile`, `README.md`

---

## Common mistakes

| Problem | Fix |
|---------|-----|
| `package api` in `cmd/api/main.go` | Must be `package main` |
| `404` on `/up` | Register `"GET /up"` not `"/up"` |
| Import cycle | `config` must not import `handler` |
| `could not import .../ws/internal/...` | Import path must match your `go.mod` module name exactly |
| `ListenAndServe` fails on Windows | Use `HTTP_HOST=127.0.0.1` if `0.0.0.0` causes issues in your shell |

---

## File map (quick copy checklist)

| File | Action |
|------|--------|
| `go.mod` | Replace with module from section 1 |
| `.env.example` | Paste from section 3 |
| `internal/config/config.go` | Paste from section 3 |
| `internal/handler/health_handler.go` | Paste from section 4 |
| `internal/handler/routes.go` | Paste from section 4 |
| `cmd/api/main.go` | Paste from section 5 |

---

## Done? What's next

When all checklist items pass, you are ready for **Step 02** (not written yet):

- Docker Compose (Postgres + API)
- `migrations/` with golang-migrate
- First migration with indexes
- `cmd/seed` for sample data

Continue with [02-docker-and-migrations.md](./02-docker-and-migrations.md).
