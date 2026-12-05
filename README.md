# PrepDeck

PrepDeck is a minimal Go application using the standard library. Its executable
is named `prepdeck`.

## Requirements

- Go 1.27 or later
- Make (optional)

## Run

```sh
go run ./cmd/prepdeck
```

## Build

```sh
go build -o bin/prepdeck ./cmd/prepdeck
./bin/prepdeck
```

## Development

```sh
make fmt
make vet
make test
```

The Makefile also provides `run`, `build`, and `clean` targets.

## Layout

```text
cmd/prepdeck/main.go  Application entry point
go.mod               Module definition
Makefile             Common development commands
```

Add application packages under `internal/` as needed. Before publishing or
importing this module elsewhere, change `prepdeck` in `go.mod` to your repository
path (for example, `github.com/yourname/prepdeck`).
