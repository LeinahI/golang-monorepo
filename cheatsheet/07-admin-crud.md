# Step 07 — Permission-Based RBAC + Admin CRUD

**Goal:** Replace Step 06's single `users.role` enum with **many roles × many permissions**, protect every admin API by `resource:action`, and build cashier admin UI (products & categories Data Tables) where **nav and buttons only appear if the user has that permission**.

**Time:** ~3–4 hours  
**Prerequisite:** Step 06 complete (JWT login works)

**Module path:** `golang-monorepo`

---

## Your RBAC model (what we're building)

Step 06 used three fixed roles (`super_admin`, `cashier`, `user`). Step 07 upgrades to **dynamic roles with feature permissions**:

| Role slug | Example permissions | Can open in admin UI |
|-----------|---------------------|----------------------|
| `cashier` | `categories:create/read/update`, `products:create/read/update/delete` | Products + Categories pages only |
| `cashier_two` | `user_prestige:create/read/update`, `payments:create/read/update` | Prestige + Payments pages only (UI stubbed until Steps 08–09) |
| `super_admin` | **All** permissions | Everything + role management (Step 09) |
| `user` | *(none)* | Shop only — no `/admin` |

**Rules:**

- A user can have **one or more roles** (`user_roles`).
- Each role grants **many permissions** (`role_permissions`).
- Permission format: `{resource}:{action}` — e.g. `products:delete`.
- **Backend enforces** every mutation; **frontend hides** routes/buttons the user cannot use.
- `cashier` **cannot** open Prestige or Payments admin — no `user_prestige:*` or `payments:*` permissions.

```
User ──► user_roles ──► roles ──► role_permissions ──► permissions
                                                              │
                                         categories:create     │
                                         products:delete       │
                                         user_prestige:read    │
                                         payments:update       │
```

---

## What changes from Step 06

| Step 06 | Step 07 |
|---------|---------|
| `users.role` column | `roles`, `permissions`, `user_roles`, `role_permissions` tables |
| `RequireRoles(cashier, super_admin)` | `RequirePermission("products", "create")` |
| JWT claim `role` | JWT = identity only; permissions loaded from DB on each request |
| `/auth/me` returns `{ id, role }` | Returns `{ id, roles[], permissions[] }` |
| `hasRole()` in React | `can("products", "delete")` |

---

## Resources & actions (this project)

| Resource | Used for | Step 07 API/UI |
|----------|----------|----------------|
| `categories` | Product categories | Full CRU API + admin table (delete optional / super_admin) |
| `products` | Catalog items | Admin table + existing CRUD wired to permissions |
| `user_prestige` | Prestige pass mgmt | Permissions seeded; admin page placeholder → Step 09 |
| `payments` | Cashier payment acceptance | Permissions seeded; admin page placeholder → Step 08–09 |

| Action | Meaning |
|--------|---------|
| `create` | POST |
| `read` | GET (admin views) |
| `update` | PATCH |
| `delete` | DELETE |

Public shop routes (`GET /api/v1/products`, `GET /api/v1/categories`) stay **public** — no permission required.

---

## What you will have when done

```
ws/internal/
├── domain/
│   ├── permission.go          # Resource, Action, Permission helpers
│   └── context.go             # AuthClaims + Permissions in context
├── repository/
│   ├── permission_repository.go
│   └── category_repository.go # + Create, Update, Delete
├── service/
│   └── category_service.go    # + mutations
├── middleware/
│   └── permission.go          # RequirePermission(resource, action)
└── handler/
    ├── category_handler.go    # + Create, Update, Delete
    └── routes.go              # permission chains per route

site/apps/web/src/
├── hooks/
│   ├── use-permissions.ts     # can(resource, action)
│   └── use-admin-*.ts         # useMutation + invalidation
├── components/auth/
│   └── require-permission.tsx
├── features/admin/
│   ├── admin-layout.tsx       # nav filtered by permissions
│   ├── products/
│   │   ├── products-table.tsx
│   │   └── product-form-dialog.tsx
│   └── categories/
│       ├── categories-table.tsx
│       └── category-form-dialog.tsx
└── router.tsx                 # /admin/* guarded by :read permissions
```

---

## Checklist

### Backend (follow in order for auth upgrade)

- [ ] 1. Migration: RBAC tables + drop `users.role`
- [ ] 2. Domain: `permission.go`, `context.go`, `user.go`, `errors.go`
- [ ] 3. `permission_repository.go` — `LoadForUser`
- [ ] 4. Read **§4 Auth upgrade** (flow diagram)
- [ ] 5. `jwt.go` — identity only (section 5)
- [ ] 6. `middleware/auth.go` — JWT + LoadForUser (section 6)
- [ ] 7. `middleware/permission.go`; delete `rbac.go` (section 7)
- [ ] 8. `user_repository.go` — Create via `user_roles` (section 8)
- [ ] 9. `auth_service.go` — buildAuthResponse + Register (section 9)
- [ ] 10. `routes.go` — permRepo + RequirePermission (section 10)
- [ ] 11. Category CRUD API (section 11)
- [ ] 12. Seeder: `demo_users` + `user_seeder.go` (section 12)
- [ ] 13. Verify with curl (section 13)

### Frontend

- [ ] 10. Extend auth store: `permissions`, `can()`
- [ ] 11. `RequirePermission` + admin layout nav
- [ ] 12. Products admin Data Table + dialog (mutations)
- [ ] 13. Categories admin Data Table + dialog (no delete if missing permission)
- [ ] 14. Router: `/admin/products`, `/admin/categories`

---

## Part A — Backend RBAC

### 1. Migration

```bash
cd ws
make migrate-create name=add_rbac_tables
```

`ws/internal/database/migrations/*_add_rbac_tables.sql`:

```sql
-- +goose Up
CREATE TABLE roles (
    id         BIGSERIAL PRIMARY KEY,
    uuid       UUID NOT NULL DEFAULT gen_random_uuid(),
    name       VARCHAR(100) NOT NULL,
    slug       VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_roles_uuid ON roles (uuid);
CREATE UNIQUE INDEX idx_roles_slug ON roles (slug);

CREATE TABLE permissions (
    id       BIGSERIAL PRIMARY KEY,
    resource VARCHAR(50) NOT NULL,
    action   VARCHAR(20) NOT NULL,
    UNIQUE (resource, action)
);

CREATE TABLE role_permissions (
    role_id       BIGINT NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission_id BIGINT NOT NULL REFERENCES permissions (id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE user_roles (
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id BIGINT NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX idx_user_roles_user_id ON user_roles (user_id);

-- Seed permissions (4 resources × 4 actions)
INSERT INTO permissions (resource, action) VALUES
    ('categories', 'create'), ('categories', 'read'), ('categories', 'update'), ('categories', 'delete'),
    ('products', 'create'), ('products', 'read'), ('products', 'update'), ('products', 'delete'),
    ('user_prestige', 'create'), ('user_prestige', 'read'), ('user_prestige', 'update'), ('user_prestige', 'delete'),
    ('payments', 'create'), ('payments', 'read'), ('payments', 'update'), ('payments', 'delete');

-- Seed roles
INSERT INTO roles (name, slug) VALUES
    ('Super Admin', 'super_admin'),
    ('Cashier', 'cashier'),
    ('Cashier Two', 'cashier_two'),
    ('Customer', 'user');

-- super_admin → all permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p WHERE r.slug = 'super_admin';

-- cashier → categories CRU + products CRUD
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r
JOIN permissions p ON (
    (p.resource = 'categories' AND p.action IN ('create', 'read', 'update'))
    OR (p.resource = 'products' AND p.action IN ('create', 'read', 'update', 'delete'))
) WHERE r.slug = 'cashier';

-- cashier_two → user_prestige CRU + payments CRU
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r
JOIN permissions p ON (
    (p.resource = 'user_prestige' AND p.action IN ('create', 'read', 'update'))
    OR (p.resource = 'payments' AND p.action IN ('create', 'read', 'update'))
) WHERE r.slug = 'cashier_two';

-- Migrate existing users.role → user_roles before dropping column
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u
JOIN roles r ON r.slug = u.role
WHERE u.role IS NOT NULL;

DROP INDEX IF EXISTS idx_users_role;
ALTER TABLE users DROP COLUMN IF EXISTS role;

-- +goose Down
ALTER TABLE users ADD COLUMN role VARCHAR(50) NOT NULL DEFAULT 'user';
CREATE INDEX idx_users_role ON users (role);

DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS permissions;
DROP TABLE IF EXISTS roles;
```

```bash
make migrate-up
```

---

### 2. Domain — permissions

#### `ws/internal/domain/permission.go`

