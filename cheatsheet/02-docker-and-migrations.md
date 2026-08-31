# Step 02 — Docker, PostgreSQL, Goose Migrations & Seeder

**Goal:** Run Postgres in Docker, apply SQL migrations with **[goose](https://github.com/pressly/goose)** (full version history table), connect the API to the DB, and seed sample ecommerce data.

**Time:** ~45–60 minutes  
**Prerequisite:** Step 01 complete (`GET /up` works)

**Module path used in all imports:** `golang-monorepo`

---

## Why goose (not golang-migrate)

| Feature | goose |
|---------|-------|
| History table | `goose_db_version` — tracks every applied migration + timestamp |
| Idiomatic Go | Run migrations from `cmd/migrate` using the same `go.mod` |
| SQL format | One `.sql` file with `-- +goose Up` / `-- +goose Down` sections |
| File naming | `YYYYMMDD_HHMMSS_<name>.sql` on disk (custom `fs.go` adapter) |
| Commands | `up`, `down`, `fresh`, `rollback`, `status`, `create` — similar to Laravel Artisan |

---

## What you will have when done

```
ws/
├── cmd/
│   ├── api/main.go              # updated: opens DB pool
│   ├── migrate/
│   │   ├── main.go              # goose Provider CLI (up/down/fresh/status)
│   │   ├── fs.go                # maps YYYYMMDD_HHMMSS filenames → goose versions
│   │   └── create.go            # stubs new YYYYMMDD_HHMMSS_<name>.sql files
│   ├── keygen/main.go           # new: generate APP_KEY (like artisan key:generate)
│   └── seed/main.go             # thin runner (like php artisan db:seed)
├── internal/
│   ├── config/config.go         # updated: APP_KEY, APP_PREVIOUS_KEYS, BCRYPT_ROUNDS
│   ├── crypto/
│   │   └── encrypter.go         # new: AES-256-CBC + MAC (Laravel-style)
│   ├── database/
│   │   ├── postgres.go          # new: sql.Open + ping helper
│   │   ├── migrations/
│   │   │   ├── 000001_init_schema.sql
│   │   │   └── 20260830_175534_add_orders_table.sql   # YYYYMMDD_HHMMSS_<name>.sql
│   │   └── seeders/
│   │       ├── sql/
│   │       │   ├── product_categories.sql
│   │       │   └── products.sql
│   │       ├── seeder.go        # Seeder interface + RunAll (DatabaseSeeder)
│   │       ├── user_seeder.go   # bcrypt + APP_KEY encrypt (can't be pure SQL)
│   │       └── sql_seeder.go    # runs //go:embed SQL files
│   └── handler/
│       ├── health_handler.go    # updated: pings DB
│       └── routes.go            # updated: passes DB to health
├── deployments/
│   ├── docker-compose.yml
│   └── Dockerfile
├── Makefile                     # migrate-up, migrate-fresh, migrate-rollback, seed
├── go.mod                       # pgx, goose, bcrypt
└── .env.example
```

---

## Checklist

- [ ] 1. Install Go dependencies (goose, pgx, bcrypt)
- [ ] 2. Create Docker Compose + Dockerfile
- [ ] 3. Write goose SQL migration (with indexes)
- [ ] 4. Add `cmd/migrate/` (`main.go`, `fs.go`, `create.go`)
- [ ] 5. Add `internal/database/postgres.go`
- [ ] 6. Update health check to ping DB
- [ ] 7. Update `cmd/api/main.go` to connect DB
- [ ] 8. Add `Makefile` targets
- [ ] 9. Run migrations (`make migrate-up`)
- [ ] 10. Generate `APP_KEY` and add to `.env`
- [ ] 11. Add `internal/crypto/encrypter.go` (with key rotation support)
- [ ] 12. Add `internal/database/seeders/` (SQL files + Go orchestrator) and thin `cmd/seed`
- [ ] 13. Verify end-to-end

---

## 1. Install Go dependencies

From `ws/` run:

```bash
go get github.com/pressly/goose/v3
go get github.com/jackc/pgx/v5/stdlib
go get golang.org/x/crypto/bcrypt
go mod tidy
```

> **pgx** — Postgres driver. **goose** — migrations (stays in `go.mod` because `cmd/migrate` imports it). **bcrypt** — demo user password in seeder.

If you previously installed `golang-migrate`, remove it:

```bash
go mod edit -droprequire github.com/golang-migrate/migrate/v4
go mod tidy
```

---

## 2. Docker

### `ws/deployments/docker-compose.yml`

Create this file:

```yaml
services:
  db:
    image: postgres:16-alpine
    container_name: golang_ecommerce_db
    restart: unless-stopped
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: root
      POSTGRES_DB: golang_ecommerce
    ports:
      - "5433:5433"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres -d golang_ecommerce"]
      interval: 5s
      timeout: 5s
      retries: 5

  api:
    build:
      context: ..
      dockerfile: deployments/Dockerfile
    container_name: golang_ecommerce_api
    restart: unless-stopped
    env_file:
      - ../.env
    ports:
      - "8080:8080"
    depends_on:
      db:
        condition: service_healthy

volumes:
  postgres_data:
```

### `ws/deployments/Dockerfile`

Create this file:

```dockerfile
# ---- build stage ----
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

# ---- run stage ----
FROM alpine:3.20

RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /bin/api /app/api

EXPOSE 8080
CMD ["/app/api"]
```

### Start Postgres only (recommended for now)

Keep running the API with `go run` locally; only start the database:

```bash
cd ws/deployments
docker compose up -d db
```

Check it is healthy:

```bash
docker compose ps
```

---

## 3. Goose SQL migration (with indexes)

Goose uses **one file per migration** with annotation comments. Delete any old golang-migrate split files (`*.up.sql` / `*.down.sql`) if you created them.

Create folder `ws/internal/database/migrations/` and add:

### `ws/internal/database/migrations/000001_init_schema.sql`

```sql
-- +goose Up
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          VARCHAR(255) NOT NULL,
    email         VARCHAR(255) NOT NULL,
    password_hash         TEXT NOT NULL,
    encrypted_api_token   TEXT,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_users_email ON users (email);

CREATE TABLE product_categories (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(255) NOT NULL,
    slug       VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_product_categories_slug ON product_categories (slug);

CREATE TABLE products (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id UUID NOT NULL REFERENCES product_categories (id) ON DELETE RESTRICT,
    name        VARCHAR(255) NOT NULL,
    slug        VARCHAR(255) NOT NULL,
    description TEXT,
    price       NUMERIC(12, 2) NOT NULL CHECK (price >= 0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_products_category_id ON products (category_id);
CREATE UNIQUE INDEX idx_products_slug ON products (slug);
CREATE INDEX idx_products_name ON products (name);

-- +goose Down
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS product_categories;
DROP TABLE IF EXISTS users;
```

**Goose rules:**

- `-- +goose Up` is **required** (starts forward migration)
- `-- +goose Down` is optional but recommended (rollback)
- Up section must come **before** Down
- End each SQL statement with `;`

**File naming (this project):**

| File | Pattern | Example |
|------|---------|---------|
| Bootstrap | `000001_<name>.sql` | `000001_init_schema.sql` |
| All others | `YYYYMMDD_HHMMSS_<name>.sql` | `20260830_175534_add_orders_table.sql` |

Create new migrations with `make migrate-create name=add_orders_table` — the runner stamps the current UTC date/time automatically.

> **Why two formats on disk vs status?** Goose expects the version prefix before the first `_` to be one integer (`20260830175534`). Our `fs.go` wrapper stores files as `YYYYMMDD_HHMMSS_<name>.sql` on disk but exposes the concatenated form to goose internally. `make migrate-status` therefore shows the goose version name (no underscore between date and time).

**Indexes explained:**

| Index | Column(s) | Why |
|-------|-----------|-----|
| `idx_users_email` | `email` | Fast login lookup |
| `idx_product_categories_slug` | `slug` | Unique category URLs |
| `idx_products_category_id` | `category_id` | Filter products by category |
| `idx_products_slug` | `slug` | Unique product URLs |
| `idx_products_name` | `name` | Search / sort by name |

After `migrate-up`, goose creates a **`goose_db_version`** table automatically — this is your full migration history (version id, active flag, timestamp).

> **Already migrated?** If `000001_init_schema.sql` ran before this column existed, create a follow-up migration:
> `make migrate-create name=add_user_encrypted_api_token` and add `ALTER TABLE users ADD COLUMN encrypted_api_token TEXT;` in the Up section.

---

## 4. Migration runner — `cmd/migrate/`

This is the idiomatic Go way: migrations run from your module, pinned in `go.mod`. The runner uses goose's **Provider API** with a custom filesystem (`fs.go`) so migration files on disk follow `YYYYMMDD_HHMMSS_<name>.sql` while goose still gets valid integer version numbers.

### `ws/cmd/migrate/main.go`

```go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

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
		if err := createMigration(migrationsDir, os.Args[2]); err != nil {
			log.Fatalf("create migration: %v", err)
		}
		return
	}

	db, err := openDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	provider, err := newProvider(db)
	if err != nil {
		log.Fatal(err)
	}

	switch command {
	case "up":
		if _, err := provider.Up(ctx); err != nil {
			log.Fatalf("migrate up: %v", err)
		}
	case "down":
		if _, err := provider.Down(ctx); err != nil {
			log.Fatalf("migrate down: %v", err)
		}
	case "status":
		if err := printStatus(ctx, provider); err != nil {
			log.Fatalf("migrate status: %v", err)
		}
	case "version":
		version, err := provider.GetDBVersion(ctx)
		if err != nil {
			log.Fatalf("migrate version: %v", err)
		}
		fmt.Println(version)
	case "fresh":
		if _, err := provider.DownTo(ctx, 0); err != nil {
			log.Fatalf("migrate fresh (reset): %v", err)
		}
		if _, err := provider.Up(ctx); err != nil {
			log.Fatalf("migrate fresh (up): %v", err)
		}
		log.Println("migrate fresh completed")
	case "rollback":
		steps := 1
		if len(os.Args) >= 3 {
			var parseErr error
			steps, parseErr = strconv.Atoi(os.Args[2])
			if parseErr != nil || steps < 1 {
				log.Fatal("usage: go run ./cmd/migrate rollback <steps>")
			}
		}
		for i := 0; i < steps; i++ {
			if _, err := provider.Down(ctx); err != nil {
				log.Fatalf("migrate rollback step %d/%d: %v", i+1, steps, err)
			}
		}
		log.Printf("rolled back %d migration(s)", steps)
	default:
		usage()
	}
}

func newProvider(db *sql.DB) (*goose.Provider, error) {
	return goose.NewProvider(
		goose.DialectPostgres,
		db,
		migrationDirFS{dir: migrationsDir},
	)
}

func printStatus(ctx context.Context, provider *goose.Provider) error {
	statuses, err := provider.Status(ctx)
	if err != nil {
		return err
	}
	log.Println("    Applied At                  Migration")
	log.Println("    =======================================")
	for _, status := range statuses {
		appliedAt := "Pending"
		if status.State == goose.StateApplied && !status.AppliedAt.IsZero() {
			appliedAt = status.AppliedAt.Local().Format(time.ANSIC)
		}
		name := status.Source.Path
		log.Printf("    %-24s -- %s", appliedAt, name)
	}
	return nil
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
  go run ./cmd/migrate create <name>      stub YYYYMMDD_HHMMSS_<name>.sql migration file`)
	os.Exit(1)
}
```

### `ws/cmd/migrate/fs.go`

Maps on-disk `YYYYMMDD_HHMMSS_<name>.sql` files to goose's required `YYYYMMDDHHMMSS_<name>.sql` version prefix (goose parses only the digits before the **first** `_` as the version integer).

```go
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// migrationDirFS exposes migration files to goose using YYYYMMDDHHMMSS_name.sql names
// while files on disk use YYYYMMDD_HHMMSS_name.sql.
type migrationDirFS struct {
	dir string
}

