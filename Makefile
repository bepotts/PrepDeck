# This file provides commands for building, checking, migrating, and running prepDeck.
.PHONY: run build test coverage coverage-html vet lint vuln verify-deps fmt format-check check clean act-list act-build act-test act-security act-codeql act-release act-ci act-all
.PHONY: migrate-diff migrate-preview migrate-apply migrate-status
.PHONY: release-check release-snapshot

ATLAS ?= atlas
ATLAS_ENV ?= local
MIGRATION_NAME ?= initial_schema
STATICCHECK_VERSION := v0.8.2
GORELEASER ?= goreleaser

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

# Lints every Go package with the same pinned analyzer used in CI.
lint:
	go run honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION) ./...

# Checks for known vulnerabilities reachable from prepDeck packages.
vuln:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# Downloads module dependencies and verifies the module cache contents.
verify-deps:
	go mod download
	go mod verify

# Formats all Go source files in place.
fmt:
	gofmt -w .

# Reports unformatted Go source without changing files.
format-check:
	@files=$$(gofmt -l .) || exit $$?; \
	if [ -n "$$files" ]; then \
		printf 'Go files need formatting:\n%s\n' "$$files"; \
		exit 1; \
	fi

# Checks dependency integrity, formatting, static analysis, lint, and vulnerabilities.
check: verify-deps format-check vet lint vuln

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

# Runs formatting, vet, lint, vulnerability checks, and race-enabled unit tests in Linux.
act-test:
	$(ACT) push -W .github/workflows/test.yml -j test --matrix os:ubuntu-latest $(ACT_FLAGS) $(ACT_ARGS)

# Runs dependency scanning without the GitHub-hosted CodeQL service.
act-security:
	$(ACT) push -W .github/workflows/security.yml -j vulnerabilities $(ACT_FLAGS) $(ACT_ARGS)

# Runs CodeQL locally without uploading results; credentials can be supplied through act.
act-codeql:
	$(ACT) push -W .github/workflows/security.yml -j codeql $(ACT_FLAGS) $(ACT_ARGS)

# Validates the GoReleaser configuration.
release-check:
	$(GORELEASER) check

# Builds release archives and checksums locally without signing or publishing.
release-snapshot:
	$(GORELEASER) release --snapshot --clean --skip=sign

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