```go
package domain

import "fmt"

type Resource string

const (
	ResourceCategories   Resource = "categories"
	ResourceProducts     Resource = "products"
	ResourceUserPrestige Resource = "user_prestige"
	ResourcePayments     Resource = "payments"
)

type Action string

const (
	ActionCreate Action = "create"
	ActionRead   Action = "read"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
)

type Permission struct {
	Resource Resource `json:"resource"`
	Action   Action   `json:"action"`
}

func (p Permission) Key() string {
	return fmt.Sprintf("%s:%s", p.Resource, p.Action)
}

func ParsePermission(key string) (Permission, error) {
	// split "products:delete"
	for i := 0; i < len(key); i++ {
		if key[i] == ':' {
			return Permission{
				Resource: Resource(key[:i]),
				Action:   Action(key[i+1:]),
			}, nil
		}
	}
	return Permission{}, fmt.Errorf("%w: invalid permission key %q", ErrInvalid, key)
}

func HasPermission(permissions []Permission, resource Resource, action Action) bool {
	for _, p := range permissions {
		if p.Resource == resource && p.Action == action {
			return true
		}
	}
	return false
}
```

#### Update `ws/internal/domain/context.go`

Replace `AuthClaims` with:

```go
type AuthClaims struct {
	UserID       string
	Email        string
	Roles        []string       // role slugs
	Permissions  []Permission
	IsSuperAdmin bool
}
```

#### Update `ws/internal/domain/user.go`

Remove `Role` from the internal `User` struct (roles now live in `user_roles`). Keep `PublicUser` with `Roles[]` and `Permissions[]` for JSON responses.

Replace the entire file:

```go
package domain

import "time"

type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// PublicUser is returned in JSON — never include password_hash.
type PublicUser struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Email       string       `json:"email"`
	Roles       []string     `json:"roles"`
	Permissions []Permission `json:"permissions"`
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

Also add to `ws/internal/domain/errors.go` (if not already there):

```go
var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)
```

Update `ws/internal/handler/response/response.go` — add to `FromError`:

```go
case errors.Is(err, domain.ErrUnauthorized):
	Fail(w, http.StatusUnauthorized, err.Error(), nil)
case errors.Is(err, domain.ErrForbidden):
	Fail(w, http.StatusForbidden, err.Error(), nil)
```

---

### 3. Permission repository — load roles + permissions from DB

Create `ws/internal/repository/permission_repository.go`.  
This is the **single source of truth** for what a user can do. Both `Authenticate` middleware and `buildAuthResponse` call it.

```go
package repository

import (
	"context"
	"database/sql"

	"golang-monorepo/internal/domain"
)

type PermissionRepository struct {
	db *sql.DB
}

func NewPermissionRepository(db *sql.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

func (r *PermissionRepository) LoadForUser(ctx context.Context, userUUID string) (domain.AuthClaims, error) {
	var userID int64
	var email string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, email FROM users WHERE uuid = $1
	`, userUUID).Scan(&userID, &email)
	if err != nil {
		return domain.AuthClaims{}, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT ro.slug, p.resource, p.action
		FROM user_roles ur
		JOIN roles ro ON ro.id = ur.role_id
		JOIN role_permissions rp ON rp.role_id = ro.id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = $1
		ORDER BY ro.slug, p.resource, p.action
	`, userID)
	if err != nil {
		return domain.AuthClaims{}, err
	}
	defer rows.Close()

	roles := []string{}
	permissions := []domain.Permission{}
	roleSeen := map[string]struct{}{}

	for rows.Next() {
		var roleSlug, resource, action string
		if err := rows.Scan(&roleSlug, &resource, &action); err != nil {
			return domain.AuthClaims{}, err
		}
		if _, ok := roleSeen[roleSlug]; !ok {
			roleSeen[roleSlug] = struct{}{}
			roles = append(roles, roleSlug)
		}
		permissions = append(permissions, domain.Permission{
			Resource: domain.Resource(resource),
			Action:   domain.Action(action),
		})
	}

	isSuperAdmin := false
	for _, slug := range roles {
		if slug == "super_admin" {
			isSuperAdmin = true
			break
		}
	}

	return domain.AuthClaims{
		UserID:       userUUID,
		Email:        email,
		Roles:        roles,
		Permissions:  permissions,
		IsSuperAdmin: isSuperAdmin,
	}, rows.Err()
}
```

**SQL path (what this query does):**

```
users (uuid)
  → user_roles (user_id → role_id)
    → roles (slug = "cashier")
      → role_permissions
        → permissions (resource="products", action="delete")
```

---

### 4. Auth upgrade — read this first

Step 06 asked: **“Is this user a cashier?”**  
Step 07 asks: **“Does this user have `products:create`?”**

That requires four coordinated changes:

| # | What | Why |
|---|------|-----|
| 1 | JWT = **identity only** (uuid + email) | Permissions can change without re-login |
| 2 | `LoadForUser` on every protected request | Fresh permissions from DB |
| 3 | `RequirePermission` instead of `RequireRoles` | `cashier` vs `cashier_two` see different pages |
| 4 | `user_roles` table instead of `users.role` | Many users × many roles |

**Request flow (protected route):**

```
Authorization: Bearer eyJ...
        │
        ▼
┌───────────────────┐
│ jwt.Parse         │  → UserID + Email only (no permissions in token)
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ LoadForUser(uuid) │  → SQL join: user_roles → roles → role_permissions
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ ContextWithUser   │  → AuthClaims{ Roles[], Permissions[] }
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ RequirePermission │  → e.g. products:create ?
└─────────┬─────────┘
          ▼
      handler
```

**Login / register flow:**

```
Register → users.Create(..., "user") → user_roles row
        → LoadForUser → build PublicUser with roles + permissions
        → jwt.Sign (identity only)
        → JSON { user: { roles, permissions }, token }
```

---

### 5. JWT — identity only (`ws/internal/auth/jwt.go`)

**Do not** put `role` or `permissions` in the JWT. If you do, changing a user's roles in the DB won't take effect until the token expires.

Replace the entire file:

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

// claims — ONLY identity. Permissions live in the DB.
type claims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

func (s *JWTService) Sign(user domain.PublicUser) (string, error) {
	now := time.Now()
	c := claims{
		Email: user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID, // user UUID
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.secret)
}

// Parse returns identity only — caller must LoadForUser for permissions.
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
	}, nil
}
```

---

### 6. Auth middleware — load permissions after JWT

Replace `ws/internal/middleware/auth.go`:

```go
package middleware

import (
	"net/http"
	"strings"

	"golang-monorepo/internal/auth"
	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/repository"
)

func Authenticate(jwt *auth.JWTService, permRepo *repository.PermissionRepository) func(http.Handler) http.Handler {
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

			// Step 1: WHO is this? (from JWT)
			identity, err := jwt.Parse(parts[1])
			if err != nil {
				response.FromError(w, err)
				return
			}

			// Step 2: WHAT can they do? (from DB — always fresh)
			fullClaims, err := permRepo.LoadForUser(r.Context(), identity.UserID)
			if err != nil {
				response.FromError(w, err)
				return
			}

			ctx := domain.ContextWithUser(r.Context(), fullClaims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
```

> **Important:** `Authenticate` now takes **two** args: `jwtSvc` and `permRepo`. Update `routes.go` accordingly (section 10).

---

### 7. Permission middleware — replace `RequireRoles`

#### Delete `ws/internal/middleware/rbac.go`

Step 06's `RequireRoles` checked one role name (`claims.Role`). That field no longer exists. **Delete the file** or stop importing it.

| Step 06 (remove) | Step 07 (use) |
|------------------|---------------|
| `RequireRoles(domain.RoleCashier, domain.RoleSuperAdmin)` | `RequirePermission(domain.ResourceProducts, domain.ActionCreate)` |

#### `ws/internal/middleware/permission.go`

```go
package middleware

import (
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
)

func RequirePermission(resource domain.Resource, action domain.Action) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := domain.UserFromContext(r.Context())
			if !ok {
				response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
				return
			}

			// super_admin bypasses checks (has all permissions in DB anyway)
			if claims.IsSuperAdmin || domain.HasPermission(claims.Permissions, resource, action) {
				next.ServeHTTP(w, r)
				return
			}

			response.Fail(w, http.StatusForbidden, "Forbidden.", nil)
		})
	}
}
```

**Example:** `cashier` has `products:create` → POST succeeds.  
`cashier_two` does **not** → same request returns **403 Forbidden**.

---

### 8. User repository — assign roles via `user_roles`

Step 06 inserted into `users.role`. That column is **dropped** by the RBAC migration.  
Creating a user is now **two steps** in a transaction:

1. INSERT into `users`
2. INSERT into `user_roles` (link to `roles` by slug)

