# PrepDeck

prepDeck is a Go CLI and terminal application. Its executable
is named `prepdeck`.

## Requirements

- Go 1.27 or later
- Make (optional)

## Run

```sh
go run ./cmd/prepdeck
```

The default command shows help. Run `go run ./cmd/prepdeck tui` for the
Bubble Tea UI or `go run ./cmd/prepdeck prompt` for a Huh form.

The application uses Cobra for commands, Bubble Tea for terminal UI state,
Bubbles for UI components, Lip Gloss for styling, and Huh for interactive forms.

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
internal/cli/        Cobra commands and Huh prompts
internal/tui/        Bubble Tea UI with Bubbles and Lip Gloss
go.mod               Module definition
Makefile             Common development commands
```

Add application packages under `internal/` as needed. Before publishing or
importing this module elsewhere, change `prepdeck` in `go.mod` to your repository
path (for example, `github.com/yourname/prepdeck`).
