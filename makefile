.PHONY: help build run test clean docker-up docker-down migrate

help:
	@echo "Available commands:"
	@echo "  build     - Build the application"
	@echo "  run       - Run the application"
	@echo "  test      - Run tests"
	@echo "  clean     - Clean build artifacts"
	@echo "  docker-up - Start docker containers"
	@echo "  docker-down - Stop docker containers"
	@echo "  migrate   - Run database migrations"

build:
	go build -o bin/main ./cmd/api

run:
	go run ./cmd/api

test:
	go test ./... -v

clean:
	rm -rf bin/ tmp/

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-build:
	docker-compose build

docker-logs:
	docker-compose logs -f

migrate:
	go run cmd/migrate/main.go

dev:
	air -c .air.toml

fmt:
	go fmt ./...

lint:
	golangci-lint run

# Database commands
db-shell:
	docker exec -it baracaat-postgres psql -U laundry_user -d baracaat_laundry

redis-cli:
	docker exec -it baracaat-redis redis-cli

# Production build
prod-build:
	docker build -t baracaat-laundry:latest .

prod-up:
	docker-compose -f docker-compose.prod.yml up -d