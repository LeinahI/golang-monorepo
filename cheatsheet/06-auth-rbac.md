# Step 06 — Auth & RBAC (JWT + Role Guards)

**Goal:** Add user roles, JWT login/register, auth middleware on the Go API, and login/register + route guards on the React site.

**Time:** ~2–3 hours  
**Prerequisite:** Step 05 complete (catalog loads from API; `auth-store.ts` scaffold exists)

**Module path:** `golang-monorepo`

---

## What you will have when done

```
ws/
├── internal/
│   ├── auth/
│   │   └── jwt.go                    # sign + verify JWT
│   ├── domain/
│   │   ├── user.go                   # User, Role, auth DTOs
│   │   ├── context.go                # user in request context
│   │   └── errors.go                 # + ErrUnauthorized, ErrForbidden
│   ├── repository/
│   │   └── user_repository.go
│   ├── service/
│   │   └── auth_service.go
│   ├── middleware/
│   │   ├── auth.go                   # Bearer JWT → context
│   │   └── rbac.go                   # RequireRole(...)
│   └── handler/
│       ├── auth_handler.go
│       ├── chain.go                  # wrap HandlerFuncs
│       └── routes.go                 # protected mutations
├── internal/database/migrations/
│   └── *_add_user_role.sql
└── configs/seeder.yaml               # demo users per role

site/apps/web/src/
├── api/auth.ts
├── features/auth/
│   ├── login-page.tsx
│   └── register-page.tsx
├── components/auth/
│   ├── require-auth.tsx
│   └── require-role.tsx
├── stores/auth-store.ts              # + persist
└── router.tsx                        # /login, /register, guards
```

---

## Roles & permissions (Step 06 scope)

| Role | DB value | Register default? | Step 06 API access |
|------|----------|-------------------|---------------------|
| **User** | `user` | Yes (public register) | Public catalog reads; auth required later for orders |
| **Cashier** | `cashier` | No (seeded / admin creates later) | Product **mutations** (POST/PATCH/DELETE) |
| **Super Admin** | `super_admin` | No (seeded) | Same as cashier in Step 06; prestige/cashier mgmt in Step 09 |

**Public (no token):** `GET /up`, `GET /api/v1/products*`, `GET /api/v1/categories*`, `POST /api/v1/auth/login`, `POST /api/v1/auth/register`

**Protected — cashier OR super_admin:** `POST/PATCH/DELETE /api/v1/products`

**Protected — any authenticated user:** `GET /api/v1/auth/me`

Order routes get protected in Step 08.

---

## Checklist

### Backend (`ws/`)

- [ ] 1. Install `github.com/golang-jwt/jwt/v5`
- [ ] 2. Migration: `role` column on `users`
- [ ] 3. Domain: `User`, `Role`, context helpers, errors
- [ ] 4. `internal/auth/jwt.go` + config (`JWT_SECRET`, `JWT_TTL_HOURS`)
- [ ] 5. `user_repository.go` + `auth_service.go`
- [ ] 6. `auth_handler.go` (login, register, me)
- [ ] 7. `middleware/auth.go` + `middleware/rbac.go`
- [ ] 8. Protect product mutations in `routes.go`
- [ ] 9. Update seeder (3 demo users)
- [ ] 10. Verify with `curl`

### Frontend (`site/`)

- [ ] 11. `api/auth.ts` + axios Bearer interceptor
- [ ] 12. Persist `auth-store`
- [ ] 13. Login + register pages
- [ ] 14. `RequireAuth` / `RequireRole` wrappers
- [ ] 15. Update router + app shell (login/logout)

---

## Part A — Backend

### 1. Install JWT library

From `ws/`:

```bash
go get github.com/golang-jwt/jwt/v5
go mod tidy
```

---

### 2. Migration — user role

```bash
make migrate-create name=add_user_role
```

Edit the generated file under `ws/internal/database/migrations/`:

