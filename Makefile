SHELL := /bin/bash

APP := backend
PKG := ./...

.PHONY: run build tidy test fmt vet ci

run:
	go run ./cmd/server

build:
	CGO_ENABLED=0 go build -o bin/server ./cmd/server

tidy:
	go mod tidy

fmt:
	go fmt $(PKG)

vet:
	go vet $(PKG)

test:
	go test -race -count=1 $(PKG)

ci: fmt vet test build

