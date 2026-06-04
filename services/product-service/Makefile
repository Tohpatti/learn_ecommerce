# Makefile
.PHONY: migrate-up migrate-down migrate-create run build

DB_URL=postgresql://postgres:postgres@localhost:5432/product_service?sslmode=disable

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down

migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

run:
	go run cmd/main.go

build:
	go build -o bin/product-service cmd/main.go