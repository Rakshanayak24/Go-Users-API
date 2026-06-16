.PHONY: run build test lint sqlc migrate docker-up docker-down tidy

# ── Local development ──────────────────────────────────────────────────
run:
	go run ./cmd/server

build:
	go build -ldflags="-w -s" -o server ./cmd/server

test:
	go test ./... -v -race -count=1

lint:
	golangci-lint run ./...

tidy:
	go mod tidy

# ── SQLC code generation ───────────────────────────────────────────────
sqlc:
	sqlc generate

# ── Database migration (requires migrate CLI) ──────────────────────────
migrate-up:
	migrate -path db/migrations -database "$$DATABASE_URL" up

migrate-down:
	migrate -path db/migrations -database "$$DATABASE_URL" down

# ── Docker ─────────────────────────────────────────────────────────────
docker-up:
	docker compose up --build -d

docker-down:
	docker compose down -v

docker-logs:
	docker compose logs -f api
