APP_NAME=cvforge-api
DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/cvforge?sslmode=disable

.PHONY: run build test fmt tidy sqlc migrate-up migrate-down seed docker-up docker-down

run:
	go run ./cmd/api

build:
	go build -o bin/$(APP_NAME) ./cmd/api

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal ./pkg

tidy:
	go mod tidy

sqlc:
	sqlc generate

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down

seed:
	go run ./cmd/seed

docker-up:
	docker compose up -d

docker-down:
	docker compose down
