.PHONY: tidy build test cover lint fmt vet check clean

BINARY := kubectl-polygraph


PKG     := github.com/samceena/polygraph
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
LDFLAGS := -s -w -X $(PKG)/internal/cli.version=$(VERSION) -X $(PKG)/internal/cli.commit=$(COMMIT)


tidy:
	go mod tidy

build:
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/kubectl-polygraph

test:
	go test ./... -race

cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out

lint:
	golangci-lint run ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

check: fmt vet lint test

clean:
	rm -rf bin coverage.out
