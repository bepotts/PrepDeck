# This file provides commands for running, building, checking, and cleaning prepDeck.
.PHONY: run build test vet fmt check clean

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

check:
	$(MAKE) fmt
	$(MAKE) vet

clean:
	go clean
	rm -f bin/prepdeck
