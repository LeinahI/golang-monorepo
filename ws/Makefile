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

run-api:
	go run ./cmd/api

docker-db-up:
	docker compose -f deployments/docker-compose.yml up -d db

docker-db-down:
	docker compose -f deployments/docker-compose.yml down