.PHONY: build install test clean help

# Build the CLI tool
build:
	cd wt && go build -o ../bin/wt ./cmd/wt

# Install to $GOPATH/bin or $GOBIN
install:
	cd wt && go install ./cmd/wt

# Run tests
test:
	cd wt && go test ./...

# Run tests with coverage
test-coverage:
	cd wt && go test -coverprofile=../coverage.out ./...
	go tool cover -html=coverage.out

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out

# Format code
fmt:
	cd wt && go fmt ./...

# Run linter (requires golangci-lint)
lint:
	cd wt && golangci-lint run

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the CLI tool"
	@echo "  install        - Install to $GOPATH/bin or $GOBIN"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  clean          - Remove build artifacts"
	@echo "  fmt            - Format code"
	@echo "  lint           - Run linter (requires golangci-lint)"
	@echo "  help           - Show this help message"

