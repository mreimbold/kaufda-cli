// Package main is the entrypoint for the kaufda CLI binary.
package main

import (
	"os"

	"github.com/mreimbold/kaufda-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
