.PHONY: build test fmt setup verify

build:
	go build -o bin/csctl ./cmd/csctl

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal

setup:
	go mod download

verify: fmt test build
