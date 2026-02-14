all: dev

dev:
	go run ./cmd/server/main.go

i:
	go mod tidy