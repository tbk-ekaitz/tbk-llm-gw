.PHONY: build run clean test deps server admin

# Build both binaries
build: deps
	go build -o bin/server ./cmd/server
	go build -o bin/admin ./cmd/admin

# Run the server
run: build
	./bin/server

# Run the admin CLI
admin: build
	./bin/admin $(ARGS)

# Install dependencies
deps:
	go mod tidy

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf data/

# Run tests
test:
	go test -v ./...

# Development mode with auto-reload (requires air)
dev:
	air

# Build for production
release:
	CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o bin/server ./cmd/server
	CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o bin/admin ./cmd/admin
