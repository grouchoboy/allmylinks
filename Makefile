DATABASE_URL ?= sqlite3://./app.db
MIGRATIONS_DIR := migrations
COVERAGE_FILE := coverage.out

.PHONY: dev test cover cover-html migrate migrate-down migrate-create sqlc fmt-check lint vuln check

dev:
	go run .

test:
	go test ./...

cover:
	go test -coverprofile=$(COVERAGE_FILE) ./...
	go tool cover -func=$(COVERAGE_FILE)

cover-html: cover
	go tool cover -html=$(COVERAGE_FILE)

migrate:
	migrate -path "$(MIGRATIONS_DIR)" -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path "$(MIGRATIONS_DIR)" -database "$(DATABASE_URL)" down 1

migrate-create:
	@test -n "$(name)" || (echo "Usage: make migrate-create name=create_users"; exit 1)
	migrate create -ext sql -dir "$(MIGRATIONS_DIR)" -seq "$(name)"

sqlc:
	sqlc generate

fmt-check:
	@unformatted=$$(find . -name '*.go' -not -path './internal/db/*' -not -path './ui/*' -exec gofmt -l {} +); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

lint:
	golangci-lint run ./...
	sqlc vet

vuln:
	govulncheck ./...

check: fmt-check lint
	go test -race ./...

