.PHONY: build run swagger vendor tidy

BINARY=vectovm-mapi

build:
	go build -mod=vendor -o bin/$(BINARY) ./cmd/vectovm-mapi

run: build
	./bin/$(BINARY)

swagger:
	GOFLAGS=-mod=mod go run github.com/swaggo/swag/cmd/swag@v1.16.4 init -g cmd/vectovm-mapi/main.go -o api/docs

vendor:
	GOFLAGS=-mod=mod go mod tidy
	GOFLAGS=-mod=mod go mod vendor

tidy:
	go mod tidy