```sql
-- +goose Up
ALTER TABLE users
    ADD COLUMN role VARCHAR(50) NOT NULL DEFAULT 'user'
    CHECK (role IN ('super_admin', 'cashier', 'user'));

CREATE INDEX idx_users_role ON users (role);

-- +goose Down
DROP INDEX IF EXISTS idx_users_role;
ALTER TABLE users DROP COLUMN IF EXISTS role;
```

Apply:

```bash
make migrate-up
```

---

### 3. Domain

#### Update `ws/internal/domain/errors.go`

Add:

```go
var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)
```

#### `ws/internal/domain/user.go`

```go
package domain

import "time"

type Role string

const (
	RoleSuperAdmin Role = "super_admin"
	RoleCashier    Role = "cashier"
	RoleUser       Role = "user"
)

func (r Role) IsValid() bool {
	switch r {
	case RoleSuperAdmin, RoleCashier, RoleUser:
		return true
	default:
		return false
	}
}

type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
	Role         Role
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// PublicUser is returned in JSON — never include password_hash.
type PublicUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  Role   `json:"role"`
}

type RegisterInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	User  PublicUser `json:"user"`
	Token string     `json:"token"`
}
```

#### `ws/internal/domain/context.go`

```go
package domain

import "context"

type contextKey string

const userContextKey contextKey = "authUser"

type AuthClaims struct {
	UserID string
	Email  string
	Role   Role
}

func ContextWithUser(ctx context.Context, claims AuthClaims) context.Context {
	return context.WithValue(ctx, userContextKey, claims)
}

func UserFromContext(ctx context.Context) (AuthClaims, bool) {
	claims, ok := ctx.Value(userContextKey).(AuthClaims)
	return claims, ok
}
```

---

### 4. JWT service

#### Update `ws/internal/config/config.go`

Add fields:

```go
JWTSecret   string
JWTTTLHours int
```

In `Load()`:

```go
jwtTTLHours, err := strconv.Atoi(getEnv("JWT_TTL_HOURS", "24"))
if err != nil {
	return nil, fmt.Errorf("invalid JWT_TTL_HOURS %q: %w", getEnv("JWT_TTL_HOURS", "24"), err)
}

// inside cfg := &Config{ ... }
JWTSecret:   getEnv("JWT_SECRET", ""),
JWTTTLHours: jwtTTLHours,
```

After `AppKey` check:

```go
if cfg.JWTSecret == "" {
	return nil, fmt.Errorf("JWT_SECRET is required")
}
if len(cfg.JWTSecret) < 32 {
	return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
}
```

#### `ws/.env.example`

Add:

```env
JWT_SECRET=change-me-to-a-long-random-string-at-least-32-chars
JWT_TTL_HOURS=24
```

Generate a secret (similar to APP_KEY):

```bash
go run ./cmd/keygen
# copy output value into JWT_SECRET= (without APP_KEY= prefix if you prefer a raw string)
```

#### `ws/internal/auth/jwt.go`

```go
package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"golang-monorepo/internal/domain"
)

type JWTService struct {
	secret []byte
	ttl    time.Duration
}

func NewJWTService(secret string, ttlHours int) *JWTService {
	return &JWTService{
		secret: []byte(secret),
		ttl:    time.Duration(ttlHours) * time.Hour,
	}
}

type claims struct {
	Role  domain.Role `json:"role"`
	Email string      `json:"email"`
	jwt.RegisteredClaims
}

func (s *JWTService) Sign(user domain.PublicUser) (string, error) {
	now := time.Now()
	c := claims{
		Role:  user.Role,
		Email: user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	return token.SignedString(s.secret)
}

func (s *JWTService) Parse(tokenString string) (domain.AuthClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &claims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.secret, nil
	})
	if err != nil {
		return domain.AuthClaims{}, fmt.Errorf("%w: %v", domain.ErrUnauthorized, err)
	}

	c, ok := token.Claims.(*claims)
	if !ok || !token.Valid {
		return domain.AuthClaims{}, domain.ErrUnauthorized
	}

	return domain.AuthClaims{
		UserID: c.Subject,
		Email:  c.Email,
		Role:   c.Role,
	}, nil
}
```

