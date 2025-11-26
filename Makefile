# Get the directory where this Makefile is located
# If run from a worktree, find the main repo root via git
MAKEFILE_DIR := $(shell git rev-parse --show-toplevel 2>/dev/null || dirname $(realpath $(lastword $(MAKEFILE_LIST))))
WT_DIR := $(MAKEFILE_DIR)/wt

.PHONY: build install test clean help

# Build the CLI tool (dev version)
build:
	cd $(WT_DIR) && go mod tidy
	cd $(WT_DIR) && go build -o $(MAKEFILE_DIR)/bin/wt-dev ./cmd/wt

# Build and install to ~/bin/wt (stable version)
install:
	cd $(WT_DIR) && go mod tidy
	cd $(WT_DIR) && go build -o ~/bin/wt ./cmd/wt
	@if [ ! -f $(MAKEFILE_DIR)/wt.toml ]; then \
		cp $(MAKEFILE_DIR)/wt.toml.example $(MAKEFILE_DIR)/wt.toml; \
		echo "✓ Copied wt.toml.example to wt.toml"; \
	fi
	@echo "✓ Installed stable version to ~/bin/wt"

# Test the dev version
test-dev:
	./bin/wt-dev $(ARGS)

# Run tests
test:
	cd $(WT_DIR) && go test ./...

# Run tests with coverage
test-coverage:
	cd $(WT_DIR) && go test -coverprofile=$(MAKEFILE_DIR)/coverage.out ./...
	go tool cover -html=$(MAKEFILE_DIR)/coverage.out

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out

# Format code
fmt:
	cd $(WT_DIR) && go fmt ./...

# Run linter (requires golangci-lint)
lint:
	cd $(WT_DIR) && golangci-lint run

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build dev version to bin/wt-dev"
	@echo "  install        - Build and install stable version to ~/bin/wt"
	@echo "  test-dev       - Run dev version (usage: make test-dev ARGS='list')"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  clean          - Remove build artifacts"
	@echo "  fmt            - Format code"
	@echo "  lint           - Run linter (requires golangci-lint)"
	@echo "  help           - Show this help message"
	@echo ""
	@echo "Usage:"
	@echo "  Stable version:  wt list          (uses ~/bin/wt)"
	@echo "  Dev version:     ./bin/wt-dev list (uses bin/wt-dev)"
