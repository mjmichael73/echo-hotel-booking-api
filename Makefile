.PHONY: help up up-fg down logs ps restart build test test-integration swagger fmt vet tidy clean shell

COMPOSE := docker compose
TOOLS := $(COMPOSE) --profile tools run --rm --no-deps tools
# Integration tests use testcontainers and need the host Docker socket.
INTEGRATION := $(COMPOSE) --profile tools run --rm --no-deps \
	-v /var/run/docker.sock:/var/run/docker.sock \
	tools

help:
	@echo "Docker-first development (API + Postgres via Compose, Go toolchain in tools profile)."
	@echo ""
	@echo "Stack:"
	@echo "  make up          - build and start api + db (detached)"
	@echo "  make up-fg       - same as up, attached (logs in foreground)"
	@echo "  make down        - stop stack"
	@echo "  make logs        - follow api container logs"
	@echo "  make ps          - compose service status"
	@echo "  make restart     - restart api service"
	@echo "  make build       - build api image only"
	@echo ""
	@echo "Tests & code (run inside golang:alpine via compose profile tools):"
	@echo "  make test             - unit tests"
	@echo "  make test-integration - integration tests (needs Docker socket; starts ephemeral DBs)"
	@echo "  make swagger          - regenerate docs/swagger"
	@echo "  make fmt | vet | tidy"
	@echo "  make shell           - sh in tools container"
	@echo ""
	@echo "Cleanup:"
	@echo "  make clean       - stop stack and remove compose-named volumes (db data + Go caches)"

up:
	$(COMPOSE) up --build -d

up-fg:
	$(COMPOSE) up --build

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f api

ps:
	$(COMPOSE) ps

restart:
	$(COMPOSE) restart api

build:
	$(COMPOSE) build api

test:
	$(TOOLS) go test ./... -count=1

test-integration:
	$(INTEGRATION) go test -tags=integration ./tests/integration/... -count=1 -v -timeout=5m

swagger:
	$(TOOLS) sh -c 'go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/api/main.go -o docs/swagger --parseDependency --parseInternal'

tidy:
	$(TOOLS) go mod tidy

fmt:
	$(TOOLS) go fmt ./...

vet:
	$(TOOLS) go vet ./...

shell:
	$(TOOLS) sh

clean:
	$(COMPOSE) down -v
