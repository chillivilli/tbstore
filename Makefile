COMPOSE ?= docker compose
GO_IMG ?= golang:1.27-alpine

# Go runs in Docker as the host user; caches live in named volumes so the
# host system stays clean and repeated runs are fast.
DOCKER_GO_FLAGS = docker run --rm --user "$$(id -u):$$(id -g)" \
	-v "$(CURDIR)/backend:/src" -w /src \
	-v tbstore-gocache:/tmp/gocache -v tbstore-gomod:/tmp/gomod \
	-e GOCACHE=/tmp/gocache -e GOMODCACHE=/tmp/gomod -e CGO_ENABLED=0

.PHONY: help up down build rebuild logs ps test test-backend test-frontend test-e2e lint lint-backend lint-frontend load k6-ui clean

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

up: ## Build and start the full stack (postgres + backend + frontend)
	$(COMPOSE) up -d --build

down: ## Stop the stack
	$(COMPOSE) down

build: ## Build images
	$(COMPOSE) build

rebuild: ## Rebuild and restart
	$(COMPOSE) up -d --build --force-recreate

logs: ## Follow stack logs
	$(COMPOSE) logs -f --tail=100

ps: ## Show container status
	$(COMPOSE) ps

test: test-backend test-frontend ## Run all unit tests

GO_IMG_RACE ?= golang:1.27 # debian-based: the race detector needs cgo+gcc

test-backend: ## Go unit tests in Docker (race detector + coverage)
	docker run --rm --user "$$(id -u):$$(id -g)" \
		-v "$(CURDIR)/backend:/src" -w /src \
		-v tbstore-gocache:/tmp/gocache -v tbstore-gomod:/tmp/gomod \
		-e GOCACHE=/tmp/gocache -e GOMODCACHE=/tmp/gomod -e CGO_ENABLED=1 \
		$(GO_IMG_RACE) \
		sh -c 'go test ./... -race -count=1 -covermode=atomic -coverprofile=coverage.out && go tool cover -func=coverage.out | tail -n1'

test-frontend: ## Vue unit tests (Vitest, host node, project-local deps)
	npm --prefix frontend run test:run

test-e2e: ## Playwright e2e suite in Docker against the running stack
	$(COMPOSE) run --rm --build e2e

lint: lint-backend lint-frontend

lint-backend: ## go vet + gofmt in Docker
	$(DOCKER_GO_FLAGS) $(GO_IMG) \
		sh -c 'go vet ./... && out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi; echo OK'

lint-frontend: ## ESLint + type-check
	npm --prefix frontend run lint
	npm --prefix frontend run typecheck

load: ## k6 load test: catalog API, ramp-up towards 1000 rps (stack must be up)
	docker run --rm --network host \
		-v "$(CURDIR)/load:/load:ro" \
		-e BASE_URL=$${BASE_URL:-http://localhost:3000} \
		grafana/k6:1.8.3 run /load/k6-catalog.js

clean: ## Stop the stack and remove volumes (DB data included)
	$(COMPOSE) down -v