---

### 5. User repository

#### `ws/internal/repository/user_repository.go`

```go
package repository

import (
	"context"
	"database/sql"
	"errors"

	"golang-monorepo/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	return r.scanUser(r.db.QueryRowContext(ctx, `
		SELECT uuid, name, email, password_hash, role, created_at, updated_at
		FROM users WHERE email = $1
	`, email))
}

func (r *UserRepository) GetByUUID(ctx context.Context, userUUID string) (domain.User, error) {
	return r.scanUser(r.db.QueryRowContext(ctx, `
		SELECT uuid, name, email, password_hash, role, created_at, updated_at
		FROM users WHERE uuid = $1
	`, userUUID))
}

func (r *UserRepository) Create(ctx context.Context, name, email, passwordHash string, role domain.Role) (domain.User, error) {
	var userUUID string
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO users (name, email, password_hash, role)
		VALUES ($1, $2, $3, $4)
		RETURNING uuid
	`, name, email, passwordHash, role).Scan(&userUUID)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.User{}, domain.ErrConflict
		}
		return domain.User{}, err
	}
	return r.GetByUUID(ctx, userUUID)
}

func (r *UserRepository) scanUser(row *sql.Row) (domain.User, error) {
	var u domain.User
	var role string
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &role, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	u.Role = domain.Role(role)
	return u, nil
}

func (r *UserRepository) ToPublic(u domain.User) domain.PublicUser {
	return domain.PublicUser{
		ID:    u.ID,
		Name:  u.Name,
		Email: u.Email,
		Role:  u.Role,
	}
}
```

---

### 6. Auth service

#### `ws/internal/service/auth_service.go`

```go
package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"golang-monorepo/internal/auth"
	"golang-monorepo/internal/config"
	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

type AuthService struct {
	users *repository.UserRepository
	jwt   *auth.JWTService
	cfg   *config.Config
}

func NewAuthService(users *repository.UserRepository, jwt *auth.JWTService, cfg *config.Config) *AuthService {
	return &AuthService{users: users, jwt: jwt, cfg: cfg}
}

func (s *AuthService) Register(ctx context.Context, in domain.RegisterInput) (domain.AuthResponse, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))
	in.Password = strings.TrimSpace(in.Password)

	if in.Name == "" || in.Email == "" || in.Password == "" {
		return domain.AuthResponse{}, fmt.Errorf("%w: name, email, and password are required", domain.ErrInvalid)
	}
	if !emailPattern.MatchString(in.Email) {
		return domain.AuthResponse{}, fmt.Errorf("%w: invalid email", domain.ErrInvalid)
	}
	if len(in.Password) < 8 {
		return domain.AuthResponse{}, fmt.Errorf("%w: password must be at least 8 characters", domain.ErrInvalid)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.cfg.BcryptRounds)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	user, err := s.users.Create(ctx, in.Name, in.Email, string(hash), domain.RoleUser)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	return s.buildAuthResponse(user)
}

func (s *AuthService) Login(ctx context.Context, in domain.LoginInput) (domain.AuthResponse, error) {
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))

	user, err := s.users.GetByEmail(ctx, in.Email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.AuthResponse{}, fmt.Errorf("%w: invalid credentials", domain.ErrUnauthorized)
		}
		return domain.AuthResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return domain.AuthResponse{}, fmt.Errorf("%w: invalid credentials", domain.ErrUnauthorized)
	}

	return s.buildAuthResponse(user)
}

func (s *AuthService) Me(ctx context.Context, userUUID string) (domain.PublicUser, error) {
	user, err := s.users.GetByUUID(ctx, userUUID)
	if err != nil {
		return domain.PublicUser{}, err
	}
	return s.users.ToPublic(user), nil
}

