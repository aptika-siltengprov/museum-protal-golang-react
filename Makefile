SHELL := /bin/bash
.DEFAULT_GOAL := help

ROOT_DIR := $(CURDIR)
BIN_DIR  := $(ROOT_DIR)/.bin
API_DIR  := $(ROOT_DIR)/apps/api
WEB_DIR  := $(ROOT_DIR)/apps/web

SQLC          := $(BIN_DIR)/sqlc
GOOSE         := $(BIN_DIR)/goose
OAPI_CODEGEN  := $(BIN_DIR)/oapi-codegen
AIR           := $(BIN_DIR)/air
GOLANGCI_LINT := $(BIN_DIR)/golangci-lint

# Load .env if present (without failing if missing)
ifneq (,$(wildcard $(ROOT_DIR)/.env))
include $(ROOT_DIR)/.env
export
endif

DATABASE_URL ?= postgres://museum:museum@localhost:5432/museum_portal?sslmode=disable

# Pinned Beta dev tool versions
SQLC_VERSION          ?= v1.29.0
GOOSE_VERSION         ?= v3.24.3
OAPI_CODEGEN_VERSION  ?= v2.4.1
AIR_VERSION           ?= v1.61.7
GOLANGCI_LINT_VERSION ?= v2.1.6

.PHONY: help tools gen gen-api gen-db gen-web db-up db-down migrate-up migrate-down migrate-status seed dev-api dev-web test test-api test-web lint lint-api lint-web build

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

tools: ## Install pinned Go dev tools into .bin/
	@mkdir -p $(BIN_DIR)
	@echo "Installing sqlc $(SQLC_VERSION)..."
	GOBIN=$(BIN_DIR) go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
	@echo "Installing goose $(GOOSE_VERSION)..."
	GOBIN=$(BIN_DIR) go install github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)
	@echo "Installing oapi-codegen $(OAPI_CODEGEN_VERSION)..."
	GOBIN=$(BIN_DIR) go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION)
	@echo "Installing air $(AIR_VERSION)..."
	GOBIN=$(BIN_DIR) go install github.com/air-verse/air@$(AIR_VERSION)
	@echo "Installing golangci-lint $(GOLANGCI_LINT_VERSION)..."
	GOBIN=$(BIN_DIR) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

gen: gen-api gen-db gen-web ## Run all code generators (OpenAPI BE, sqlc, OpenAPI FE)

gen-api: ## Generate Go server stubs and models from api/openapi.yaml
	@mkdir -p $(API_DIR)/internal/gen/openapi
	cd $(API_DIR) && $(OAPI_CODEGEN) -config oapi-codegen.yaml $(ROOT_DIR)/api/openapi.yaml

gen-db: ## Generate Go query code from SQL via sqlc
	@mkdir -p $(API_DIR)/internal/gen/db
	cd $(API_DIR) && $(SQLC) generate

gen-web: ## Generate TypeScript API types from api/openapi.yaml
	pnpm --filter web gen:api

db-up: ## Start local PostgreSQL container
	docker compose up -d postgres

db-down: ## Stop local PostgreSQL container
	docker compose down

migrate-up: ## Run pending Goose database migrations
	$(GOOSE) -dir $(API_DIR)/db/migrations postgres "$(DATABASE_URL)" up

migrate-down: ## Roll back the latest Goose migration
	$(GOOSE) -dir $(API_DIR)/db/migrations postgres "$(DATABASE_URL)" down

migrate-status: ## Show Goose migration status
	$(GOOSE) -dir $(API_DIR)/db/migrations postgres "$(DATABASE_URL)" status

seed: ## Seed an initial Staff Member (uses SEED_STAFF_* env vars)
	cd $(API_DIR) && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/seed

dev-api: ## Run backend API with Air hot reload
	cd $(API_DIR) && $(AIR) -c .air.toml

dev-web: ## Run frontend TanStack Start dev server
	pnpm --filter web dev

test: test-api test-web ## Run backend and frontend tests

test-api: ## Run Go tests with race detector
	cd $(API_DIR) && go test -race -cover ./...

test-web: ## Run frontend Vitest unit tests
	pnpm --filter web test

lint: lint-api lint-web ## Run backend and frontend linters/checks

lint-api: ## Run golangci-lint on backend
	cd $(API_DIR) && $(GOLANGCI_LINT) run

lint-web: ## Run TypeScript typecheck, ESLint, and Prettier on frontend
	pnpm --filter web check && pnpm --filter web lint

build: ## Build backend binary and frontend bundle
	cd $(API_DIR) && go build -o bin/api ./cmd/api
	pnpm --filter web build
