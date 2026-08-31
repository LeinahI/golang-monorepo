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

### Backend

- [ ] 1. Migration: RBAC tables + drop `users.role`
- [ ] 2. Seed roles, permissions, role_permissions, user_roles
- [ ] 3. `domain/permission.go` + update context/JWT/me
- [ ] 4. `permission_repository.go` — load permissions for user
- [ ] 5. `middleware/permission.go` — `RequirePermission`
- [ ] 6. Category CRUD (repository → service → handler)
- [ ] 7. Rewire product routes to permissions
- [ ] 8. Update `/auth/me` + login response with `permissions[]`
- [ ] 9. Verify with curl (cashier vs cashier_two)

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

Replace single `Role` on `PublicUser` with:

```go
type PublicUser struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Email       string       `json:"email"`
	Roles       []string     `json:"roles"`
	Permissions []Permission `json:"permissions"`
}
```

Remove the old `Role` type constants from auth responses (keep `RoleUser` etc. only if still referenced — prefer role slugs as strings).

---

### 3. Permission repository

#### `ws/internal/repository/permission_repository.go`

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

---

### 4. Auth middleware — load permissions after JWT

#### Update `ws/internal/middleware/auth.go`

After `jwt.Parse`, load permissions:

```go
claims, err := jwt.Parse(parts[1])
// ...
fullClaims, err := permRepo.LoadForUser(r.Context(), claims.UserID)
if err != nil {
    response.FromError(w, err)
    return
}
ctx := domain.ContextWithUser(r.Context(), fullClaims)
```

Change `Authenticate` signature to accept `*repository.PermissionRepository`.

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

			if claims.IsSuperAdmin || domain.HasPermission(claims.Permissions, resource, action) {
				next.ServeHTTP(w, r)
				return
			}

			response.Fail(w, http.StatusForbidden, "Forbidden.", nil)
		})
	}
}
```

Remove or deprecate `RequireRoles` — use permissions everywhere.

#### Update JWT (`ws/internal/auth/jwt.go`)

Remove `Role` from JWT claims — token carries **identity only** (`sub`, `email`). Permissions always come from DB (fresh on every request).

---

### 5. Update auth service + user repository

- `user_repository.Create` — assign `user` role via `user_roles` (not column).
- `auth_service.buildAuthResponse` — call `permRepo.LoadForUser` → fill `PublicUser.Roles` + `Permissions`.
- `Register` — attach `customer` / `user` role only.

---

### 6. Category CRUD API

Extend `category_repository.go`:

| Method | SQL |
|--------|-----|
| `Create` | INSERT name, slug |
| `UpdateByUUID` | PATCH name, slug |
| `DeleteByUUID` | DELETE (403 for cashier — no `categories:delete`) |

Extend `category_service.go` with validation (slug pattern — reuse product service pattern).

Extend `category_handler.go`:

| Route | Permission |
|-------|------------|
| `POST /api/v1/categories` | `categories:create` |
| `PATCH /api/v1/categories/{id}` | `categories:update` |
| `DELETE /api/v1/categories/{id}` | `categories:delete` |

---

### 7. Update `routes.go`

```go
permRepo := repository.NewPermissionRepository(db)
authenticate := middleware.Authenticate(jwtSvc, permRepo)

perm := func(resource domain.Resource, action domain.Action) func(http.Handler) http.Handler {
    return middleware.RequirePermission(resource, action)
}

// Products
mux.Handle("POST /api/v1/products",
    Chain(http.HandlerFunc(products.Create), authenticate, perm(domain.ResourceProducts, domain.ActionCreate)))
mux.Handle("PATCH /api/v1/products/{id}",
    Chain(http.HandlerFunc(products.Update), authenticate, perm(domain.ResourceProducts, domain.ActionUpdate)))
mux.Handle("DELETE /api/v1/products/{id}",
    Chain(http.HandlerFunc(products.Delete), authenticate, perm(domain.ResourceProducts, domain.ActionDelete)))

// Categories (admin mutations — public GET stays on existing routes)
mux.Handle("POST /api/v1/categories",
    Chain(http.HandlerFunc(categories.Create), authenticate, perm(domain.ResourceCategories, domain.ActionCreate)))
mux.Handle("PATCH /api/v1/categories/{id}",
    Chain(http.HandlerFunc(categories.Update), authenticate, perm(domain.ResourceCategories, domain.ActionUpdate)))
mux.Handle("DELETE /api/v1/categories/{id}",
    Chain(http.HandlerFunc(categories.Delete), authenticate, perm(domain.ResourceCategories, domain.ActionDelete)))
```

---

### 8. Seeder — add `cashier_two` user

#### `ws/configs/seeder.yaml`

```yaml
demo_users:
  - name: Super Admin
    email: super@example.com
    password: password
    roles: [super_admin]
    api_token: ...
  - name: Cashier
    email: cashier@example.com
    password: password
    roles: [cashier]
    api_token: ...
  - name: Cashier Two
    email: cashier_two@example.com
    password: password
    roles: [cashier_two]
    api_token: ...
  - name: Test User
    email: test@example.com
    password: G0l@ng2026
    roles: [user]
    api_token: ...
```

Update `user_seeder.go` to insert into `user_roles` by role slug (remove `role` column insert).

```bash
make seed
```

---

### 9. Verify permissions with curl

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

### 10. Auth store — permissions

#### Update `site/apps/web/src/types/api.ts`

```ts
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

