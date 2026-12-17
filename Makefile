# This file provides commands for building, checking, migrating, and running prepDeck.
.PHONY: run build test coverage coverage-html vet fmt check clean act-list act-build act-test act-security act-codeql act-release act-ci act-all
.PHONY: migrate-diff migrate-preview migrate-apply migrate-status

ATLAS ?= atlas
ATLAS_ENV ?= local
MIGRATION_NAME ?= initial_schema

ACT ?= act
# Uses Ubuntu 22.04 to avoid newer GNU tar syscall failures under AMD64 emulation.
ACT_IMAGE ?= catthehacker/ubuntu:act-22.04
ACT_ARCH ?= linux/amd64
# Pass extra act options, for example ACT_ARGS=--dryrun.
ACT_ARGS ?=
ACT_FLAGS = --platform ubuntu-latest=$(ACT_IMAGE) --container-architecture $(ACT_ARCH)

# Builds the prepDeck executable in bin.
build:
	go build -o bin/prepdeck ./cmd/prepdeck

# Runs prepDeck directly from source, forwarding optional ARGS to the CLI.
run:
	go run ./cmd/prepdeck $(ARGS)

# Runs unit tests for every Go package.
test:
	go test ./...

# Runs all tests and reports statement coverage, including tests in separate packages.
coverage:
	go test -coverpkg=./... -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

# Generates an HTML report from a fresh coverage run.
coverage-html: coverage
	go tool cover -html=coverage.out -o coverage.html

# Checks every Go package for likely correctness bugs.
vet:
	go vet ./...

# Formats all Go source files in place.
fmt:
	gofmt -w .

# Formats source files, then runs static checks.
check:
	$(MAKE) fmt
	$(MAKE) vet

# Generates a migration from sql/; override MIGRATION_NAME for subsequent changes.
migrate-diff:
	$(ATLAS) migrate diff "$(MIGRATION_NAME)" --env "$(ATLAS_ENV)"

# Previews pending migrations without applying them to the target database.
migrate-preview:
	$(ATLAS) migrate apply --env "$(ATLAS_ENV)" --dry-run

# Applies pending migrations to the configured database.
migrate-apply:
	$(ATLAS) migrate apply --env "$(ATLAS_ENV)"

# Shows which migrations have been applied and which remain pending.
migrate-status:
	$(ATLAS) migrate status --env "$(ATLAS_ENV)"

# Lists available jobs without starting containers.
act-list:
	$(ACT) --list $(ACT_FLAGS) $(ACT_ARGS)

# Runs only the Linux entry of the hosted build matrix.
act-build:
	$(ACT) push -W .github/workflows/build.yml -j build --matrix os:ubuntu-latest $(ACT_FLAGS) $(ACT_ARGS)

# Runs formatting, vet, and race-enabled unit tests in Linux.
act-test:
	$(ACT) push -W .github/workflows/test.yml -j test --matrix os:ubuntu-latest $(ACT_FLAGS) $(ACT_ARGS)

# Runs dependency scanning without the GitHub-hosted CodeQL service.
act-security:
	$(ACT) push -W .github/workflows/security.yml -j vulnerabilities $(ACT_FLAGS) $(ACT_ARGS)

# Runs CodeQL locally without uploading results; credentials can be supplied through act.
act-codeql:
	$(ACT) push -W .github/workflows/security.yml -j codeql $(ACT_FLAGS) $(ACT_ARGS)

# Exercises release validation and packaging using a synthetic tag, without publishing.
act-release:
	$(ACT) push -W .github/workflows/release.yml -j release -e .github/act/release.json $(ACT_FLAGS) $(ACT_ARGS)

# Runs the routine local CI checks sequentially to limit container resource use.
act-ci:
	$(MAKE) act-build
	$(MAKE) act-test
	$(MAKE) act-security

# Lists jobs and runs every local workflow once, stopping at the first failure.
act-all:
	$(MAKE) act-list
	$(MAKE) act-ci
	$(MAKE) act-codeql
	$(MAKE) act-release

# Cleans Go build artifacts and removes the prepDeck executable.
clean:
	go clean
	rm -f bin/prepdeck
