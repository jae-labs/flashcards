.PHONY: help build test test-coverage lint lint-fix clean install run dev generate review admin
.PHONY: fmt vet mod-tidy mod-download deps ci

# Variables
BINARY_NAME=flashcards
GO=go
GOFLAGS=-v
LDFLAGS=-s -w
PREFIX ?= /usr/local
BUILD_DIR=build
CMD_DIR=cmd/flashcards

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the binary
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@cd $(CMD_DIR) && CGO_ENABLED=1 $(GO) build $(GOFLAGS) -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME)
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

test: ## Run tests
	@echo "Running tests..."
	@$(GO) test -v -race -coverprofile=coverage.txt ./...

test-coverage: test ## Run tests and show coverage
	@$(GO) tool cover -html=coverage.txt

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run --timeout=5m

lint-fix: ## Run linter and fix issues
	@echo "Running linter with auto-fix..."
	@golangci-lint run --fix --timeout=5m

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.txt
	@echo "Clean complete"

install: build ## Install the binary
	@echo "Installing $(BINARY_NAME)..."
	@mkdir -p "$(DESTDIR)$(PREFIX)/bin"
	@install -m 755 "$(BUILD_DIR)/$(BINARY_NAME)" "$(DESTDIR)$(PREFIX)/bin/$(BINARY_NAME)"
	@echo "Install complete"

run: build ## Build and run
	@./$(BUILD_DIR)/$(BINARY_NAME)

dev: ## Run from source
	@cd $(CMD_DIR) && CGO_ENABLED=1 $(GO) run .

generate: build ## Generate flashcards from markdown
	@./$(BUILD_DIR)/$(BINARY_NAME) generate --path ./

review: build ## Review flashcards
	@./$(BUILD_DIR)/$(BINARY_NAME) review

admin: build ## Open admin interface
	@./$(BUILD_DIR)/$(BINARY_NAME) admin

fmt: ## Format code
	@echo "Formatting code..."
	@$(GO) fmt ./...
	@goimports -w -local github.com/jae-labs/flashcards .

vet: ## Run go vet
	@echo "Running go vet..."
	@$(GO) vet ./...

mod-tidy: ## Tidy go modules
	@echo "Tidying modules..."
	@$(GO) mod tidy

mod-download: ## Download go modules
	@echo "Downloading modules..."
	@$(GO) mod download

deps: mod-download ## Install dependencies
	@echo "Installing development dependencies..."
	@$(GO) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
	@echo "Dependencies installed"

ci: test build vet ## Run race tests, build and vet