func (f migrationDirFS) Open(name string) (fs.File, error) {
	if strings.Contains(name, "..") {
		return nil, fmt.Errorf("invalid migration path: %s", name)
	}
	actual, err := f.resolveActual(name)
	if err != nil {
		return nil, err
	}
	return os.Open(filepath.Join(f.dir, actual))
}

func (f migrationDirFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name != "." {
		return nil, fs.ErrNotExist
	}
	entries, err := os.ReadDir(f.dir)
	if err != nil {
		return nil, err
	}
	out := make([]fs.DirEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !isMigrationFile(entry.Name()) {
			continue
		}
		out = append(out, gooseDirEntry{DirEntry: entry, name: gooseFilename(entry.Name())})
	}
	return out, nil
}

func (f migrationDirFS) Glob(pattern string) ([]string, error) {
	entries, err := f.ReadDir(".")
	if err != nil {
		return nil, err
	}
	var matches []string
	for _, entry := range entries {
		ok, err := filepath.Match(pattern, entry.Name())
		if err != nil {
			return nil, err
		}
		if ok {
			matches = append(matches, entry.Name())
		}
	}
	return matches, nil
}

func (f migrationDirFS) resolveActual(gooseName string) (string, error) {
	entries, err := os.ReadDir(f.dir)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if entry.IsDir() || !isMigrationFile(entry.Name()) {
			continue
		}
		if gooseFilename(entry.Name()) == gooseName || entry.Name() == gooseName {
			return entry.Name(), nil
		}
	}
	return "", fs.ErrNotExist
}

