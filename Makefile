SHELL := /bin/bash
VERSION ?= dev
# Independent checks run at the same time, each with its output kept together.
MAKEFLAGS += -j4 --output-sync=target
DEV_DB := postgres://tiiv:tiiv@127.0.0.1:55432/tiiv?sslmode=disable
TEST_DB_PORT ?= 55433
TEST_DB := postgres://tiiv:tiiv@127.0.0.1:$(TEST_DB_PORT)/postgres?sslmode=disable
TEST_DB_NAME := tiiv-test-db-$(TEST_DB_PORT)


.PHONY: test-go test-web lint-vet lint-go lint-web
.PHONY: dev dev-db test test-int lint generate migrate build deploy web-deps

web-deps: web/node_modules/.package-lock.json
web/node_modules/.package-lock.json: web/package-lock.json
	cd web && npm ci

dev-db:
	docker start tiiv-dev-db 2>/dev/null || docker run -d --name tiiv-dev-db -p 127.0.0.1:55432:5432 \
	  -e POSTGRES_USER=tiiv -e POSTGRES_PASSWORD=tiiv -e POSTGRES_DB=tiiv postgres:17-alpine
	@until docker exec tiiv-dev-db pg_isready -q -U tiiv -h 127.0.0.1; do sleep 0.3; done

# Uses .env.dev, created with random keys on the first run and ignored by git.
.env.dev:
	@umask 077; { echo "DATABASE_URL=$(DEV_DB)"; echo "APP_BASE_URL=http://localhost:8080"; \
	  echo "ENCRYPTION_KEY=$$(openssl rand -base64 32)"; echo "REDACTION_HMAC_KEY=$$(openssl rand -hex 32)"; \
	  echo "SESSION_SECRET=$$(openssl rand -hex 32)"; } > .env.dev

dev: dev-db web-deps .env.dev
	@trap 'kill 0' EXIT; set -a; . ./.env.dev; set +a; go run ./cmd/server & (cd web && npm run dev) & wait

test: test-go test-web
test-go:
	go test ./...
test-web: web-deps
	cd web && npm test

test-int:
	@docker rm -f $(TEST_DB_NAME) >/dev/null 2>&1 || true
	@docker run -d --name $(TEST_DB_NAME) -p 127.0.0.1:$(TEST_DB_PORT):5432 --tmpfs /var/lib/postgresql/data \
	  -e POSTGRES_USER=tiiv -e POSTGRES_PASSWORD=tiiv postgres:17-alpine -c fsync=off >/dev/null
	@until docker exec $(TEST_DB_NAME) pg_isready -q -U tiiv -h 127.0.0.1; do sleep 0.3; done
	@TEST_DATABASE_URL="$(TEST_DB)" go test -count=1 ./...; code=$$?; docker rm -f $(TEST_DB_NAME) >/dev/null; exit $$code

lint: lint-vet lint-go lint-web
lint-vet:
	go vet ./...
lint-go:
	golangci-lint run
lint-web: web-deps
	cd web && npm run lint

generate:
	sqlc generate

migrate:
	goose -dir migrations postgres "$${DATABASE_URL:-$(DEV_DB)}" up

build: web-deps
	cd web && npm run build
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/tiiv-network ./cmd/server

# Run on the VM: make deploy VERSION=v1.0.0
deploy:
	VERSION=$(VERSION) docker compose pull app
	VERSION=$(VERSION) docker compose up -d
