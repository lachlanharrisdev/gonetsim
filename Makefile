.PHONY: build test lint fmt

build:
	go build ./...

test:
	go test -race ./...

lint:
	golangci-lint run

fmt:
	gofmt -w .