func (s *AuthService) buildAuthResponse(user domain.User) (domain.AuthResponse, error) {
	public := s.users.ToPublic(user)
	token, err := s.jwt.Sign(public)
	if err != nil {
		return domain.AuthResponse{}, err
	}
	return domain.AuthResponse{User: public, Token: token}, nil
}
```

Add `"errors"` to imports in auth_service.go.

---

### 7. Auth middleware

#### `ws/internal/middleware/auth.go`

```go
package middleware

import (
	"net/http"
	"strings"

	"golang-monorepo/internal/auth"
	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
)

func Authenticate(jwt *auth.JWTService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				response.Fail(w, http.StatusUnauthorized, "Authorization header required.", nil)
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				response.Fail(w, http.StatusUnauthorized, "Invalid authorization header.", nil)
				return
			}

			claims, err := jwt.Parse(parts[1])
			if err != nil {
				response.FromError(w, err)
				return
			}

			ctx := domain.ContextWithUser(r.Context(), claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
```

#### `ws/internal/middleware/rbac.go`

```go
package middleware

import (
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
)

func RequireRoles(roles ...domain.Role) func(http.Handler) http.Handler {
	allowed := make(map[domain.Role]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := domain.UserFromContext(r.Context())
			if !ok {
				response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
				return
			}

			if _, ok := allowed[claims.Role]; !ok {
				response.Fail(w, http.StatusForbidden, "Forbidden.", nil)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
```

#### Update `ws/internal/handler/response/response.go`

Add cases in `FromError`:

```go
case errors.Is(err, domain.ErrUnauthorized):
	Fail(w, http.StatusUnauthorized, err.Error(), nil)
case errors.Is(err, domain.ErrForbidden):
	Fail(w, http.StatusForbidden, err.Error(), nil)
```

---

### 8. Auth handler + route chaining

#### `ws/internal/handler/chain.go`

```go
package handler

import "net/http"

type Middleware func(http.Handler) http.Handler

func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func ChainFunc(h http.HandlerFunc, mws ...Middleware) http.HandlerFunc {
	return Chain(h, mws...).ServeHTTP
}
```

#### `ws/internal/handler/auth_handler.go`

```go
package handler

import (
	"encoding/json"
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var in domain.RegisterInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	result, err := h.svc.Register(r.Context(), in)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Created(w, "Registration successful.", result)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in domain.LoginInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	result, err := h.svc.Login(r.Context(), in)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Login successful.", result)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := domain.UserFromContext(r.Context())
	if !ok {
		response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
		return
	}

	user, err := h.svc.Me(r.Context(), claims.UserID)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Authenticated user.", user)
}
```

#### Update `ws/internal/handler/routes.go`

Key changes: wire JWT + auth; protect mutations.

```go
package handler

import (
	"database/sql"
	"net/http"

	"golang-monorepo/internal/auth"
	"golang-monorepo/internal/config"
	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/middleware"
	"golang-monorepo/internal/repository"
	"golang-monorepo/internal/service"
)

func NewRouter(cfg *config.Config, db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	jwtSvc := auth.NewJWTService(cfg.JWTSecret, cfg.JWTTTLHours)

	userRepo := repository.NewUserRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)

	authSvc := service.NewAuthService(userRepo, jwtSvc, cfg)
	productSvc := service.NewProductService(productRepo)
	categorySvc := service.NewCategoryService(categoryRepo, productRepo)

	authHandler := NewAuthHandler(authSvc)
	products := NewProductHandler(productSvc)
	categories := NewCategoryHandler(categorySvc)

	authenticate := middleware.Authenticate(jwtSvc)
	staffOnly := middleware.RequireRoles(domain.RoleCashier, domain.RoleSuperAdmin)

	mux.HandleFunc("GET /up", Health(db))

	// Auth (public)
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.Handle("GET /api/v1/auth/me", Chain(http.HandlerFunc(authHandler.Me), authenticate))

	// Products — reads public, writes staff-only
	mux.HandleFunc("GET /api/v1/products", products.List)
	mux.HandleFunc("GET /api/v1/products/{id}", products.Get)
	mux.Handle("POST /api/v1/products", Chain(http.HandlerFunc(products.Create), authenticate, staffOnly))
	mux.Handle("PATCH /api/v1/products/{id}", Chain(http.HandlerFunc(products.Update), authenticate, staffOnly))
	mux.Handle("DELETE /api/v1/products/{id}", Chain(http.HandlerFunc(products.Delete), authenticate, staffOnly))

	// Categories — read-only (CRUD in Step 07)
	mux.HandleFunc("GET /api/v1/categories", categories.List)
	mux.HandleFunc("GET /api/v1/categories/{slug}/products", categories.Products)

	var h http.Handler = mux
	h = middleware.Logging(h)
	h = middleware.CORS(cfg, h)
	return h
}
```

> **Note:** Go 1.22+ `ServeMux` accepts `Handle` for `http.Handler` (middleware chains) and `HandleFunc` for plain handlers.

---

### 9. Seeder — demo users per role

#### Update `ws/configs/seeder.yaml`

```yaml
demo_users:
  - name: Super Admin
    email: super@example.com
    password: password
    role: super_admin
    api_token: demo-super-admin-token
  - name: Cashier
    email: cashier@example.com
    password: password
    role: cashier
    api_token: demo-cashier-token
  - name: Test User
    email: test@example.com
    password: G0l@ng2026
    role: user
    api_token: demo-user-token
```

#### Update `ws/internal/config/seeder.go`

Replace `DefaultUser` with `DemoUsers` slice and a `DemoUser` struct including `Role`.

#### Update `ws/internal/database/seeders/user_seeder.go`

Loop `deps.SeederCfg.DemoUsers`, insert with role + encrypted api_token.

Re-seed:

```bash
make seed
```

---

### 10. Verify backend with curl

```bash
# Register (always role=user)
curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Jane","email":"jane@example.com","password":"password123"}' | jq

# Login as cashier
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"cashier@example.com","password":"password"}' | jq -r '.data.token')

# Me
curl -s http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer $TOKEN" | jq

# Create product (staff) — should succeed
curl -s -X POST http://localhost:8080/api/v1/products \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"category_id":"PASTE_CATEGORY_UUID","name":"Test","slug":"test-auth","price":"9.99"}' | jq

# Login as regular user — POST product should 403
USER_TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"G0l@ng2026"}' | jq -r '.data.token')

curl -s -o /dev/null -w "%{http_code}\n" -X POST http://localhost:8080/api/v1/products \
  -H "Authorization: Bearer $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"category_id":"PASTE_CATEGORY_UUID","name":"Nope","slug":"nope","price":"1.00"}'
# Expected: 403
```

---

## Part B — Frontend

### 11. Auth API + axios interceptor

#### `site/apps/web/src/types/api.ts`

Add:

```ts
export type PublicUser = {
  id: string
  name: string
  email: string
  role: UserRole
}

export type AuthResponse = {
  user: PublicUser
  token: string
}

export type LoginInput = {
  email: string
  password: string
}

export type RegisterInput = {
  name: string
  email: string
  password: string
}
```

#### `site/apps/web/src/api/auth.ts`

```ts
import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope, AuthResponse, LoginInput, PublicUser, RegisterInput } from "@/types/api"

