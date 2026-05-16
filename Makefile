.PHONY: build run test lint docker-up docker-down migrate

APP_NAME=shortener
CONFIG_PATH=config/config.yml

build:
	go build -o bin/$(APP_NAME) ./cmd/shortener

run: build
	./bin/$(APP_NAME) --config $(CONFIG_PATH)

test:
	go test ./... -v -race

lint:
	golangci-lint run ./...

docker-up:
	docker-compose up -d --build

docker-down:
	docker-compose down -v

migrate:
	@echo "Migrations are applied automatically via docker-entrypoint-initdb.d"
	@echo "For manual apply: psql -h localhost -U shortener -d shortener -f migrations/00001_init.sql"

tidy:
	go mod tidy
