include .env
export

MASTER_DSN=postgres://$(MASTER_DB_USER):$(MASTER_DB_PASSWORD)@$(MASTER_DB_HOST):$(MASTER_DB_PORT)/$(MASTER_DB_NAME)?sslmode=$(MASTER_DB_SSLMODE)
REPORTING_DSN=postgres://$(REPORTING_DB_USER):$(REPORTING_DB_PASSWORD)@$(REPORTING_DB_HOST):$(REPORTING_DB_PORT)/$(REPORTING_DB_NAME)?sslmode=$(REPORTING_DB_SSLMODE)

.PHONY: run build test lint tidy \
	docker-up docker-down \
	migrate-master-up migrate-master-down migrate-reporting-up migrate-reporting-down migrate-up migrate-down

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./... -race -cover

lint:
	go vet ./...

tidy:
	go mod tidy

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

# Master DB gets the full schema (users + refresh_tokens).
migrate-master-up:
	migrate -path migrations -database "$(MASTER_DSN)" up

migrate-master-down:
	migrate -path migrations -database "$(MASTER_DSN)" down 1

# Reporting DB only needs the users table (it's the read model).
migrate-reporting-up:
	migrate -path migrations -database "$(REPORTING_DSN)" up 1

migrate-reporting-down:
	migrate -path migrations -database "$(REPORTING_DSN)" down 1

migrate-up: migrate-master-up migrate-reporting-up

migrate-down: migrate-master-down migrate-reporting-down