export function login(input: LoginInput) {
  return unwrap(
    apiClient.post<ApiEnvelope<AuthResponse>>("/api/v1/auth/login", input),
  )
}

export function register(input: RegisterInput) {
  return unwrap(
    apiClient.post<ApiEnvelope<AuthResponse>>("/api/v1/auth/register", input),
  )
}

export function fetchMe() {
  return unwrap(apiClient.get<ApiEnvelope<PublicUser>>("/api/v1/auth/me"))
}
```

#### Update `site/apps/web/src/api/client.ts`

Add at bottom of file:

```ts
import { useAuthStore } from "@/stores/auth-store"

export function setupApiAuth() {
  apiClient.interceptors.request.use((config) => {
    const token = useAuthStore.getState().token
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  })

  apiClient.interceptors.response.use(
    (response) => response,
    (error) => {
      if (error.response?.status === 401) {
        useAuthStore.getState().clearSession()
      }
      return Promise.reject(error)
    },
  )
}
```

Call `setupApiAuth()` in `main.tsx` before render.

---

### 12. Persist auth store

#### Update `site/apps/web/src/stores/auth-store.ts`

```ts
import { create } from "zustand"
import { persist } from "zustand/middleware"

import type { PublicUser, UserRole } from "@/types/api"

type AuthState = {
  user: PublicUser | null
  token: string | null
  setSession: (user: PublicUser, token: string) => void
  clearSession: () => void
  hasRole: (...roles: UserRole[]) => boolean
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      token: null,
      setSession: (user, token) => set({ user, token }),
      clearSession: () => set({ user: null, token: null }),
      hasRole: (...roles) => {
        const user = get().user
        return user ? roles.includes(user.role) : false
      },
    }),
    { name: "auth-storage" },
  ),
)
```

---

### 13. Login & register pages

Add shadcn components:

```bash
cd site
npx shadcn@latest add input label card -c apps/web
```

#### `site/apps/web/src/features/auth/login-page.tsx`

```tsx
import { useState } from "react"
import { Link, useNavigate } from "react-router-dom"

