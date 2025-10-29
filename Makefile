.PHONY: build run clean test deps

# Build the application
build:
	go build -o combined-portal .

# Run the application
run:
	go run .

# Clean build artifacts
clean:
	rm -f combined-portal
	rm -f combined_portal.db

# Install dependencies
deps:
	go mod download
	go mod tidy

# Run tests
test:
	go test ./...

# Build for production
build-prod:
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o combined-portal .

# Build for Windows
build-windows:
	GOOS=windows GOARCH=amd64 go build -o combined-portal.exe .

# Build for macOS
build-macos:
	GOOS=darwin GOARCH=amd64 go build -o combined-portal .

# Development with hot reload (requires air: go install github.com/cosmtrek/air@latest)
dev:
	air

# Database operations
db-init:
	go run . --init-db

# Help
help:
	@echo "Available commands:"
	@echo "  build        - Build the application"
	@echo "  run          - Run the application"
	@echo "  clean        - Clean build artifacts"
	@echo "  deps         - Install dependencies"
	@echo "  test         - Run tests"
	@echo "  build-prod   - Build for production (Linux)"
	@echo "  build-windows- Build for Windows"
	@echo "  build-macos  - Build for macOS"
	@echo "  dev          - Run with hot reload (requires air)"
	@echo "  db-init      - Initialize database"
	@echo "  help         - Show this help" 