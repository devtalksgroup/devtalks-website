.DEFAULT_GOAL := help
COMPOSE ?= docker compose
GO ?= go
SQLC_VERSION ?= v1.31.1

.PHONY: help init up down start stop restart rebuild logs ps assets generate deps test run build fmt

help:
	@printf '%s\n' 'make init     Create local .env (first run only)' 'make up       Build and start in Docker (detached)' 'make down     Stop and remove containers, preserve data' 'make start    Start without forcing a rebuild' 'make stop     Stop containers without removing them' 'make restart  Restart containers' 'make rebuild  Rebuild without cache and start' 'make logs     Follow container logs' 'make ps       Show service status' 'make run      Run locally (Go + Node required)' 'make generate Regenerate sqlc sources' 'make test     Run tests and vet'

init:
	@sh scripts/init-env.sh

up: init
	$(COMPOSE) up --build -d

down:
	$(COMPOSE) down

start: init
	$(COMPOSE) up -d

stop:
	$(COMPOSE) stop

restart:
	$(COMPOSE) restart

rebuild: init
	$(COMPOSE) build --no-cache
	$(COMPOSE) up -d

logs:
	$(COMPOSE) logs --tail=100 -f

ps:
	$(COMPOSE) ps

assets:
	npm ci --ignore-scripts --no-audit --no-fund
	npm run assets

generate:
	$(GO) run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate

deps:
	$(GO) mod tidy

test:
	$(GO) test -race ./...
	$(GO) vet ./...

run: assets
	$(GO) run ./cmd/server

build: assets
	mkdir -p bin
	CGO_ENABLED=0 $(GO) build -trimpath -o bin/community ./cmd/server

fmt:
	gofmt -w cmd internal migrations web/embed.go
