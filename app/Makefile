.PHONY: build test fmt setup

build:
	go build -o bin/csctl ./cmd/csctl

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal

setup:
	go mod download