import { Button } from "@workspace/ui/components/button"
import { Card, CardContent, CardHeader, CardTitle } from "@workspace/ui/components/card"
import { Input } from "@workspace/ui/components/input"
import { Label } from "@workspace/ui/components/label"
import { login } from "@/api/auth"
import { useAuthStore } from "@/stores/auth-store"

export function LoginPage() {
  const navigate = useNavigate()
  const setSession = useAuthStore((s) => s.setSession)
  const [email, setEmail] = useState("")
  const [password, setPassword] = useState("")
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    setLoading(true)
    setError(null)
    try {
      const data = await login({ email, password })
      setSession(data.user, data.token)
      navigate("/")
    } catch (err) {
      setError(err instanceof Error ? err.message : "Login failed")
    } finally {
      setLoading(false)
    }
  }

  return (
    <Card className="mx-auto max-w-md">
      <CardHeader>
        <CardTitle>Login</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="email">Email</Label>
            <Input id="email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
          </div>
          <div className="space-y-2">
            <Label htmlFor="password">Password</Label>
            <Input id="password" type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
          </div>
          {error && <p className="text-destructive text-sm">{error}</p>}
          <Button type="submit" className="w-full" disabled={loading}>
            {loading ? "Signing in…" : "Sign in"}
          </Button>
        </form>
        <p className="mt-4 text-sm text-muted-foreground">
          No account? <Link to="/register" className="underline">Register</Link>
        </p>
      </CardContent>
    </Card>
  )
}
```

Create `register-page.tsx` similarly calling `register()` — registration always creates a **user** role account.

---

### 14. Route guards

#### `site/apps/web/src/components/auth/require-auth.tsx`

```tsx
import { Navigate, Outlet, useLocation } from "react-router-dom"

import { useAuthStore } from "@/stores/auth-store"

export function RequireAuth() {
  const token = useAuthStore((s) => s.token)
  const location = useLocation()

  if (!token) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />
  }

  return <Outlet />
}
```

#### `site/apps/web/src/components/auth/require-role.tsx`

```tsx
import { Navigate, Outlet } from "react-router-dom"

import type { UserRole } from "@/types/api"
import { useAuthStore } from "@/stores/auth-store"

type Props = {
  roles: UserRole[]
}

export function RequireRole({ roles }: Props) {
  const hasRole = useAuthStore((s) => s.hasRole(...roles))

  if (!hasRole) {
    return <Navigate to="/" replace />
  }

  return <Outlet />
}
```

---

### 15. Router + app shell

#### Update `site/apps/web/src/router.tsx`

```tsx
import { createBrowserRouter } from "react-router-dom"

