# This file provides commands for running, building, checking, and cleaning prepDeck.
.PHONY: run build test vet fmt clean

run:
	go run ./cmd/prepdeck

build:
	go build -o bin/prepdeck ./cmd/prepdeck

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

clean:
	go clean
	rm -f bin/prepdeck
