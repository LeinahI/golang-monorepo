# Go E-commerce Cheatsheet

Step-by-step instructions for building the monorepo:

- **`site/`** — React frontend (later steps)
- **`ws/`** — Go REST API (stdlib, PostgreSQL, Docker)

Work through each file in order. Complete the checklist in one step before opening the next.

## Steps

| # | File | Goal |
|---|------|------|
| 1 | [01-initialize-ws.md](./cheatsheet//01-initialize-ws.md) | Module path, folder layout, config, health check |
| 2 | [02-docker-and-migrations.md](./cheatsheet//02-docker-and-migrations.md) | Docker Postgres, **goose** migrations, indexes, seeder |
| 3 | [03-products-crud.md](./cheatsheet//03-products-crud.md) | Domain/repository/service layers, Products CRUD API, JSON envelope |
| 4 | [04-categories-and-pagination.md](./cheatsheet//04-categories-and-pagination.md) | Categories read API, pagination, logging middleware, CORS |
| 5 | [05-react-site.md](./cheatsheet//05-react-site.md) | React catalog: Axios, TanStack Query/Virtual, Zustand |
| 6 | [06-auth-rbac.md](./cheatsheet//06-auth-rbac.md) | JWT auth, roles, protected routes, login/register UI |
| 7 | [07-admin-crud.md](./cheatsheet//07-admin-crud.md) | Permission RBAC, admin CRUD tables, TanStack mutations |
| 8 | [08-checkout-qr.md](./cheatsheet//08-checkout-qr.md) | Cart checkout, order QR, prestige pass rules, admin dashboard stub |
| 9 | [09-counter-admin-ops.md](./cheatsheet//09-counter-admin-ops.md) | Counter payments, server cart, dashboard charts, role/user admin |

## Conventions

- **Module path:** `golang-monorepo` (imports like `golang-monorepo/internal/config`)
- **You write code** in `ws/` and `site/`. This folder is instructions only.
- **Stdlib only** for HTTP routing (`net/http`, Go 1.22+ method patterns). No Gin/Chi.
- Libraries allowed where noted: `pgx`, **[goose](https://github.com/pressly/goose)**, `golang.org/x/time/rate`, etc.
