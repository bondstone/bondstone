// Command bondstone checks a repository against its own rules.
package main

import (
	"os"

	"github.com/bondstone/bondstone/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args, os.Stdout, os.Stderr))
}
