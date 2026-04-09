.PHONY: help build run test test-integration tidy fmt vet clean docker-build docker-up docker-down docker-logs

BINARY := bin/api
MAIN := ./cmd/api

help:
	@echo "Targets:"
	@echo "  make build            - compile API binary to $(BINARY)"
	@echo "  make run              - run API locally (needs Postgres; see .env.example)"
	@echo "  make test             - unit tests (skips integration build tag)"
	@echo "  make test-integration - integration tests (Docker required)"
	@echo "  make tidy fmt vet     - module and code hygiene"
	@echo "  make docker-build     - build API image"
	@echo "  make docker-up        - start api + db via compose"
	@echo "  make docker-down      - stop compose stack"

build:
	mkdir -p bin
	go build -o $(BINARY) $(MAIN)

run:
	go run $(MAIN)

test:
	go test ./... -count=1

test-integration:
	go test -tags=integration ./tests/integration/... -count=1 -v -timeout=5m

tidy:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

clean:
	rm -rf bin

docker-build:
	docker compose build api

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f api
