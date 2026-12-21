# Shortcuts. `docker compose up` is all a reviewer needs; these help while
# working on the code.

DB_URL ?= postgres://seats:seats@localhost:5432/seats?sslmode=disable

.PHONY: up down fresh test test-unit fmt explain

# Run everything (api, web, postgres, mailpit).
up:
	docker compose up --build

down:
	docker compose down

# Start again from an empty database.
fresh:
	docker compose down -v && docker compose up --build

# Unit tests only: no database needed.
test-unit:
	cd api && go test ./internal/otp/...

# Everything, including the integration tests. They need a real PostgreSQL:
# this brings one up with compose and points the tests at it.
test:
	docker compose up -d db
	@until docker compose exec -T db pg_isready -U seats -d seats >/dev/null 2>&1; do sleep 1; done
	cd api && TEST_DATABASE_URL="$(DB_URL)" go test ./... -count=1

fmt:
	cd api && gofmt -w . && go vet ./...

# Prints the EXPLAIN ANALYZE quoted in the README, against a scratch database
# holding about 10,000 signups.
explain:
	docker compose up -d db
	@until docker compose exec -T db pg_isready -U seats -d seats >/dev/null 2>&1; do sleep 1; done
	cd api && TEST_DATABASE_URL="$(DB_URL)" go test ./internal/httpapi/ -run TestExplainPromotionQuery -v -count=1