Replace `ws/internal/repository/user_repository.go`:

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
		SELECT uuid, name, email, password_hash, created_at, updated_at
		FROM users WHERE email = $1
	`, email))
}

func (r *UserRepository) GetByUUID(ctx context.Context, userUUID string) (domain.User, error) {
	return r.scanUser(r.db.QueryRowContext(ctx, `
		SELECT uuid, name, email, password_hash, created_at, updated_at
		FROM users WHERE uuid = $1
	`, userUUID))
}

// Create inserts a user and assigns ONE role by slug (e.g. "user", "cashier").
func (r *UserRepository) Create(
	ctx context.Context,
	name, email, passwordHash, roleSlug string,
) (domain.User, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.User{}, err
	}
	defer tx.Rollback()

	var userID int64
	var userUUID string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, uuid
	`, name, email, passwordHash).Scan(&userID, &userUUID)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.User{}, domain.ErrConflict
		}
		return domain.User{}, err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE slug = $2
	`, userID, roleSlug)
	if err != nil {
		return domain.User{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.User{}, err
	}

	return r.GetByUUID(ctx, userUUID)
}

func (r *UserRepository) scanUser(row *sql.Row) (domain.User, error) {
	var u domain.User
	err := row.Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}
```

> **Note:** Remove `ToPublic` from this file — roles/permissions come from `PermissionRepository.LoadForUser`, not from the user row.

---

### 9. Auth service — login response includes permissions

Inject `PermissionRepository` into `AuthService`.  
`buildAuthResponse` must call `LoadForUser` so the frontend receives `roles` + `permissions`.

Replace `ws/internal/service/auth_service.go`:

```go
package service

import (
	"context"
	"errors"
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
	perms *repository.PermissionRepository
	jwt   *auth.JWTService
	cfg   *config.Config
}

func NewAuthService(
	users *repository.UserRepository,
	perms *repository.PermissionRepository,
	jwt *auth.JWTService,
	cfg *config.Config,
) *AuthService {
	return &AuthService{users: users, perms: perms, jwt: jwt, cfg: cfg}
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

	// Public register → ALWAYS "user" role (never cashier / super_admin)
	user, err := s.users.Create(ctx, in.Name, in.Email, string(hash), "user")
	if err != nil {
		return domain.AuthResponse{}, err
	}

	return s.buildAuthResponse(ctx, user)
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

	return s.buildAuthResponse(ctx, user)
}

func (s *AuthService) Me(ctx context.Context, userUUID string) (domain.PublicUser, error) {
	user, err := s.users.GetByUUID(ctx, userUUID)
	if err != nil {
		return domain.PublicUser{}, err
	}

	claims, err := s.perms.LoadForUser(ctx, user.ID)
	if err != nil {
		return domain.PublicUser{}, err
	}

	return domain.PublicUser{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
	}, nil
}

func (s *AuthService) buildAuthResponse(ctx context.Context, user domain.User) (domain.AuthResponse, error) {
	claims, err := s.perms.LoadForUser(ctx, user.ID)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	public := domain.PublicUser{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
	}

	token, err := s.jwt.Sign(public)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	return domain.AuthResponse{User: public, Token: token}, nil
}
```

**Example login JSON for `cashier@example.com`:**

```json
{
  "success": true,
  "data": {
    "user": {
      "id": "uuid…",
      "name": "Cashier",
      "email": "cashier@example.com",
      "roles": ["cashier"],
      "permissions": [
        { "resource": "categories", "action": "create" },
        { "resource": "categories", "action": "read" },
        { "resource": "products", "action": "delete" }
      ]
    },
    "token": "eyJhbG…"
  }
}
```

The React app stores `permissions` and calls `can("products", "delete")`.

---

### 10. Routes — wire auth + permissions

Replace the **auth wiring section** in `ws/internal/handler/routes.go`. Key changes from Step 06:

```go
permRepo := repository.NewPermissionRepository(db)

authSvc := service.NewAuthService(userRepo, permRepo, jwtSvc, cfg)

authenticate := middleware.Authenticate(jwtSvc, permRepo)

perm := func(resource domain.Resource, action domain.Action) func(http.Handler) http.Handler {
	return middleware.RequirePermission(resource, action)
}

// Auth
mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
mux.Handle("GET /api/v1/auth/me", Chain(http.HandlerFunc(authHandler.Me), authenticate))

// Products — reads public, writes need permission
mux.HandleFunc("GET /api/v1/products", products.List)
mux.HandleFunc("GET /api/v1/products/{id}", products.Get)
mux.Handle("POST /api/v1/products",
	Chain(http.HandlerFunc(products.Create), authenticate, perm(domain.ResourceProducts, domain.ActionCreate)))
mux.Handle("PATCH /api/v1/products/{id}",
	Chain(http.HandlerFunc(products.Update), authenticate, perm(domain.ResourceProducts, domain.ActionUpdate)))
mux.Handle("DELETE /api/v1/products/{id}",
	Chain(http.HandlerFunc(products.Delete), authenticate, perm(domain.ResourceProducts, domain.ActionDelete)))

// Categories — public GET; admin mutations in section 11
mux.HandleFunc("GET /api/v1/categories", categories.List)
mux.HandleFunc("GET /api/v1/categories/{slug}/products", categories.Products)
mux.Handle("POST /api/v1/categories",
	Chain(http.HandlerFunc(categories.Create), authenticate, perm(domain.ResourceCategories, domain.ActionCreate)))
mux.Handle("PATCH /api/v1/categories/{id}",
	Chain(http.HandlerFunc(categories.Update), authenticate, perm(domain.ResourceCategories, domain.ActionUpdate)))
mux.Handle("DELETE /api/v1/categories/{id}",
	Chain(http.HandlerFunc(categories.Delete), authenticate, perm(domain.ResourceCategories, domain.ActionDelete)))
```

**Remove these Step 06 lines:**

```go
// DELETE — no longer valid
staffOnly := middleware.RequireRoles(domain.RoleCashier, domain.RoleSuperAdmin)
authenticate := middleware.Authenticate(jwtSvc) // missing permRepo
authSvc := service.NewAuthService(userRepo, jwtSvc, cfg) // missing permRepo
```

---

### 11. Category CRUD API

Add create/update/delete for categories. Same layered pattern as products (Step 03).

| Route | Permission | Who |
|-------|------------|-----|
| `POST /api/v1/categories` | `categories:create` | cashier, super_admin |
| `PATCH /api/v1/categories/{id}` | `categories:update` | cashier, super_admin |
| `DELETE /api/v1/categories/{id}` | `categories:delete` | super_admin only (cashier lacks this permission) |

Public routes unchanged: `GET /api/v1/categories`, `GET /api/v1/categories/{slug}/products`.

---

#### 11a. Domain — add input DTOs

Append to `ws/internal/domain/category.go`:

```go
type CreateCategoryInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type UpdateCategoryInput struct {
	Name *string `json:"name"`
	Slug *string `json:"slug"`
}
```

Full file after edit:

```go
package domain

import "time"

type Category struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateCategoryInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type UpdateCategoryInput struct {
	Name *string `json:"name"`
	Slug *string `json:"slug"`
}
```

---

#### 11b. Repository — replace `ws/internal/repository/category_repository.go`

Keep `List` and `GetBySlug`. Add `GetByUUID`, `Create`, `UpdateByUUID`, `DeleteByUUID`.

```go
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"golang-monorepo/internal/domain"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) List(ctx context.Context) ([]domain.Category, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT uuid, name, slug, created_at, updated_at
		FROM product_categories
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []domain.Category
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (r *CategoryRepository) GetBySlug(ctx context.Context, slug string) (domain.Category, error) {
	var c domain.Category
	err := r.db.QueryRowContext(ctx, `
		SELECT uuid, name, slug, created_at, updated_at
		FROM product_categories
		WHERE slug = $1
	`, slug).Scan(&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Category{}, domain.ErrNotFound
	}
	return c, err
}

func (r *CategoryRepository) GetByUUID(ctx context.Context, categoryUUID string) (domain.Category, error) {
	var c domain.Category
	err := r.db.QueryRowContext(ctx, `
		SELECT uuid, name, slug, created_at, updated_at
		FROM product_categories
		WHERE uuid = $1
	`, categoryUUID).Scan(&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Category{}, domain.ErrNotFound
	}
	return c, err
}

func (r *CategoryRepository) Create(ctx context.Context, in domain.CreateCategoryInput) (domain.Category, error) {
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO product_categories (name, slug)
		VALUES ($1, $2)
		RETURNING uuid, name, slug, created_at, updated_at
	`, in.Name, in.Slug)

	var c domain.Category
	err := row.Scan(&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Category{}, domain.ErrConflict
		}
		return domain.Category{}, err
	}
	return c, nil
}

func (r *CategoryRepository) UpdateByUUID(ctx context.Context, categoryUUID string, in domain.UpdateCategoryInput) (domain.Category, error) {
	sets := []string{"updated_at = NOW()"}
	args := []any{}
	argN := 1

	if in.Name != nil {
		sets = append(sets, fmt.Sprintf("name = $%d", argN))
		args = append(args, *in.Name)
		argN++
	}
	if in.Slug != nil {
		sets = append(sets, fmt.Sprintf("slug = $%d", argN))
		args = append(args, *in.Slug)
		argN++
	}

	if len(sets) == 1 {
		return r.GetByUUID(ctx, categoryUUID)
	}

	args = append(args, categoryUUID)
	query := fmt.Sprintf(`
		UPDATE product_categories SET %s WHERE uuid = $%d
		RETURNING uuid, name, slug, created_at, updated_at
	`, strings.Join(sets, ", "), argN)

	var c domain.Category
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Category{}, domain.ErrNotFound
	}
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Category{}, domain.ErrConflict
		}
		return domain.Category{}, err
	}
	return c, nil
}

