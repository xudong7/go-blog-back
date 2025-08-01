
docker-up:
	@docker-compose up -d --build

docker-down:
	@docker-compose down

clean:
	@rm -rf bin
	@rm -rf tmp
	@rm -rf vendor
	@go clean -modcache

build: clean
	@go mod tidy
	@go build -o bin/app ./cmd/main.go

run: build
	@./bin/app

dev:
	@air -c .air.toml

help:
	@echo "Available commands:"
	@echo "  docker-up   - Start the Docker containers"
	@echo "  docker-down - Stop the Docker containers"
	@echo "  clean       - Clean up build artifacts and dependencies"
	@echo "  build       - Build the Go application"
	@echo "  run         - Run the Go application"
	@echo "  dev         - Run with hot reload (Air)"
	@echo "  help        - Show this help message"