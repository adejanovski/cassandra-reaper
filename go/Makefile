VERSION ?= dev

.PHONY: build test

build:
	go build -ldflags "-X main.version=$(VERSION)" -o bin/reaper ./cmd/reaper

test:
	go test -race ./...