func (r *CategoryRepository) DeleteByUUID(ctx context.Context, categoryUUID string) error {
	res, err := r.db.ExecContext(ctx, `
		DELETE FROM product_categories WHERE uuid = $1
	`, categoryUUID)
	if err != nil {
		if isForeignKeyViolation(err) {
			return fmt.Errorf("%w: category has products", domain.ErrConflict)
		}
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func isForeignKeyViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "foreign key")
}
```

> `isUniqueViolation` already exists in `product_repository.go` (same `repository` package).  
> `isForeignKeyViolation` is new — delete fails when products still reference the category (`ON DELETE RESTRICT`).

---

#### 11c. Service — replace `ws/internal/service/category_service.go`

Reuses `slugPattern` and `validateUUID` from `product_service.go` (same `service` package).

```go
package service

import (
	"context"
	"fmt"
	"strings"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

type CategoryService struct {
	categories *repository.CategoryRepository
	products   *repository.ProductRepository
}

func NewCategoryService(
	categories *repository.CategoryRepository,
	products *repository.ProductRepository,
) *CategoryService {
	return &CategoryService{
		categories: categories,
		products:   products,
	}
}

func (s *CategoryService) List(ctx context.Context) ([]domain.Category, error) {
	categories, err := s.categories.List(ctx)
	if err != nil {
		return nil, err
	}
	if categories == nil {
		return []domain.Category{}, nil
	}
	return categories, nil
}

func (s *CategoryService) Create(ctx context.Context, in domain.CreateCategoryInput) (domain.Category, error) {
	if err := s.validateCreate(in); err != nil {
		return domain.Category{}, err
	}
	return s.categories.Create(ctx, in)
}

func (s *CategoryService) Update(ctx context.Context, id string, in domain.UpdateCategoryInput) (domain.Category, error) {
	if err := validateUUID(id); err != nil {
		return domain.Category{}, fmt.Errorf("%w: %v", domain.ErrInvalid, err)
	}
	if err := s.validateUpdate(in); err != nil {
		return domain.Category{}, err
	}
	return s.categories.UpdateByUUID(ctx, id, in)
}

func (s *CategoryService) Delete(ctx context.Context, id string) error {
	if err := validateUUID(id); err != nil {
		return fmt.Errorf("%w: %v", domain.ErrInvalid, err)
	}
	return s.categories.DeleteByUUID(ctx, id)
}

func (s *CategoryService) ProductsBySlug(
	ctx context.Context,
	slug string,
	page, perPage int,
	query string,
) (domain.PaginatedProducts, error) {
	slug = strings.TrimSpace(strings.ToLower(slug))
	if slug == "" {
		return domain.PaginatedProducts{}, fmt.Errorf("%w: slug is required", domain.ErrInvalid)
	}
	if !slugPattern.MatchString(slug) {
		return domain.PaginatedProducts{}, fmt.Errorf("%w: invalid slug format", domain.ErrInvalid)
	}

	if _, err := s.categories.GetBySlug(ctx, slug); err != nil {
		return domain.PaginatedProducts{}, err
	}

	return s.products.ListPaginated(ctx, domain.ListProductsFilter{
		CategorySlug: slug,
		Query:        query,
		Page:         page,
		PerPage:      perPage,
	})
}

func (s *CategoryService) validateCreate(in domain.CreateCategoryInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Slug = strings.TrimSpace(strings.ToLower(in.Slug))

	var errs []string
	if in.Name == "" {
		errs = append(errs, "name is required")
	}
	if in.Slug == "" {
		errs = append(errs, "slug is required")
	} else if !slugPattern.MatchString(in.Slug) {
		errs = append(errs, "slug must be lowercase alphanumeric with hyphens")
	}
	if len(errs) > 0 {
		return fmt.Errorf("%w: %s", domain.ErrInvalid, strings.Join(errs, "; "))
	}
	return nil
}

func (s *CategoryService) validateUpdate(in domain.UpdateCategoryInput) error {
	var errs []string

	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		errs = append(errs, "name cannot be empty")
	}
	if in.Slug != nil {
		slug := strings.TrimSpace(strings.ToLower(*in.Slug))
		if slug == "" {
			errs = append(errs, "slug cannot be empty")
		} else if !slugPattern.MatchString(slug) {
			errs = append(errs, "slug must be lowercase alphanumeric with hyphens")
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%w: %s", domain.ErrInvalid, strings.Join(errs, "; "))
	}
	return nil
}
```

---

#### 11d. Handler — replace `ws/internal/handler/category_handler.go`

Add `Create`, `Update`, `Delete` alongside existing `List` and `Products`.

```go
package handler

import (
	"encoding/json"
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type CategoryHandler struct {
	svc *service.CategoryService
}

func NewCategoryHandler(svc *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{svc: svc}
}

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	categories, err := h.svc.List(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	if categories == nil {
		categories = []domain.Category{}
	}
	response.OK(w, "Categories retrieved.", categories)
}

func (h *CategoryHandler) Products(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	params := parsePageParams(r)

	result, err := h.svc.ProductsBySlug(
		r.Context(),
		slug,
		params.Page,
		params.PerPage,
		r.URL.Query().Get("q"),
	)
	if err != nil {
		response.FromError(w, err)
		return
	}

	if result.Items == nil {
		result.Items = []domain.Product{}
	}

	response.OK(w, "Products retrieved.", result)
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in domain.CreateCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	category, err := h.svc.Create(r.Context(), in)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Created(w, "Category created.", category)
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var in domain.UpdateCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	category, err := h.svc.Update(r.Context(), id, in)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Category updated.", category)
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.svc.Delete(r.Context(), id); err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Category deleted.", nil)
}
```

---

#### 11e. Routes (already in section 10)

Confirm these lines exist in `routes.go`:

```go
mux.Handle("POST /api/v1/categories",
	Chain(http.HandlerFunc(categories.Create), authenticate, perm(domain.ResourceCategories, domain.ActionCreate)))
mux.Handle("PATCH /api/v1/categories/{id}",
	Chain(http.HandlerFunc(categories.Update), authenticate, perm(domain.ResourceCategories, domain.ActionUpdate)))
mux.Handle("DELETE /api/v1/categories/{id}",
	Chain(http.HandlerFunc(categories.Delete), authenticate, perm(domain.ResourceCategories, domain.ActionDelete)))
```

---

#### 11f. Verify category CRUD with curl

```bash
# Login as cashier
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"cashier@example.com","password":"password"}' | jq -r '.data.token')

# Create category (cashier has categories:create)
curl -s -X POST http://localhost:8080/api/v1/categories \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Sports","slug":"sports"}' | jq

# Update (cashier has categories:update) — paste UUID from create response
curl -s -X PATCH http://localhost:8080/api/v1/categories/PASTE_UUID \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Sports & Outdoors"}' | jq

# Delete as cashier → 403 (no categories:delete)
curl -s -o /dev/null -w "%{http_code}\n" -X DELETE \
  http://localhost:8080/api/v1/categories/PASTE_UUID \
  -H "Authorization: Bearer $TOKEN"
# Expected: 403

# Login as super_admin → delete succeeds (if no products in category)
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"super@example.com","password":"password"}' | jq -r '.data.token')

curl -s -X DELETE http://localhost:8080/api/v1/categories/PASTE_UUID \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq
```

Compile check:

```bash
cd ws
go build -o bin/api ./cmd/api
```

---

### 12. Seeder — demo users with `user_roles`

#### Update `ws/internal/config/seeder.go`

Change `Role string` to `Roles []string`:

```go
type SeederDemoUser struct {
	Name     string   `yaml:"name"`
	Email    string   `yaml:"email"`
	Password string   `yaml:"password"`
	Roles    []string `yaml:"roles"`
	APIToken string   `yaml:"api_token"`
}
```

Validate `len(user.Roles) > 0` instead of `user.Role == ""`.

#### `ws/configs/seeder.yaml`

```yaml
demo_users:
  - name: Super Admin
    email: super@example.com
    password: password
    roles: [super_admin]
    api_token: your-token-here
  - name: Cashier
    email: cashier@example.com
    password: password
    roles: [cashier]
    api_token: your-token-here
  - name: Cashier Two
    email: cashier_two@example.com
    password: password
    roles: [cashier_two]
    api_token: your-token-here
  - name: Test User
    email: test@example.com
    password: G0l@ng2026
    roles: [user]
    api_token: your-token-here
```

#### Replace `ws/internal/database/seeders/user_seeder.go`

```go
package seeder

