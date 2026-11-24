DATABASE_URL ?= sqlite3://./app.db
MIGRATIONS_DIR := migrations

.PHONY: migrate-up migrate-down migrate-create

dev:
	go run main.go

test:
	go test ./...

migrate:
	migrate -path "$(MIGRATIONS_DIR)" -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path "$(MIGRATIONS_DIR)" -database "$(DATABASE_URL)" down 1

migrate-create:
	@test -n "$(name)" || (echo "Usage: make migrate-create name=create_users"; exit 1)
	migrate create -ext sql -dir "$(MIGRATIONS_DIR)" -seq "$(name)"