type gooseDirEntry struct {
	fs.DirEntry
	name string
}

func (e gooseDirEntry) Name() string { return e.name }

func isMigrationFile(name string) bool {
	ext := filepath.Ext(name)
	return ext == ".sql" || (ext == ".go" && !strings.HasSuffix(name, "_test.go"))
}

// gooseFilename maps on-disk YYYYMMDD_HHMMSS_desc.ext to goose version prefix YYYYMMDDHHMMSS_desc.ext.
func gooseFilename(actual string) string {
	ext := filepath.Ext(actual)
	base := strings.TrimSuffix(actual, ext)
	parts := strings.Split(base, "_")
	if len(parts) >= 3 && len(parts[0]) == 8 && len(parts[1]) == 6 && isDigits(parts[0]) && isDigits(parts[1]) {
		return parts[0] + parts[1] + "_" + strings.Join(parts[2:], "_") + ext
	}
	return actual
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}
```

### `ws/cmd/migrate/create.go`

Stubs new migration files using the `YYYYMMDD_HHMMSS_<name>.sql` convention (instead of goose's default `YYYYMMDDHHMMSS_<name>.sql`).

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

const migrationTemplate = `-- +goose Up
SELECT 'up SQL query';

-- +goose Down
SELECT 'down SQL query';
`

func createMigration(dir, name string) error {
	now := time.Now().UTC()
	date := now.Format("20060102")
	clock := now.Format("150405")
	filename := fmt.Sprintf("%s_%s_%s.sql", date, clock, snakeCase(name))
	path := filepath.Join(dir, filename)
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("migration already exists: %s", path)
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.WriteFile(path, []byte(migrationTemplate), 0o644); err != nil {
		return fmt.Errorf("write migration: %w", err)
	}
	logCreated(path)
	return nil
}

func logCreated(path string) {
	fmt.Printf("Created new file: %s\n", path)
}

func snakeCase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "migration"
	}
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		if r == '-' || r == ' ' {
			b.WriteByte('_')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
```

> Migrations only need **`DATABASE_URL`** — not `APP_KEY`. That keeps `make migrate-up` working before you generate keys.

