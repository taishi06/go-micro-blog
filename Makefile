.PHONY: help build run test clean install-deps fmt

help:
	@echo "Go MongoDB Application - Available Commands"
	@echo ""
	@echo "  make build          - Build the application"
	@echo "  make run            - Build and run the application"
	@echo "  make run-prod       - Run with production settings"
	@echo "  make test           - Run API test suite (requires running server)"
	@echo "  make install-deps   - Install Go dependencies"
	@echo "  make fmt            - Format code"
	@echo "  make clean          - Remove built binary"
	@echo "  make help           - Show this help message"

build:
	@echo "Building application..."
	@go build -o go-mongo-app
	@echo "✓ Build complete: ./go-mongo-app"

run: build
	@echo "Starting development server..."
	@echo "Server running at http://localhost:8080"
	./go-mongo-app

run-prod:
	@echo "Building for production..."
	@go build -ldflags="-s -w" -o go-mongo-app
	@echo "Starting production server..."
	./go-mongo-app

test:
	@if [ -f test-api.sh ]; then \
		./test-api.sh; \
	else \
		echo "test-api.sh not found"; \
	fi

install-deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod verify
	@echo "✓ Dependencies installed"

fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@echo "✓ Code formatted"

clean:
	@echo "Cleaning up..."
	@rm -f go-mongo-app
	@go clean
	@echo "✓ Clean complete"

tidy:
	@echo "Tidying dependencies..."
	@go mod tidy
	@echo "✓ Dependencies tidied"

vet:
	@echo "Running go vet..."
	@go vet ./...
	@echo "✓ Vet check passed"
