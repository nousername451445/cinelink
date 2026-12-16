BINARY := bin/film2gether
ifeq ($(OS),Windows_NT)
BINARY := bin/film2gether.exe
endif

.PHONY: web build check e2e snapshot
web:
	npm --prefix web ci
	npm --prefix web run build

build: web
	go build -trimpath -o $(BINARY) ./cmd/film2gether

check: web
	npm --prefix web run lint
	npm --prefix web test
	go vet ./...
	go test ./...

e2e: build
	npm --prefix web run e2e

snapshot: web
	goreleaser release --snapshot --clean
