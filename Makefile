.PHONY: run dependencies build clean

# Run the application
run:
	go run ./cmd

# Download dependencies
dependencies:
	go mod tidy

# Build the Go application
build:
	go build -o bin/mt-5-bridge ./cmd

# Clean build artifacts
clean:
	rm -rf bin/
