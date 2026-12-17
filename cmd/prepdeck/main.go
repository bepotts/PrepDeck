// This file starts prepDeck and reports command execution errors.
package main

import (
	"fmt"
	"os"

	"prepdeck/internal/cli"
)

// main executes the CLI and exits with a nonzero status if a command fails.
func main() {
	if err := cli.RootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