import (
	"context"
	"fmt"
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
	for _, demo := range s.deps.SeederCfg.DemoUsers {
		passwordHash, err := bcrypt.GenerateFromPassword(
			[]byte(demo.Password),
			s.deps.Cfg.BcryptRounds,
		)
		if err != nil {
			return err
		}

		encryptedToken, err := s.deps.Enc.EncryptString(demo.APIToken)
		if err != nil {
			return err
		}

		var userID int64
		err = s.deps.DB.QueryRowContext(ctx, `
			INSERT INTO users (name, email, password_hash, encrypted_api_token)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (email) DO UPDATE
			SET name = EXCLUDED.name,
			    password_hash = EXCLUDED.password_hash,
			    encrypted_api_token = EXCLUDED.encrypted_api_token,
			    updated_at = NOW()
			RETURNING id
		`, demo.Name, demo.Email, string(passwordHash), encryptedToken).Scan(&userID)
		if err != nil {
			return err
		}

		// Replace roles on re-seed
		if _, err := s.deps.DB.ExecContext(ctx, `DELETE FROM user_roles WHERE user_id = $1`, userID); err != nil {
			return err
		}

		for _, roleSlug := range demo.Roles {
			_, err = s.deps.DB.ExecContext(ctx, `
				INSERT INTO user_roles (user_id, role_id)
				SELECT $1, id FROM roles WHERE slug = $2
			`, userID, roleSlug)
			if err != nil {
				return fmt.Errorf("assign role %s to %s: %w", roleSlug, demo.Email, err)
			}
		}

		log.Printf("demo user seeded: email=%s roles=%v", demo.Email, demo.Roles)
		fmt.Printf("email: %s\npassword: %s\nroles: %v\n", demo.Email, demo.Password, demo.Roles)
	}

	return nil
}
```

```bash
make seed
```

---

### 13. Verify permissions with curl

```bash
# Cashier — can create product
CASHIER_TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"cashier@example.com","password":"password"}' | jq -r '.data.token')

curl -s http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer $CASHIER_TOKEN" | jq '.data.permissions'
# Expect categories:* (no delete) and products:* (with delete)

# Cashier two — cannot create product (403)
CTWO_TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"cashier_two@example.com","password":"password"}' | jq -r '.data.token')

curl -s -o /dev/null -w "%{http_code}\n" -X POST http://localhost:8080/api/v1/products \
  -H "Authorization: Bearer $CTWO_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"category_id":"UUID","name":"Nope","slug":"nope","price":"1.00"}'
# Expected: 403
```

---

## Part B — Frontend admin UI

**Prerequisite:** Part A complete (`/auth/me` returns `roles[]` + `permissions[]`).

**Checklist**

- [ ] B1 — Types, auth store, `setupApiAuth()`
- [ ] B2 — Permission guards + admin layout + router
- [ ] B3 — API functions + mutation hooks
- [ ] B4 — Products admin page (table + dialog)
- [ ] B5 — Categories admin page (table + dialog)
- [ ] B6 — App shell Admin link

---

### Cleanup from Step 06 (do this first)

Step 06 used `user.role`, `UserRole`, and `RequireRole`. Part A removed those — delete the leftovers or the build fails.

| File | Action |
|------|--------|
| `site/apps/web/src/components/auth/require-role.tsx` | **Delete** |
| `site/apps/web/src/router.tsx` | Remove `RequireRole` import and the `RequireRole` route block |
| `site/apps/web/src/components/layout/app-shell.tsx` | Replace `user.role` with `user.roles.join(", ")` |

---

### 10. Types + auth store + API auth

#### Replace `site/apps/web/src/types/api.ts`

Full file — includes CRUD input types used by API + mutation hooks:

```ts
export type ApiEnvelope<T> = {
  success: boolean
  message: string
  data: T
  errors: Record<string, string[]> | null
}

export type Category = {
  id: string
  name: string
  slug: string
  created_at: string
  updated_at: string
}

export type Product = {
  id: string
  category_id: string
  category_slug?: string
  name: string
  slug: string
  description: string | null
  price: string
  created_at: string
  updated_at: string
}

export type PageMeta = {
  page: number
  per_page: number
  total: number
  total_pages: number
}

export type PaginatedProducts = {
  items: Product[]
  meta: PageMeta
}

export type ProductListParams = {
  page?: number
  per_page?: number
  category_slug?: string
  q?: string
}

export type CreateProductInput = {
  category_id: string
  name: string
  slug: string
  description?: string | null
  price: string
}

export type UpdateProductInput = {
  category_id?: string
  name?: string
  slug?: string
  description?: string | null
  price?: string
}

export type CreateCategoryInput = {
  name: string
  slug: string
}

export type UpdateCategoryInput = {
  name?: string
  slug?: string
}

export type Permission = {
  resource: string
  action: string
}

export type PublicUser = {
  id: string
  name: string
  email: string
  roles: string[]
  permissions: Permission[]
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

export type AdminResource =
  | "categories"
  | "products"
  | "user_prestige"
  | "payments"

export type PermissionAction = "create" | "read" | "update" | "delete"
```

#### Replace `site/apps/web/src/stores/auth-store.ts`

```ts
import { create } from "zustand"
import { persist } from "zustand/middleware"

import type { AdminResource, PermissionAction, PublicUser } from "@/types/api"

type AuthState = {
  user: PublicUser | null
  token: string | null
  setSession: (user: PublicUser, token: string) => void
  clearSession: () => void
  can: (resource: AdminResource, action: PermissionAction) => boolean
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      token: null,
      setSession: (user, token) => set({ user, token }),
      clearSession: () => set({ user: null, token: null }),
      can: (resource, action) => {
        const user = get().user
        if (!user) return false
        if (user.roles.includes("super_admin")) return true
        return user.permissions.some(
          (p) => p.resource === resource && p.action === action,
        )
      },
    }),
    { name: "auth-storage" },
  ),
)
```

#### `site/apps/web/src/hooks/use-permissions.ts`

```ts
import { useAuthStore } from "@/stores/auth-store"

export function usePermissions() {
  const can = useAuthStore((s) => s.can)
  return { can }
}
```

#### Call `setupApiAuth()` in `site/apps/web/src/main.tsx`

Mutations send `Authorization: Bearer …` only after this runs (Step 06 may have added the function but never wired it):

```tsx
import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import { QueryClientProvider } from "@tanstack/react-query"
import { ReactQueryDevtools } from "@tanstack/react-query-devtools"

import "@workspace/ui/globals.css"
import { setupApiAuth } from "@/api/client"
import { App } from "./App.tsx"
import { ThemeProvider } from "@/components/theme-provider.tsx"
import { queryClient } from "@/lib/query-client"

setupApiAuth()

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <ThemeProvider>
      <QueryClientProvider client={queryClient}>
        <App />
        <ReactQueryDevtools initialIsOpen={false} />
      </QueryClientProvider>
    </ThemeProvider>
  </StrictMode>,
)
```

---

### 11. Route & nav guards

#### `site/apps/web/src/components/auth/require-permission.tsx`

```tsx
import { Navigate, Outlet } from "react-router-dom"

import { usePermissions } from "@/hooks/use-permissions"
import type { AdminResource, PermissionAction } from "@/types/api"

type Props = {
  resource: AdminResource
  action?: PermissionAction
}

export function RequirePermission({ resource, action = "read" }: Props) {
  const { can } = usePermissions()

  if (!can(resource, action)) {
    return <Navigate to="/" replace />
  }

  return <Outlet />
}
```

> **`cashier` visiting `/admin/prestige`** → no `user_prestige:read` → redirected home. Same for `cashier_two` on `/admin/products`.

#### Replace `site/apps/web/src/features/admin/admin-layout.tsx`

```tsx
import { Link, NavLink, Outlet } from "react-router-dom"

import { Button } from "@workspace/ui/components/button"
import { usePermissions } from "@/hooks/use-permissions"
import type { AdminResource } from "@/types/api"

const navItems: {
  to: string
  label: string
  resource: AdminResource
}[] = [
  { to: "/admin/products", label: "Products", resource: "products" },
  { to: "/admin/categories", label: "Categories", resource: "categories" },
  { to: "/admin/prestige", label: "User Prestige", resource: "user_prestige" },
  { to: "/admin/payments", label: "Payments", resource: "payments" },
]

export function AdminLayout() {
  const { can } = usePermissions()
  const visible = navItems.filter((item) => can(item.resource, "read"))

  if (visible.length === 0) {
    return (
      <div className="mx-auto max-w-lg space-y-4 py-12 text-center">
        <h1 className="text-xl font-semibold">No admin access</h1>
        <p className="text-muted-foreground text-sm">
          Your account has no admin permissions.
        </p>
        <Button render={<Link to="/" />} nativeButton={false}>
          Back to shop
        </Button>
      </div>
    )
  }

  return (
    <div className="min-h-svh bg-background">
      <header className="border-b">
        <div className="mx-auto flex h-14 max-w-6xl items-center justify-between px-4">
          <span className="font-semibold">Admin</span>
          <nav className="flex items-center gap-1">
            {visible.map((item) => (
              <Button
                key={item.to}
                variant="ghost"
                size="sm"
                render={<NavLink to={item.to} />}
                nativeButton={false}
              >
                {item.label}
              </Button>
            ))}
            <Button
              variant="outline"
              size="sm"
              render={<Link to="/" />}
              nativeButton={false}
            >
              Shop
            </Button>
          </nav>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-6">
        <Outlet />
      </main>
    </div>
  )
}
```

#### Create `site/apps/web/src/features/admin/admin-index-redirect.tsx`

Redirects `/admin` → first page the user can read:

```tsx
import { Navigate } from "react-router-dom"

