WEB_DIR    := web
SERVER_DIR := server

.PHONY: help install dev dev-web dev-server build build-web build-server test test-web test-server lint clean

help: ## Show this help
	@echo "AI Page Creator - monorepo"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-16s %s\n", $$1, $$2}'

## ---- Setup ----
install: ## Install dependencies for web and server
	cd $(WEB_DIR) && npm install
	cd $(SERVER_DIR) && go mod download

## ---- Dev (run each in its own terminal) ----
dev-web: ## Start the web dev server (Vite)
	cd $(WEB_DIR) && npm run dev

dev-server: ## Start the Go API server
	cd $(SERVER_DIR) && go run .

## ---- Build ----
build: build-web build-server ## Build web and server

build-web: ## Build the web app for production
	cd $(WEB_DIR) && npm run build

build-server: ## Build the Go server binary into server/bin/
	cd $(SERVER_DIR) && go build -o bin/server .

## ---- Test ----
test: test-web test-server ## Run web and server tests

test-web: ## Run web tests
	cd $(WEB_DIR) && npm test --if-present

test-server: ## Run Go tests
	cd $(SERVER_DIR) && go test ./...

## ---- Quality ----
lint: ## Lint web and server
	cd $(WEB_DIR) && npm run lint
	cd $(SERVER_DIR) && go vet ./...

## ---- Cleanup ----
clean: ## Remove build artifacts
	rm -rf $(WEB_DIR)/dist
	rm -rf $(SERVER_DIR)/bin
	rm -f $(SERVER_DIR)/app.db
