.PHONY: build test lint fmt references validate-skill

build:
	go build ./...

test:
	go test -race ./...

lint:
	golangci-lint run

fmt:
	gofmt -w .

references:
	mkdir -p skills/gonetsim/references
	cp docs/*.md skills/gonetsim/references/