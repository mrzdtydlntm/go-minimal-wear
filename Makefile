.PHONY: build run clean test deps

# Build the application
build:
	go build -o cmd/minimal-wear bin/main.go

# Run the application
run:
	go run bin/main.go

# Clean build artifacts
clean:
	rm -f cmd/minimal-wear

# Run tests
test:
	go test ./...

# Install dependencies
deps:
	go mod tidy
	go mod download

# Run with live reload (requires air: go install github.com/cosmtrek/air@latest)
dev:
	air

# Format code
fmt:
	go fmt ./...

# Check for potential issues
vet:
	go vet ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run