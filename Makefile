.PHONY: build run test clean migrate-up migrate-down migrate-version seed lint

# Build
build:
	go build -o bin/server ./cmd/server
	go build -o bin/migrate ./cmd/migrate
	go build -o bin/seed ./cmd/seed

# Run
run:
	go run ./cmd/server

# Test
test:
	go test ./... -v -count=1

test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

# Database
migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

migrate-version:
	go run ./cmd/migrate version

seed:
	go run ./cmd/seed

# Development
lint:
	golangci-lint run ./...

clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Docker
docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

# All-in-one setup
setup: docker-up migrate-up seed
	@echo "Setup complete. Run 'make run' to start the server."