> **Down migrations:** When a later migration adds foreign keys to an earlier table, its `-- +goose Down` section must drop those dependents first. Example: if `user_prestige` references `orders`, the `orders` down migration should `DROP TABLE IF EXISTS user_prestige` before dropping `orders` (or use `CASCADE`).

**Laravel equivalent:**

| Laravel | goose (this project) |
|---------|----------------------|
| `php artisan migrate` | `make migrate-up` |
| `php artisan migrate:rollback` | `make migrate-rollback step=1` |
| `php artisan migrate:rollback --step=3` | `make migrate-rollback step=3` |
| `php artisan migrate:fresh` | `make migrate-fresh` |
| `php artisan migrate:fresh --seed` | `make migrate-fresh-seed` |
| `php artisan migrate:status` | `make migrate-status` |
| `php artisan make:migration` | `make migrate-create name=add_orders` |

---

## 5. Database helper

### `ws/internal/database/postgres.go`

Create this file:

```go
package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func NewPostgres(databaseURL string) (*sql.DB, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}
```

---

## 6. Update health check

### `ws/internal/handler/health_handler.go`

Replace the entire file:

```go
package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
)

type healthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

func Health(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dbStatus := "ok"

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			dbStatus = "down"
		}

		status := "ok"
		code := http.StatusOK
		if dbStatus != "ok" {
			status = "degraded"
			code = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)

		_ = json.NewEncoder(w).Encode(healthResponse{
			Status:   status,
			Database: dbStatus,
		})
	}
}
```

### `ws/internal/handler/routes.go`

Replace the entire file:

```go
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
```

---

## 7. Update API entry point

### `ws/cmd/api/main.go`

Replace the entire file:

```go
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
```

### `ws/.env.example`

```env
APP_ENV=development
APP_KEY=
APP_PREVIOUS_KEYS=
BCRYPT_ROUNDS=12
HTTP_HOST=0.0.0.0
HTTP_PORT=8080
DATABASE_URL=postgres://postgres:root@localhost:5433/golang_ecommerce?sslmode=disable
```

Copy to `.env`. **`APP_KEY` is required** before running the seeder (section 11). **`BCRYPT_ROUNDS`** defaults to `12` (same as Laravel); controls bcrypt cost in the seeder.

---

## 8. APP_KEY encryption (Laravel-style)