// Remove single UserRole from PublicUser; keep for guards if needed:
export type AdminResource = "categories" | "products" | "user_prestige" | "payments"
export type PermissionAction = "create" | "read" | "update" | "delete"
```

#### Update `site/apps/web/src/stores/auth-store.ts`

```ts
import type { AdminResource, Permission, PermissionAction, PublicUser } from "@/types/api"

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
import type { AdminResource, PermissionAction } from "@/types/api"

export function usePermissions() {
  const can = useAuthStore((s) => s.can)
  return { can }
}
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

#### `site/apps/web/src/features/admin/admin-layout.tsx`

Nav links **filtered by `can(resource, "read")`**:

```tsx
const navItems = [
  { to: "/admin/products", label: "Products", resource: "products" as const },
  { to: "/admin/categories", label: "Categories", resource: "categories" as const },
  { to: "/admin/prestige", label: "User Prestige", resource: "user_prestige" as const },
  { to: "/admin/payments", label: "Payments", resource: "payments" as const },
].filter((item) => can(item.resource, "read"))
```

If `navItems.length === 0`, show "No admin access" and link back to shop.

#### Update `site/apps/web/src/router.tsx`

```tsx
{
  path: "admin",
  element: <RequireAuth />,
  children: [
    {
      element: <AdminLayout />,
      children: [
        {
          element: <RequirePermission resource="products" />,
          children: [{ path: "products", element: <ProductsAdminPage /> }],
        },
        {
          element: <RequirePermission resource="categories" />,
          children: [{ path: "categories", element: <CategoriesAdminPage /> }],
        },
        // Step 09: prestige + payments pages
      ],
    },
  ],
},
```

---

### 12. TanStack Query mutations

#### `site/apps/web/src/api/products.ts` — add mutations

```ts
export function createProduct(input: CreateProductInput) {
  return unwrap(apiClient.post<ApiEnvelope<Product>>("/api/v1/products", input))
}

export function updateProduct(id: string, input: UpdateProductInput) {
  return unwrap(apiClient.patch<ApiEnvelope<Product>>(`/api/v1/products/${id}`, input))
}

export function deleteProduct(id: string) {
  return unwrap(apiClient.delete<ApiEnvelope<null>>(`/api/v1/products/${id}`))
}
```

#### `site/apps/web/src/hooks/use-admin-products.ts`

```ts
import { useMutation, useQueryClient } from "@tanstack/react-query"

import { createProduct, deleteProduct, updateProduct } from "@/api/products"
import { queryKeys } from "@/hooks/query-keys"

export function useCreateProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createProduct,
    onSuccess: () => qc.invalidateQueries({ queryKey: ["products"] }),
  })
}

export function useUpdateProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: UpdateProductInput }) =>
      updateProduct(id, input),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["products"] }),
  })
}

export function useDeleteProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteProduct,
    onSuccess: () => qc.invalidateQueries({ queryKey: ["products"] }),
  })
}
```

Mirror for categories in `use-admin-categories.ts`.

---

### 13. Admin Data Tables + dialogs

Install components:

```bash
cd site
npx shadcn@latest add table dialog dropdown-menu alert-dialog -c apps/web
```

#### Products table pattern

- `useProducts({ page: 1, per_page: 50 })` for data
- shadcn `Table` with columns: name, slug, price, category, actions
- **Create** button — only if `can("products", "create")`
- **Edit** row action — only if `can("products", "update")`
- **Delete** — only if `can("products", "delete")` (cashier ✅, cashier_two ❌)
- `ProductFormDialog` — controlled open state, calls `useCreateProduct` / `useUpdateProduct`

#### Categories table pattern

- Same structure; **no Delete button** for `cashier` (they lack `categories:delete`)
- `super_admin` sees Delete

```tsx
{can("categories", "delete") && (
  <Button variant="destructive" onClick={() => deleteCategory.mutate(id)}>
    Delete
  </Button>
)}
```

---

### 14. App shell — Admin link

In `app-shell.tsx`, show **Admin** nav link only if user has **any** admin read permission:

```tsx
const can = useAuthStore((s) => s.can)
const hasAdminAccess =
  can("products", "read") ||
  can("categories", "read") ||
  can("user_prestige", "read") ||
  can("payments", "read")

{hasAdminAccess && (
  <Button variant="ghost" render={<Link to="/admin/products" />} nativeButton={false}>
    Admin
  </Button>
)}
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
| All staff see all admin pages | Filter nav with `can(resource, "read")`, not role name |
| cashier can delete categories | Don't seed `categories:delete` for cashier role |
| Permissions stale after role change | Re-login, or reload permissions in `/auth/me` on admin entry |
| 403 but button still visible | Gate **both** API and UI with same `resource:action` |
| Migration fails on `users.role` | Run user_roles migration **before** dropping column |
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
| `site/.../auth-store.ts`, `types/api.ts` | Update |
| `site/.../require-permission.tsx` | Create |
| `site/.../features/admin/**` | Create |
| `site/.../hooks/use-admin-*.ts` | Create |

---

## Done? What's next

When permission-gated admin CRUD works for `cashier` (products + categories) and `cashier_two` **cannot** access those pages, continue with **Step 08**:

- Cart checkout → order number + QR
- `payments:*` API for cashier_two
- Order status flow (`pending` → `paid`)

Prestige pass UI for `cashier_two` / super_admin continues in **Step 09**.

Continue with `08-checkout-qr.md` when Step 07 is complete.
