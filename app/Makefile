.PHONY: build test fmt setup verify web-build web-test

web-build:
	cd web && npm install && npm run build
	rm -rf internal/server/web-dist
	mkdir -p internal/server/web-dist
	cp -R web/dist/. internal/server/web-dist/

web-test:
	cd web && npm test

build: web-build
	go build -o bin/csctl ./cmd/csctl

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal

setup:
	go mod download

verify: fmt web-test web-build test build
