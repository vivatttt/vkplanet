.PHONY: build run test clean docker-build docker-up docker-down run-bot

build:
	go build -o bin/planet cmd/server/main.go

build-bot:
	go build -o bin/bot cmd/bot/main.go

run:
	go run cmd/server/main.go

run-bot:
	go run cmd/bot/main.go

test:
	go test -v ./...

clean:
	rm -rf bin/

docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

migrate-up:
	go run cmd/server/main.go

deps:
	go mod download
	go mod tidy

fmt:
	go fmt ./...

lint:
	golangci-lint run

.DEFAULT_GOAL := run