import { usePermissions } from "@/hooks/use-permissions"

export function AdminIndexRedirect() {
  const { can } = usePermissions()

  if (can("products", "read")) {
    return <Navigate to="/admin/products" replace />
  }
  if (can("categories", "read")) {
    return <Navigate to="/admin/categories" replace />
  }
  if (can("user_prestige", "read")) {
    return <Navigate to="/admin/prestige" replace />
  }
  if (can("payments", "read")) {
    return <Navigate to="/admin/payments" replace />
  }

  return <Navigate to="/" replace />
}
```

#### Replace `site/apps/web/src/router.tsx`

> **Order matters:** Create `products-admin-page.tsx` and `categories-admin-page.tsx` first (§13 below). If you update `router.tsx` before those files exist, Vite fails with `Failed to resolve import "@/features/admin/…"`. Also delete `require-role.tsx` (§ Cleanup) — it breaks `tsc -b` even though `router.tsx` does not import it.

Full file — no `RequireRole`, admin routes live under `/admin`:

```tsx
import { createBrowserRouter } from "react-router-dom"

import { RequireAuth } from "@/components/auth/require-auth"
import { RequirePermission } from "@/components/auth/require-permission"
import { AppShell } from "@/components/layout/app-shell"
import { AdminIndexRedirect } from "@/features/admin/admin-index-redirect"
import { AdminLayout } from "@/features/admin/admin-layout"
import { CategoriesAdminPage } from "@/features/admin/categories-admin-page"
import { ProductsAdminPage } from "@/features/admin/products-admin-page"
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
    ],
  },
  {
    path: "/admin",
    element: <RequireAuth />,
    children: [
      {
        element: <AdminLayout />,
        children: [
          { index: true, element: <AdminIndexRedirect /> },
          {
            element: <RequirePermission resource="products" />,
            children: [{ path: "products", element: <ProductsAdminPage /> }],
          },
          {
            element: <RequirePermission resource="categories" />,
            children: [{ path: "categories", element: <CategoriesAdminPage /> }],
          },
          // Step 09: prestige + payments pages behind RequirePermission
        ],
      },
    ],
  },
])
```

---

### 12. API functions + mutation hooks

#### Update `site/apps/web/src/hooks/query-keys.ts`

Add `productsRoot` so mutation hooks can invalidate **all** product list queries (catalog uses `products({ page, … })` with params):

```ts
export const queryKeys = {
  categories: ["categories"] as const,
  productsRoot: ["products"] as const,
  products: (params: Record<string, unknown>) => ["products", params] as const,
  categoryProducts: (slug: string, params: Record<string, unknown>) =>
    ["category-products", slug, params] as const,
}
```

#### Replace `site/apps/web/src/api/products.ts`

```ts
import { apiClient, unwrap } from "@/api/client"
import type {
  ApiEnvelope,
  CreateProductInput,
  PaginatedProducts,
  Product,
  ProductListParams,
  UpdateProductInput,
} from "@/types/api"

export function fetchProducts(params: ProductListParams = {}) {
  return unwrap(
    apiClient.get<ApiEnvelope<PaginatedProducts>>("/api/v1/products", {
      params,
    }),
  )
}

export function createProduct(input: CreateProductInput) {
  return unwrap(
    apiClient.post<ApiEnvelope<Product>>("/api/v1/products", input),
  )
}

export function updateProduct(id: string, input: UpdateProductInput) {
  return unwrap(
    apiClient.patch<ApiEnvelope<Product>>(`/api/v1/products/${id}`, input),
  )
}

export function deleteProduct(id: string) {
  return unwrap(
    apiClient.delete<ApiEnvelope<null>>(`/api/v1/products/${id}`),
  )
}
```

#### Replace `site/apps/web/src/api/categories.ts`

```ts
import { apiClient, unwrap } from "@/api/client"
import type {
  ApiEnvelope,
  Category,
  CreateCategoryInput,
  PaginatedProducts,
  UpdateCategoryInput,
} from "@/types/api"

export function fetchCategories() {
  return unwrap(
    apiClient.get<ApiEnvelope<Category[]>>("/api/v1/categories"),
  )
}

export function fetchCategoryProducts(
  slug: string,
  params: { page?: number; per_page?: number; q?: string } = {},
) {
  return unwrap(
    apiClient.get<ApiEnvelope<PaginatedProducts>>(
      `/api/v1/categories/${slug}/products`,
      { params },
    ),
  )
}

export function createCategory(input: CreateCategoryInput) {
  return unwrap(
    apiClient.post<ApiEnvelope<Category>>("/api/v1/categories", input),
  )
}

export function updateCategory(id: string, input: UpdateCategoryInput) {
  return unwrap(
    apiClient.patch<ApiEnvelope<Category>>(`/api/v1/categories/${id}`, input),
  )
}

export function deleteCategory(id: string) {
  return unwrap(
    apiClient.delete<ApiEnvelope<null>>(`/api/v1/categories/${id}`),
  )
}
```

#### Replace `site/apps/web/src/hooks/use-admin-products.ts`

```ts
import { useMutation, useQueryClient } from "@tanstack/react-query"

import {
  createProduct,
  deleteProduct,
  updateProduct,
} from "@/api/products"
import { queryKeys } from "@/hooks/query-keys"
import type { UpdateProductInput } from "@/types/api"

export function useCreateProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createProduct,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.productsRoot })
    },
  })
}

export function useUpdateProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: UpdateProductInput }) =>
      updateProduct(id, input),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.productsRoot })
    },
  })
}

export function useDeleteProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteProduct,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.productsRoot })
    },
  })
}
```

#### Create `site/apps/web/src/hooks/use-admin-categories.ts`

```ts
import { useMutation, useQueryClient } from "@tanstack/react-query"

import {
  createCategory,
  deleteCategory,
  updateCategory,
} from "@/api/categories"
import { queryKeys } from "@/hooks/query-keys"
import type { UpdateCategoryInput } from "@/types/api"

export function useCreateCategory() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createCategory,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.categories })
    },
  })
}

export function useUpdateCategory() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: UpdateCategoryInput }) =>
      updateCategory(id, input),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.categories })
    },
  })
}

export function useDeleteCategory() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteCategory,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.categories })
    },
  })
}
```

---

### 13. Admin Data Tables + dialogs

Install shadcn components (if not already present from Step 05):

```bash
cd site
npx shadcn@latest add table dialog alert-dialog -c apps/web
```

#### Create `site/apps/web/src/features/admin/products-admin-page.tsx`

```tsx
import { useState } from "react"
import { Pencil, Plus, Trash2 } from "lucide-react"

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@workspace/ui/components/alert-dialog"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { Input } from "@workspace/ui/components/input"
import { Label } from "@workspace/ui/components/label"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import {
  useCreateProduct,
  useDeleteProduct,
  useUpdateProduct,
} from "@/hooks/use-admin-products"
import { useCategories } from "@/hooks/use-categories"
import { usePermissions } from "@/hooks/use-permissions"
import { useProducts } from "@/hooks/use-products"
import type { Product } from "@/types/api"

