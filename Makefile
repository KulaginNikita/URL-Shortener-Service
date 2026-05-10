.PHONY: run test up down

run:
	go run ./cmd/shortener

test:
	go test ./...

up:
	docker compose up --build

down:
	docker compose down
