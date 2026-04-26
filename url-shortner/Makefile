include .env

# Construct the DB URL for the migrate tool
MIGRATE_DSN="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSLMODE}"

.PHONY: run migrate-up migrate-down

run:
	go run cmd/api/main.go

migrate-up:
	migrate -path migrations -database $(MIGRATE_DSN) -verbose up

migrate-down:
	migrate -path migrations -database $(MIGRATE_DSN) -verbose down