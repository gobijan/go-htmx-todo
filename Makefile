SHELL := /bin/sh

# Config
GO      ?= go
ENTRY   ?= ./cmd/web
BIN_DIR ?= bin
BIN     ?= $(BIN_DIR)/web

.PHONY: help dev run watch test cover build fmt vet tidy deps clean install-air tools

help:
	@echo "Available targets:"
	@echo "  dev           Run the app (go run ./cmd/web)"
	@echo "  watch         Run with live-reload via air"
	@echo "  test          Run unit tests"
	@echo "  cover         Run tests with coverage summary"
	@echo "  build         Build binary to $(BIN)"
	@echo "  fmt           Format Go files"
	@echo "  vet           Static analysis with go vet"
	@echo "  tidy          Sync go.mod/go.sum"
	@echo "  deps          Download module dependencies"
	@echo "  install-air   Install the air live-reload tool"
	@echo "  clean         Remove build artifacts"

# Aliases
run: dev

dev:
	$(GO) run $(ENTRY)

watch:
	@command -v air >/dev/null 2>&1 || { \
	  echo "air is not installed. Install it with: make install-air"; \
	  exit 1; \
	}
	@air -c .air.toml

test:
	$(GO) test ./... -v

cover:
	$(GO) test ./... -cover -coverprofile=coverage.out
	@$(GO) tool cover -func=coverage.out | tail -n 1

build:
	@mkdir -p $(BIN_DIR)
	$(GO) build -o $(BIN) $(ENTRY)

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

tidy:
	$(GO) mod tidy

deps:
	$(GO) mod download

install-air:
	$(GO) install github.com/cosmtrek/air@latest
	@echo "Ensure GOPATH/bin is in your PATH. On macOS with Go >=1.20: $$HOME/go/bin"

clean:
	rm -rf $(BIN_DIR) tmp coverage.out build-errors.log