import { RequireAuth } from "@/components/auth/require-auth"
import { RequireRole } from "@/components/auth/require-role"
import { AppShell } from "@/components/layout/app-shell"
import { LoginPage } from "@/features/auth/login-page"
import { RegisterPage } from "@/features/auth/register-page"
import { CatalogPage } from "@/features/catalog/catalog-page"

export const router = createBrowserRouter([
  {
    path: "/",
    element: <AppShell />,
    children: [
      { index: true, element: <CatalogPage /> },
      { path: "login", element: <LoginPage /> },
      { path: "register", element: <RegisterPage /> },
      {
        element: <RequireAuth />,
        children: [
          // Step 08: { path: "cart", element: <CartPage /> },
        ],
      },
      {
        element: <RequireRole roles={["cashier", "super_admin"]} />,
        children: [
          // Step 07: { path: "admin", element: <AdminPage /> },
        ],
      },
    ],
  },
])
```

#### Update `app-shell.tsx` nav

Show **Login** when logged out; show user name + **Logout** when logged in:

```tsx
const user = useAuthStore((s) => s.user)
const clearSession = useAuthStore((s) => s.clearSession)

// in nav:
{user ? (
  <>
    <span className="text-sm text-muted-foreground">{user.name} ({user.role})</span>
    <Button variant="ghost" onClick={() => clearSession()}>Logout</Button>
  </>
) : (
  <Button variant="ghost" render={<Link to="/login" />} nativeButton={false}>Login</Button>
)}
```

---

## Auth flow diagram

```
Login form
    → POST /api/v1/auth/login
    → { user, token }
    → Zustand persist + axios Authorization header

Protected API call
    → middleware.Authenticate (JWT parse)
    → domain.ContextWithUser
    → middleware.RequireRoles (optional)
    → handler
```

---

## Common mistakes

| Problem | Fix |
|---------|-----|
| `JWT_SECRET is required` | Add to `ws/.env`, min 32 chars |
| `401` on `/auth/me` | Send `Authorization: Bearer <token>` |
| `403` creating product as user | Expected — only cashier/super_admin |
| CORS preflight drops Authorization | `Access-Control-Allow-Headers` must include `Authorization` (Step 04) |
| Token lost on refresh | Use Zustand `persist` on auth store |
| Register creates cashier | Backend must hardcode `domain.RoleUser` on register |
| `asChild` on login Button | Use `render={<Link />}` + `nativeButton={false}` (Base UI) |

---

## File map

| File | Action |
|------|--------|
| `ws/internal/database/migrations/*_add_user_role.sql` | Create |
| `ws/internal/domain/user.go` | Create |
| `ws/internal/domain/context.go` | Create |
| `ws/internal/domain/errors.go` | Update |
| `ws/internal/auth/jwt.go` | Create |
| `ws/internal/config/config.go` | Update |
| `ws/internal/repository/user_repository.go` | Create |
| `ws/internal/service/auth_service.go` | Create |
| `ws/internal/middleware/auth.go` | Create |
| `ws/internal/middleware/rbac.go` | Create |
| `ws/internal/handler/auth_handler.go` | Create |
| `ws/internal/handler/chain.go` | Create |
| `ws/internal/handler/routes.go` | Update |
| `ws/internal/handler/response/response.go` | Update |
| `ws/configs/seeder.yaml` | Update |
| `site/apps/web/src/api/auth.ts` | Create |
| `site/apps/web/src/stores/auth-store.ts` | Update |
| `site/apps/web/src/features/auth/*` | Create |
| `site/apps/web/src/components/auth/*` | Create |

---

## Done? What's next

When login, role guards, and protected product mutations work, continue with **Step 07**:

- Admin UI: product & category CRUD (cashier + super_admin)
- TanStack Query `useMutation` + cache invalidation
- shadcn Data Table + dialog forms

Continue with [07-admin-crud.md](./07-admin-crud.md).
