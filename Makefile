DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=device_registry
DB_PORT=5432
DB_HOST=localhost

MIGRATIONS_DIR=./migrations

.PHONY: db-up db-down migrate migrate-down migrate-reset run

db-up:
	docker compose up -d

db-down:
	docker compose down

migrate:
	psql "postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable" -f $(MIGRATIONS_DIR)/0001_init.sql

migrate-down:
	psql "postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable" -f $(MIGRATIONS_DIR)/0001_drop.sql

migrate-reset: migrate-down migrate

run:
	go run ./cmd/app

test:
	go test github.com/limon4ik-black/device-registry-service/internal/app -v
	go test github.com/limon4ik-black/device-registry-service/internal/infra/report -v
	go test github.com/limon4ik-black/device-registry-service/internal/infra/parser -v