export function ProductsAdminPage() {
  const { can } = usePermissions()
  const { data, isLoading, error } = useProducts({ page: 1, per_page: 100 })
  const deleteMutation = useDeleteProduct()

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<Product | null>(null)
  const [deleting, setDeleting] = useState<Product | null>(null)

  const products = data?.items ?? []

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Products</h1>
        {can("products", "create") && (
          <Button
            className="gap-2"
            onClick={() => {
              setEditing(null)
              setFormOpen(true)
            }}
          >
            <Plus className="size-4" />
            Add product
          </Button>
        )}
      </div>

      {isLoading && (
        <div className="space-y-2">
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
        </div>
      )}

      {error && (
        <p className="text-destructive text-sm">
          {error instanceof Error ? error.message : "Failed to load products"}
        </p>
      )}

      {!isLoading && !error && (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead>Slug</TableHead>
              <TableHead>Price</TableHead>
              <TableHead>Category</TableHead>
              {(can("products", "update") || can("products", "delete")) && (
                <TableHead className="w-[120px]">Actions</TableHead>
              )}
            </TableRow>
          </TableHeader>
          <TableBody>
            {products.length === 0 ? (
              <TableRow>
                <TableCell colSpan={5} className="text-muted-foreground">
                  No products yet.
                </TableCell>
              </TableRow>
            ) : (
              products.map((product) => (
                <TableRow key={product.id}>
                  <TableCell>{product.name}</TableCell>
                  <TableCell>{product.slug}</TableCell>
                  <TableCell>{product.price}</TableCell>
                  <TableCell>{product.category_slug ?? "—"}</TableCell>
                  {(can("products", "update") || can("products", "delete")) && (
                    <TableCell>
                      <div className="flex gap-1">
                        {can("products", "update") && (
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="Edit product"
                            onClick={() => {
                              setEditing(product)
                              setFormOpen(true)
                            }}
                          >
                            <Pencil className="size-4" />
                          </Button>
                        )}
                        {can("products", "delete") && (
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="Delete product"
                            onClick={() => setDeleting(product)}
                          >
                            <Trash2 className="size-4" />
                          </Button>
                        )}
                      </div>
                    </TableCell>
                  )}
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      )}

      <ProductFormDialog
        open={formOpen}
        product={editing}
        onOpenChange={setFormOpen}
      />

      <AlertDialog
        open={deleting !== null}
        onOpenChange={(open) => !open && setDeleting(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete product?</AlertDialogTitle>
            <AlertDialogDescription>
              This permanently removes{" "}
              <strong>{deleting?.name ?? "this product"}</strong>.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              disabled={deleteMutation.isPending}
              onClick={() => {
                if (!deleting) return
                deleteMutation.mutate(deleting.id, {
                  onSuccess: () => setDeleting(null),
                })
              }}
            >
              Delete
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

type ProductFormDialogProps = {
  open: boolean
  product: Product | null
  onOpenChange: (open: boolean) => void
}

function ProductFormDialog({
  open,
  product,
  onOpenChange,
}: ProductFormDialogProps) {
  const isEdit = product !== null
  const { data: categories = [] } = useCategories()
  const createMutation = useCreateProduct()
  const updateMutation = useUpdateProduct()

  const [categoryId, setCategoryId] = useState("")
  const [name, setName] = useState("")
  const [slug, setSlug] = useState("")
  const [description, setDescription] = useState("")
  const [price, setPrice] = useState("")
  const [formError, setFormError] = useState<string | null>(null)

  const pending = createMutation.isPending || updateMutation.isPending

  function resetFromProduct(p: Product | null) {
    setCategoryId(p?.category_id ?? categories[0]?.id ?? "")
    setName(p?.name ?? "")
    setSlug(p?.slug ?? "")
    setDescription(p?.description ?? "")
    setPrice(p?.price ?? "")
    setFormError(null)
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (next) resetFromProduct(product)
        onOpenChange(next)
      }}
    >
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{isEdit ? "Edit product" : "New product"}</DialogTitle>
        </DialogHeader>
        <form
          className="space-y-4"
          onSubmit={(e) => {
            e.preventDefault()
            setFormError(null)

            const payload = {
              category_id: categoryId,
              name: name.trim(),
              slug: slug.trim().toLowerCase(),
              description: description.trim() || null,
              price: price.trim(),
            }

            if (isEdit && product) {
              updateMutation.mutate(
                { id: product.id, input: payload },
                {
                  onSuccess: () => onOpenChange(false),
                  onError: (err) =>
                    setFormError(
                      err instanceof Error ? err.message : "Update failed",
                    ),
                },
              )
            } else {
              createMutation.mutate(payload, {
                onSuccess: () => onOpenChange(false),
                onError: (err) =>
                  setFormError(
                    err instanceof Error ? err.message : "Create failed",
                  ),
              })
            }
          }}
        >
          <div className="space-y-2">
            <Label htmlFor="product-category">Category</Label>
            <select
              id="product-category"
              className="border-input bg-background h-9 w-full rounded-md border px-3 text-sm"
              value={categoryId}
              onChange={(e) => setCategoryId(e.target.value)}
              required
            >
              <option value="" disabled>
                Select category
              </option>
              {categories.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="product-name">Name</Label>
            <Input
              id="product-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="product-slug">Slug</Label>
            <Input
              id="product-slug"
              value={slug}
              onChange={(e) => setSlug(e.target.value)}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="product-description">Description</Label>
            <Input
              id="product-description"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="product-price">Price</Label>
            <Input
              id="product-price"
              value={price}
              onChange={(e) => setPrice(e.target.value)}
              placeholder="19.99"
              required
            />
          </div>
          {formError && (
            <p className="text-destructive text-sm">{formError}</p>
          )}
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={pending}>
              {pending ? "Saving…" : isEdit ? "Save changes" : "Create"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
```

#### Create `site/apps/web/src/features/admin/categories-admin-page.tsx`

```tsx
import { useState } from "react"
import { Pencil, Plus, Trash2 } from "lucide-react"

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@workspace/ui/components/alert-dialog"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { Input } from "@workspace/ui/components/input"
import { Label } from "@workspace/ui/components/label"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import {
  useCreateCategory,
  useDeleteCategory,
  useUpdateCategory,
} from "@/hooks/use-admin-categories"
import { useCategories } from "@/hooks/use-categories"
import { usePermissions } from "@/hooks/use-permissions"
import type { Category } from "@/types/api"

export function CategoriesAdminPage() {
  const { can } = usePermissions()
  const { data: categories = [], isLoading, error } = useCategories()
  const deleteMutation = useDeleteCategory()

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<Category | null>(null)
  const [deleting, setDeleting] = useState<Category | null>(null)

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Categories</h1>
        {can("categories", "create") && (
          <Button
            className="gap-2"
            onClick={() => {
              setEditing(null)
              setFormOpen(true)
            }}
          >
            <Plus className="size-4" />
            Add category
          </Button>
        )}
      </div>

      {isLoading && (
        <div className="space-y-2">
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
        </div>
      )}

      {error && (
        <p className="text-destructive text-sm">
          {error instanceof Error ? error.message : "Failed to load categories"}
        </p>
      )}

      {!isLoading && !error && (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead>Slug</TableHead>
              {(can("categories", "update") ||
                can("categories", "delete")) && (
                <TableHead className="w-[120px]">Actions</TableHead>
              )}
            </TableRow>
          </TableHeader>
          <TableBody>
            {categories.length === 0 ? (
              <TableRow>
                <TableCell colSpan={3} className="text-muted-foreground">
                  No categories yet.
                </TableCell>
              </TableRow>
            ) : (
              categories.map((category) => (
                <TableRow key={category.id}>
                  <TableCell>{category.name}</TableCell>
                  <TableCell>{category.slug}</TableCell>
                  {(can("categories", "update") ||
                    can("categories", "delete")) && (
                    <TableCell>
                      <div className="flex gap-1">
                        {can("categories", "update") && (
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="Edit category"
                            onClick={() => {
                              setEditing(category)
                              setFormOpen(true)
                            }}
                          >
                            <Pencil className="size-4" />
                          </Button>
                        )}
                        {can("categories", "delete") && (
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="Delete category"
                            onClick={() => setDeleting(category)}
                          >
                            <Trash2 className="size-4" />
                          </Button>
                        )}
                      </div>
                    </TableCell>
                  )}
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      )}

      <CategoryFormDialog
        open={formOpen}
        category={editing}
        onOpenChange={setFormOpen}
      />

      <AlertDialog
        open={deleting !== null}
        onOpenChange={(open) => !open && setDeleting(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete category?</AlertDialogTitle>
            <AlertDialogDescription>
              Categories with products cannot be deleted. This removes{" "}
              <strong>{deleting?.name ?? "this category"}</strong>.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              disabled={deleteMutation.isPending}
              onClick={() => {
                if (!deleting) return
                deleteMutation.mutate(deleting.id, {
                  onSuccess: () => setDeleting(null),
                })
              }}
            >
              Delete
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

type CategoryFormDialogProps = {
  open: boolean
  category: Category | null
  onOpenChange: (open: boolean) => void
}

function CategoryFormDialog({
  open,
  category,
  onOpenChange,
}: CategoryFormDialogProps) {
  const isEdit = category !== null
  const createMutation = useCreateCategory()
  const updateMutation = useUpdateCategory()

  const [name, setName] = useState("")
  const [slug, setSlug] = useState("")
  const [formError, setFormError] = useState<string | null>(null)

  const pending = createMutation.isPending || updateMutation.isPending

  function resetFromCategory(c: Category | null) {
    setName(c?.name ?? "")
    setSlug(c?.slug ?? "")
    setFormError(null)
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (next) resetFromCategory(category)
        onOpenChange(next)
      }}
    >
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{isEdit ? "Edit category" : "New category"}</DialogTitle>
        </DialogHeader>
        <form
          className="space-y-4"
          onSubmit={(e) => {
            e.preventDefault()
            setFormError(null)

            const payload = {
              name: name.trim(),
              slug: slug.trim().toLowerCase(),
            }

            if (isEdit && category) {
              updateMutation.mutate(
                { id: category.id, input: payload },
                {
                  onSuccess: () => onOpenChange(false),
                  onError: (err) =>
                    setFormError(
                      err instanceof Error ? err.message : "Update failed",
                    ),
                },
              )
            } else {
              createMutation.mutate(payload, {
                onSuccess: () => onOpenChange(false),
                onError: (err) =>
                  setFormError(
                    err instanceof Error ? err.message : "Create failed",
                  ),
              })
            }
          }}
        >
          <div className="space-y-2">
            <Label htmlFor="category-name">Name</Label>
            <Input
              id="category-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="category-slug">Slug</Label>
            <Input
              id="category-slug"
              value={slug}
              onChange={(e) => setSlug(e.target.value)}
              required
            />
          </div>
          {formError && (
            <p className="text-destructive text-sm">{formError}</p>
          )}
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={pending}>
              {pending ? "Saving…" : isEdit ? "Save changes" : "Create"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
```

> **Permission UX:** `cashier` sees Create/Edit on categories but **no Delete** (`categories:delete` is super_admin only). `cashier_two` cannot open either admin page — `RequirePermission` redirects home.

---

### 14. App shell — Admin link

#### Update `site/apps/web/src/components/layout/app-shell.tsx`

Replace the header nav section (keep the rest of the file as-is):

```tsx
import { Link, Outlet } from "react-router-dom"
import { ShoppingCart, Store } from "lucide-react"

import { Button } from "@workspace/ui/components/button"
import { Badge } from "@workspace/ui/components/badge"
import { useCartStore } from "@/stores/cart-store"
import { useAuthStore } from "@/stores/auth-store"

export function AppShell() {
  const cartCount = useCartStore((s) => s.totalItems())
  const user = useAuthStore((s) => s.user)
  const can = useAuthStore((s) => s.can)
  const clearSession = useAuthStore((s) => s.clearSession)

  const hasAdminAccess =
    can("products", "read") ||
    can("categories", "read") ||
    can("user_prestige", "read") ||
    can("payments", "read")

  return (
    <div className="min-h-svh bg-background">
      <header className="border-b">
        <div className="mx-auto flex h-14 max-w-6xl items-center justify-between px-4">
          <Link to="/" className="flex items-center gap-2 font-semibold">
            <Store className="size-5" />
            Ecommerce
          </Link>
          <nav className="flex items-center gap-2">
            {user ? (
              <>
                {hasAdminAccess && (
                  <Button
                    variant="ghost"
                    render={<Link to="/admin" />}
                    nativeButton={false}
                  >
                    Admin
                  </Button>
                )}
                <Button
                  variant="outline"
                  className="gap-2"
                  render={<Link to="/cart" />}
                  nativeButton={false}
                >
                  <ShoppingCart className="size-4" />
                  {cartCount > 0 && <Badge>{cartCount}</Badge>}
                </Button>
                <span className="text-sm text-muted-foreground">
                  {user.name} ({user.roles.join(", ")})
                </span>
                <Button variant="ghost" onClick={() => clearSession()}>
                  Logout
                </Button>
              </>
            ) : (
              <Button
                variant="ghost"
                render={<Link to="/login" />}
                nativeButton={false}
              >
                Login
              </Button>
            )}
          </nav>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-6">
        <Outlet />
      </main>
    </div>
  )
}
```

---

### 15. Verify in the browser

1. `npm run dev` in `site/` (API running on `:8080`, `VITE_API_URL` set in `site/apps/web/.env`).
2. Login as **cashier@example.com** / `password`.
3. Header shows **Admin** → `/admin/products` and `/admin/categories` in nav; no Prestige/Payments.
4. Create/edit products and categories; **Delete category** button hidden for cashier.
5. Login as **cashier_two@example.com** → no Admin link (no admin read permissions).
6. Login as **super@example.com** → all nav items + category delete visible.

Typecheck:

```bash
cd site/apps/web
npx tsc --noEmit
```

---

## Permission matrix (seeded defaults)

| Permission | super_admin | cashier | cashier_two | user |
|------------|:-----------:|:-------:|:-----------:|:----:|
| categories:create | ✅ | ✅ | ❌ | ❌ |
| categories:read | ✅ | ✅ | ❌ | ❌ |
| categories:update | ✅ | ✅ | ❌ | ❌ |
| categories:delete | ✅ | ❌ | ❌ | ❌ |
| products:create | ✅ | ✅ | ❌ | ❌ |
| products:read | ✅ | ✅ | ❌ | ❌ |
| products:update | ✅ | ✅ | ❌ | ❌ |
| products:delete | ✅ | ✅ | ❌ | ❌ |
| user_prestige:* (CRU) | ✅ | ❌ | ✅ | ❌ |
| payments:* (CRU) | ✅ | ❌ | ✅ | ❌ |

---

## Common mistakes

| Problem | Fix |
|---------|-----|
| `column "role" does not exist` | Migration dropped it — use `user_roles`, not `users.role` |
| `claims.Role undefined` | Delete `rbac.go`; use `RequirePermission` + `claims.Permissions` |
| `Authenticate(jwtSvc)` compile error | Pass two args: `Authenticate(jwtSvc, permRepo)` |
| `NewAuthService` missing arg | Add `permRepo`: `NewAuthService(userRepo, permRepo, jwtSvc, cfg)` |
| Login returns empty `permissions` | `buildAuthResponse` must call `perms.LoadForUser` |
| Register creates cashier | Must pass `"user"` role slug to `Create`, never `cashier` |
| `RequireRole` / `require-role.tsx` still in router | Delete file; use `RequirePermission` only |
| `CreateProductInput is not defined` in `products.ts` | Add input types to `types/api.ts`; import in API + hooks |
| `setupApiAuth()` never called | Add to `main.tsx` before render — mutations get 401 |
| `user.role` in app shell | Use `user.roles.join(", ")` |
| `Failed to resolve import "@/features/admin/products-admin-page"` | Create admin page files (§13) **before** wiring imports in `router.tsx` |
| `'queryKeys' is defined but never used` in `use-admin-products.ts` | Use `queryKeys.productsRoot` for invalidation (add key in `query-keys.ts`) |
| `require-role.tsx` breaks `tsc -b` (`UserRole`, `hasRole`) | Delete the file — replaced by `RequirePermission` |
| `admin-layout.tsx` is only a snippet | Replace with full layout component (see §11) |
| cashier can delete categories | Don't seed `categories:delete` for cashier role |
| Permissions stale after role change | Re-login, or call `/auth/me` on admin entry |
| 403 but button still visible | Gate **both** API and UI with same `resource:action` |
| JWT still has old `role` field | Remove from claims; use DB-loaded permissions |

---

## File map

| File | Action |
|------|--------|
| `migrations/*_add_rbac_tables.sql` | Create |
| `domain/permission.go` | Create |
| `domain/context.go`, `domain/user.go` | Update |
| `repository/permission_repository.go` | Create |
| `repository/category_repository.go` | Extend CRUD |
| `service/category_service.go` | Extend |
| `middleware/auth.go`, `middleware/permission.go` | Update / create |
| `middleware/rbac.go` | Remove or deprecate |
| `handler/category_handler.go`, `routes.go` | Update |
| `auth/jwt.go`, `service/auth_service.go` | Update |
| `configs/seeder.yaml`, `user_seeder.go` | Update |
| `site/apps/web/src/types/api.ts` | Update — permissions + CRUD input types |
| `site/apps/web/src/stores/auth-store.ts` | Update — `can()` helper |
| `site/apps/web/src/main.tsx` | Update — call `setupApiAuth()` |
| `site/apps/web/src/components/auth/require-role.tsx` | Delete |
| `site/apps/web/src/components/auth/require-permission.tsx` | Create |
| `site/apps/web/src/components/layout/app-shell.tsx` | Update — Admin link + `roles[]` |
| `site/apps/web/src/router.tsx` | Update — permission-gated admin routes |
| `site/apps/web/src/api/products.ts`, `categories.ts` | Update — CRUD mutations |
| `site/apps/web/src/hooks/query-keys.ts` | Update — add `productsRoot` |
| `site/apps/web/src/hooks/use-admin-products.ts`, `use-admin-categories.ts` | Create |
| `site/apps/web/src/features/admin/admin-layout.tsx` | Create |
| `site/apps/web/src/features/admin/admin-index-redirect.tsx` | Create |
| `site/apps/web/src/features/admin/products-admin-page.tsx` | Create |
| `site/apps/web/src/features/admin/categories-admin-page.tsx` | Create |

---

## Done? What's next

When permission-gated admin CRUD works for `cashier` (products + categories) and `cashier_two` **cannot** access those pages, continue with **Step 08**:

- Cart checkout → order number + QR
- `payments:*` API for cashier_two
- Order status flow (`pending` → `paid`)

Prestige pass UI for `cashier_two` / super_admin continues in **Step 09**.

Continue with [08-checkout-qr.md](./08-checkout-qr.md) when Step 07 is complete.
