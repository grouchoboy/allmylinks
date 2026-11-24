.PHONY: dev test

dev:
	go run main.go

test:
	go test ./...