Same idea as [Laravel encryption](https://laravel.com/framework/docs/13.x/encryption):

- **`APP_KEY`** — current key; always used for **encrypt**
- **`APP_PREVIOUS_KEYS`** — comma-separated old keys; used for **decrypt** when the current key fails ([graceful key rotation](https://laravel.com/framework/docs/13.x/encryption#gracefully-rotating-encryption-keys))

### What `APP_KEY` does

| Role | What it means in this project |
|------|-------------------------------|
| **Encrypts and decrypts data** | Powers `Encrypter.EncryptString()` / `DecryptString()` — secures reversible secrets like the demo `encrypted_api_token` in the seeder (similar to Laravel's `Crypt::encryptString()`) |
| **Signs URLs** | Laravel uses `APP_KEY` for temporary signed routes (email verification, etc.). You will add signed URLs in a later auth step — same key, different helper |
| **Protects integrity** | HMAC-SHA256 MAC on every ciphertext — encrypted strings cannot be altered or forged without detection |

**Not the same as passwords:** user passwords use **bcrypt** with **`BCRYPT_ROUNDS`** (one-way hash). `APP_KEY` is for **reversible** encryption only.

### Generate a key — `ws/cmd/keygen/main.go`

Like `php artisan key:generate`:

```go
package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
)

func main() {
	key := make([]byte, 32) // AES-256
	if _, err := rand.Read(key); err != nil {
		fmt.Fprintf(os.Stderr, "generate key: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("APP_KEY=base64:%s\n", base64.StdEncoding.EncodeToString(key))
}
```

Run and copy output into `.env`:

```bash
go run ./cmd/keygen
```

Example:

```env
APP_KEY=base64:J63qRTDLub5NuZvP+kb8YIorGS6qFYHKVo6u7179stY=
APP_PREVIOUS_KEYS=
BCRYPT_ROUNDS=12
```

### Graceful key rotation (like `APP_PREVIOUS_KEYS`)

When rotating keys:

1. Generate a new key: `go run ./cmd/keygen`
2. Move the **old** `APP_KEY` value into `APP_PREVIOUS_KEYS` (comma-separated if multiple)
3. Set the **new** value as `APP_KEY`

```env
APP_KEY=base64:NEW_KEY_HERE=
APP_PREVIOUS_KEYS=base64:J63qRTDLub5NuZvP+kb8YIorGS6qFYHKVo6u7179stY=
```

- **Encrypt** always uses `APP_KEY` (current)
- **Decrypt** tries `APP_KEY` first, then each key in `APP_PREVIOUS_KEYS` until one works

Existing seeded tokens encrypted with the old key remain readable after rotation.

### Update `ws/internal/config/config.go`

Replace the entire file:

```go
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	AppEnv          string
	AppKey          string
	AppPreviousKeys []string
	BcryptRounds    int
	HTTPHost        string
	HTTPPort        string
	DatabaseURL     string
}

func Load() (*Config, error) {
	bcryptRounds, err := parseBcryptRounds(getEnv("BCRYPT_ROUNDS", "12"))
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		AppEnv:          getEnv("APP_ENV", "development"),
		AppKey:          getEnv("APP_KEY", ""),
		AppPreviousKeys: parseCSV(getEnv("APP_PREVIOUS_KEYS", "")),
		BcryptRounds:    bcryptRounds,
		HTTPHost:        getEnv("HTTP_HOST", "0.0.0.0"),
		HTTPPort:        getEnv("HTTP_PORT", "8080"),
		DatabaseURL:     getEnv("DATABASE_URL", ""),
	}

	if _, err := strconv.Atoi(cfg.HTTPPort); err != nil {
		return nil, fmt.Errorf("invalid HTTP_PORT %q: %w", cfg.HTTPPort, err)
	}

	if cfg.AppKey == "" {
		return nil, fmt.Errorf("APP_KEY is required (run: go run ./cmd/keygen)")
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

func parseCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func parseBcryptRounds(value string) (int, error) {
	rounds, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid BCRYPT_ROUNDS %q: %w", value, err)
	}
	if rounds < 4 || rounds > 31 {
		return 0, fmt.Errorf("BCRYPT_ROUNDS must be between 4 and 31, got %d", rounds)
	}
	return rounds, nil
}
```

### `ws/internal/crypto/encrypter.go`

Laravel-inspired AES-256-CBC + HMAC-SHA256 MAC:

```go
package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var ErrDecrypt = errors.New("decryption failed")

type payload struct {
	IV    string `json:"iv"`
	Value string `json:"value"`
	MAC   string `json:"mac"`
}

type Encrypter struct {
	keys [][]byte // [0] = current APP_KEY, rest = APP_PREVIOUS_KEYS
}

func NewEncrypter(appKey string, previousKeys []string) (*Encrypter, error) {
	current, err := parseKey(appKey)
	if err != nil {
		return nil, fmt.Errorf("APP_KEY: %w", err)
	}
	if len(current) != 32 {
		return nil, fmt.Errorf("APP_KEY must decode to 32 bytes for AES-256, got %d", len(current))
	}

	keys := [][]byte{current}
	for i, raw := range previousKeys {
		key, err := parseKey(raw)
		if err != nil {
			return nil, fmt.Errorf("APP_PREVIOUS_KEYS[%d]: %w", i, err)
		}
		if len(key) != 32 {
			return nil, fmt.Errorf("APP_PREVIOUS_KEYS[%d] must decode to 32 bytes, got %d", i, len(key))
		}
		keys = append(keys, key)
	}

	return &Encrypter{keys: keys}, nil
}

// EncryptString uses the current APP_KEY only (like Crypt::encryptString).
func (e *Encrypter) EncryptString(plaintext string) (string, error) {
	return e.encryptWithKey(plaintext, e.keys[0])
}

// DecryptString tries APP_KEY first, then APP_PREVIOUS_KEYS (graceful rotation).
func (e *Encrypter) DecryptString(ciphertext string) (string, error) {
	var lastErr error
	for _, key := range e.keys {
		plaintext, err := e.decryptWithKey(ciphertext, key)
		if err == nil {
			return plaintext, nil
		}
		lastErr = err
	}
	return "", fmt.Errorf("%w: %v", ErrDecrypt, lastErr)
}

func (e *Encrypter) encryptWithKey(plaintext string, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	padded := pkcs7Pad([]byte(plaintext), aes.BlockSize)
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		return "", err
	}

	encrypted := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(encrypted, padded)

	ivB64 := base64.StdEncoding.EncodeToString(iv)
	valB64 := base64.StdEncoding.EncodeToString(encrypted)
	mac := computeMAC(ivB64, valB64, key)

	raw, err := json.Marshal(payload{IV: ivB64, Value: valB64, MAC: mac})
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(raw), nil
}

func (e *Encrypter) decryptWithKey(ciphertext string, key []byte) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	var p payload
	if err := json.Unmarshal(raw, &p); err != nil {
		return "", err
	}

	if !hmac.Equal([]byte(p.MAC), []byte(computeMAC(p.IV, p.Value, key))) {
		return "", ErrDecrypt
	}

	iv, err := base64.StdEncoding.DecodeString(p.IV)
	if err != nil {
		return "", err
	}
	encrypted, err := base64.StdEncoding.DecodeString(p.Value)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	if len(encrypted)%aes.BlockSize != 0 {
		return "", ErrDecrypt
	}

	decrypted := make([]byte, len(encrypted))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(decrypted, encrypted)

	plain, err := pkcs7Unpad(decrypted, aes.BlockSize)
	if err != nil {
		return "", err
	}

	return string(plain), nil
}

func parseKey(value string) ([]byte, error) {
	if strings.HasPrefix(value, "base64:") {
		return base64.StdEncoding.DecodeString(strings.TrimPrefix(value, "base64:"))
	}
	return []byte(value), nil
}

func computeMAC(ivB64, valB64 string, key []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(ivB64 + valB64))
	return hex.EncodeToString(mac.Sum(nil))
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	pad := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, pad...)
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, ErrDecrypt
	}
	padding := int(data[len(data)-1])
	if padding == 0 || padding > blockSize {
		return nil, ErrDecrypt
	}
	for _, b := range data[len(data)-padding:] {
		if int(b) != padding {
			return nil, ErrDecrypt
		}
	}
	return data[:len(data)-padding], nil
}
```

---

## 9. Makefile targets

### `ws/Makefile`

Replace (or create) with:

```makefile
DATABASE_URL ?= postgres://postgres:root@localhost:5433/golang_ecommerce?sslmode=disable

.PHONY: migrate-up migrate-down migrate-fresh migrate-fresh-seed migrate-rollback migrate-status migrate-version migrate-create key-generate seed docker-db-up docker-db-down

migrate-up:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate up

migrate-down:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate down

migrate-fresh:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate fresh

migrate-fresh-seed: migrate-fresh seed

migrate-rollback:
	@test -n "$(step)" || (echo 'usage: make migrate-rollback step=1' && exit 1)
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate rollback $(step)

migrate-status:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate status

migrate-version:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate version

migrate-create:
	@test -n "$(name)" || (echo 'usage: make migrate-create name=add_orders_table' && exit 1)
	go run ./cmd/migrate create $(name)

key-generate:
	go run ./cmd/keygen

seed:
	go run ./cmd/seed

docker-db-up:
	docker compose -f deployments/docker-compose.yml up -d db

docker-db-down:
	docker compose -f deployments/docker-compose.yml down
```

> **Windows:** Run `make` from Git Bash in the `ws/` folder. Export `DATABASE_URL` in PowerShell if not using `make`.

---

## 10. Run migrations

```bash
# from ws/
make docker-db-up
make migrate-up
make migrate-status
```

Expected `migrate-status` output (similar to):

```
    Applied At                  Migration
    =======================================
    Mon Aug 31 19:30:12 2026 -- 000001_init_schema.sql
    Mon Aug 31 19:30:13 2026 -- 20260830175534_add_orders_table.sql
    Pending                  -- 20260830181256_add_user_encrypted_api_token.sql
```

On disk the orders file is `20260830_175534_add_orders_table.sql`; status shows goose's internal version name (`20260830175534_…`).

Verify goose history table:

```bash
docker exec -it golang_ecommerce_db psql -U postgres -d golang_ecommerce -c "SELECT * FROM goose_db_version;"
```

Verify app tables:

```bash
docker exec -it golang_ecommerce_db psql -U postgres -d golang_ecommerce -c "\dt"
```

You should see `users`, `product_categories`, `products`, and `goose_db_version`.

Check indexes:

```bash
docker exec -it golang_ecommerce_db psql -U postgres -d golang_ecommerce -c "\di"
```

### `migrate:fresh` and `migrate:rollback --step=N`

```bash
# Drop all tables (via goose down chain) and re-run all migrations
make migrate-fresh

# Same + run seeder (like migrate:fresh --seed)
make migrate-fresh-seed

# Roll back last 1 migration (default Laravel rollback)
make migrate-rollback step=1

# Roll back last 3 migrations (like --step=3)
make migrate-rollback step=3
```

> **Warning:** `migrate-fresh` destroys all data in migrated tables. Use only in local dev.

### Create a new migration later

```bash
make migrate-create name=add_orders_table
# creates: internal/database/migrations/20260831_193045_add_orders_table.sql
# edit the file, then:
make migrate-up
```

> **Do not rename migration files after they have been applied.** Goose tracks versions by integer ID in `goose_db_version`. Renaming a file changes its version and breaks rollbacks / `migrate-fresh`. If you must rename, keep the same `YYYYMMDD` + `HHMMSS` timestamp so the goose version integer stays identical.

---

## 11. Seeders — Laravel-style layout, SQL-first (no ORM)

Go community preference matches your Laravel-to-SQL instinct: **write SQL**, keep Go as a thin orchestrator. No GORM / ent for seeding.

| Laravel | This project |
|---------|--------------|
| `database/migrations/` | `internal/database/migrations/` (goose) |
| `database/seeders/AdminSeeder.php` | `internal/database/seeders/user_seeder.go` + `internal/database/seeders/sql/*.sql` |
| `DatabaseSeeder` calls `$this->call([...])` | `seeder.RunAll(...)` ordered list |
| `php artisan db:seed` | `go run ./cmd/seed` / `make seed` |
| Eloquent `Model::create([...])` | **plain SQL** via `db.Exec` or `//go:embed` `.sql` files |

**Why not put all SQL in `cmd/seed/main.go`?** That file should stay thin (like Artisan). Seed *data* lives under `internal/database/seeders/`.

**Why not 100% pure SQL for users?** Passwords need **bcrypt** and tokens need **`APP_KEY` encryption** — those are Go crypto steps. Categories/products stay pure SQL.

```
ws/internal/database/
├── postgres.go                  # connection pool helper
├── migrations/                  # goose SQL migrations
│   └── 000001_init_schema.sql
└── seeders/                     # like Laravel database/seeders
    ├── sql/
    │   ├── product_categories.sql
    │   └── products.sql
    ├── seeder.go                # interface + RunAll
    ├── user_seeder.go           # bcrypt + encrypt, then parameterized SQL
    └── sql_seeder.go            # executes embedded .sql files
```

> **Note:** Everything database-related lives under `internal/database/` — connection helper, goose migrations, and seeders. The `seeders` package is separate from `database` (the Go package name) but colocated in the same folder tree.

### `ws/internal/database/seeders/sql/product_categories.sql`

```sql
INSERT INTO product_categories (name, slug)
VALUES
    ('Electronics', 'electronics'),
    ('Books', 'books')
ON CONFLICT (slug) DO NOTHING;
```

### `ws/internal/database/seeders/sql/products.sql`

```sql
INSERT INTO products (category_id, name, slug, description, price)
SELECT c.id, p.name, p.slug, p.description, p.price
FROM (
    VALUES
        ('electronics', 'Wireless Mouse', 'wireless-mouse', 'Ergonomic wireless mouse', 29.99),
        ('electronics', 'Mechanical Keyboard', 'mechanical-keyboard', 'RGB mechanical keyboard', 89.99),
        ('books', 'Go in Action', 'go-in-action', 'Practical Go programming book', 39.99)
) AS p(category_slug, name, slug, description, price)
JOIN product_categories c ON c.slug = p.category_slug
ON CONFLICT (slug) DO NOTHING;
```

### `ws/internal/database/seeders/seeder.go`

Like Laravel's `DatabaseSeeder` — defines the contract and run order:

```go
package seeder

import (
	"context"
	"database/sql"
	"fmt"

	"golang-monorepo/internal/config"
	"golang-monorepo/internal/crypto"
)

type Seeder interface {
	Name() string
	Run(ctx context.Context) error
}

type Deps struct {
	DB  *sql.DB
	Cfg *config.Config
	Enc *crypto.Encrypter
}

// RunAll is the DatabaseSeeder equivalent — call seeders in order.
func RunAll(ctx context.Context, deps Deps) error {
	seeders := []Seeder{
		NewUserSeeder(deps),
		NewSQLSeeder(deps.DB, "product_categories", productCategoriesSQL),
		NewSQLSeeder(deps.DB, "products", productsSQL),
	}

	for _, s := range seeders {
		if err := s.Run(ctx); err != nil {
			return fmt.Errorf("seeder %s: %w", s.Name(), err)
		}
	}
	return nil
}
```

### `ws/internal/database/seeders/sql_seeder.go`

Runs pure SQL files via Go's stdlib [`embed`](https://pkg.go.dev/embed) — SQL stays SQL; Go only executes it:

```go
package seeder

import (
	"context"
	"database/sql"
	_ "embed"
)

//go:embed sql/product_categories.sql
var productCategoriesSQL string

//go:embed sql/products.sql
var productsSQL string

type SQLSeeder struct {
	db   *sql.DB
	name string
	sql  string
}

func NewSQLSeeder(db *sql.DB, name, sql string) *SQLSeeder {
	return &SQLSeeder{db: db, name: name, sql: sql}
}

func (s *SQLSeeder) Name() string { return s.name }

func (s *SQLSeeder) Run(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, s.sql)
	return err
}
```

### `ws/internal/database/seeders/user_seeder.go`

Like your `AdminSeeder` — Go prepares hashed/encrypted values, then **parameterized SQL** (still not an ORM):

```go
package seeder

import (
	"context"
	"log"

	"golang.org/x/crypto/bcrypt"
)

type UserSeeder struct {
	deps Deps
}

func NewUserSeeder(deps Deps) *UserSeeder {
	return &UserSeeder{deps: deps}
}

func (s *UserSeeder) Name() string { return "users" }

func (s *UserSeeder) Run(ctx context.Context) error {
	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte("password"),
		s.deps.Cfg.BcryptRounds,
	)
	if err != nil {
		return err
	}

	encryptedToken, err := s.deps.Enc.EncryptString("demo-api-token-for-test-user")
	if err != nil {
		return err
	}

	_, err = s.deps.DB.ExecContext(ctx, `
		INSERT INTO users (name, email, password_hash, encrypted_api_token)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO UPDATE
		SET password_hash = EXCLUDED.password_hash,
		    encrypted_api_token = EXCLUDED.encrypted_api_token,
		    updated_at = NOW()
	`, "Test User", "test@example.com", string(passwordHash), encryptedToken)
	if err != nil {
		return err
	}

	var storedToken string
	if err := s.deps.DB.QueryRowContext(ctx, `
		SELECT encrypted_api_token FROM users WHERE email = $1
	`, "test@example.com").Scan(&storedToken); err != nil {
		return err
	}

	plain, err := s.deps.Enc.DecryptString(storedToken)
	if err != nil {
		return err
	}
	log.Printf("decrypted demo token: %q", plain)

	return nil
}
```

### `ws/cmd/seed/main.go` (thin — like Artisan)

Replace your current fat `cmd/seed/main.go` with:

```go
package main

import (
	"context"
	"log"
	"time"

	"golang-monorepo/internal/database/seeders"
	"golang-monorepo/internal/config"
	"golang-monorepo/internal/crypto"
	"golang-monorepo/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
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
		DB:  db,
		Cfg: cfg,
		Enc: enc,
	}); err != nil {
		log.Fatalf("seed failed: %v", err)
	}

	log.Println("seed completed")
}
```

> **Import:** `golang-monorepo/internal/database/seeders` → package name `seeder` → `seeder.RunAll`.  
> **Run goose from `ws/`** so the relative path `internal/database/migrations` resolves correctly.

Run the seeder (ensure `.env` has `APP_KEY`):

```bash
make key-generate   # copy output into .env
make seed
```

Verify data:

```bash
docker exec -it golang_ecommerce_db psql -U postgres -d golang_ecommerce -c "SELECT email, encrypted_api_token IS NOT NULL AS has_encrypted_token FROM users;"
docker exec -it golang_ecommerce_db psql -U postgres -d golang_ecommerce -c "SELECT name, slug, price FROM products;"
```

Expected seeder log: `decrypted demo token: "demo-api-token-for-test-user"`

Demo login (for a later auth step): `test@example.com` / `password`

### Test key rotation

1. Seed with `APP_KEY=base64:OLD...`
2. Copy old key to `APP_PREVIOUS_KEYS`, set new `APP_KEY`, run `make seed` again
3. Seeder should still log the decrypted token — decrypt tried previous key if needed

### Adding a new seeder later

1. Prefer a new file under `internal/database/seeders/sql/` for static data
2. `//go:embed` it in `sql_seeder.go` (or a dedicated file)
3. Append to the slice in `RunAll` — same idea as `$this->call([ProductSeeder::class])`

No ORM. No model magic. Just SQL + a tiny Go runner.

---

## 12. Verify end-to-end

**Terminal 1 — API**

```bash
cd ws
go run ./cmd/api
```

**Terminal 2 — health check**

```bash
curl -i http://localhost:8080/up
```

Expected when DB is up:

```json
{"status":"ok","database":"ok"}
```

Expected when DB is down:

```json
{"status":"degraded","database":"down"}
```

Status code should be `503` when DB is down.

---

## Common mistakes

| Problem | Fix |
|---------|-----|
| `invalid BCRYPT_ROUNDS` | Must be integer 4–31; default is `12` |
| `migrate fresh` fails | Ensure every migration has a valid `-- +goose Down` section; drop dependent tables before parent tables (e.g. `user_prestige` before `orders`); do not rename applied migration files |
| `APP_KEY is required` | Run `make key-generate` and paste into `.env` |
| `seed failed` after key rotation | Ensure old key is in `APP_PREVIOUS_KEYS` (comma-separated) |
| `decryption failed` | Token was encrypted with a key not in `APP_KEY` or `APP_PREVIOUS_KEYS` |
| `connect database: DATABASE_URL is required` | Export vars or use `.env` — Go does not load `.env` automatically unless you add godotenv |
| `connection refused` on `:5433` | Run `make docker-db-up` first |
| `found wrong migration type` / parse error | File must have `-- +goose Up` before SQL; Down section after Up |
| Old `000001_init_schema.up.sql` files | Remove them — goose uses one `.sql` file, not `.up.sql` / `.down.sql` pairs |
| `ON CONFLICT (email)` fails | Migration must create `UNIQUE INDEX idx_users_email` — re-run `migrate-up` |
| Import path errors | All imports must start with `golang-monorepo/...` matching your `go.mod` |
| goose deps disappear from `go.mod` | Run `go mod tidy` **after** `cmd/migrate/` exists and imports goose |

### Optional: auto-load `.env` in dev

Add to `config.Load()` later (Step 03+) if you want:

```bash
go get github.com/joho/godotenv
```

```go
import "github.com/joho/godotenv"

func Load() (*Config, error) {
	_ = godotenv.Load() // ignore error if .env missing
	// ...
}
```

---

## File map (quick copy checklist)

| File | Action |
|------|--------|
| `deployments/docker-compose.yml` | Create — section 2 |
| `deployments/Dockerfile` | Create — section 2 |
| `internal/database/migrations/000001_init_schema.sql` | Create — section 3 (replace old root `migrations/` if any) |
| `cmd/migrate/main.go` | Create — section 4 |
| `cmd/migrate/fs.go` | Create — section 4 |
| `cmd/migrate/create.go` | Create — section 4 |
| `internal/database/postgres.go` | Create — section 5 |
| `internal/handler/health_handler.go` | Replace — section 6 |
| `internal/handler/routes.go` | Replace — section 6 |
| `cmd/api/main.go` | Replace — section 7 |
| `internal/config/config.go` | Replace — section 8 |
| `internal/crypto/encrypter.go` | Create — section 8 |
| `cmd/keygen/main.go` | Create — section 8 |
| `internal/database/seeders/sql/*.sql` | Create — section 11 |
| `internal/database/seeders/seeder.go` | Create — section 11 |
| `internal/database/seeders/sql_seeder.go` | Create — section 11 |
| `internal/database/seeders/user_seeder.go` | Create — section 11 |
| `cmd/seed/main.go` | Replace (thin runner) — section 11 |
| `Makefile` | Replace — section 9 |
| `.env.example` | Update — section 7 |

Then run: `make key-generate` → paste into `.env` → `go mod tidy` → `make docker-db-up` → `make migrate-up` → `make seed` → `go run ./cmd/api`

---

## Done? What's next

When everything passes, you are ready for **Step 03**:

- `internal/domain`, `repository`, `service` layers
- Products CRUD API (`GET/POST/PATCH/DELETE /api/v1/products`)
- Standard JSON response envelope
- Thin handlers calling services

Continue with [03-products-crud.md](./03-products-crud.md).
