# This file provides commands for running, building, checking, and cleaning prepDeck.
.PHONY: run build test vet fmt clean

build:
	go build -o bin/prepdeck ./cmd/prepdeck

run:
	go run ./cmd/prepdeck

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

clean:
	go clean
	rm -f bin/prepdeck
