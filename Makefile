BINARY := netline
BIN_DIR := bin
ADDR ?= 127.0.0.1:6667
VERSION := $(shell cat VERSION)
LDFLAGS := -X github.com/eduardokairalla1/netline/internal/version.Version=$(VERSION)

.DEFAULT_GOAL := help

.PHONY: help run build test lint fmt check clean

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-8s\033[0m %s\n", $$1, $$2}'

# runs the binary instead of "go run": go run exits with status 1 on Ctrl+C
run: build ## Run the server (ADDR=:7000, CONFIG=netline.yaml)
	./$(BIN_DIR)/$(BINARY) $(if $(CONFIG),-config $(CONFIG)) -addr $(ADDR)

build: ## Build the binary into bin/
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY) ./cmd

test: ## Run tests with the race detector
	go test -race ./...

lint: ## Run golangci-lint
	golangci-lint run ./...

fmt: ## Format the code (gofumpt + goimports)
	golangci-lint fmt ./...

check: lint test ## Run linter and tests

clean: ## Remove build artifacts
	rm -rf $(BIN_DIR)
