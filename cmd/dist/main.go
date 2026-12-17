// Command dist builds the packages of bondstone from a commit of this repository, and answers
// what its release workflow asks. It is no part of the engine.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/bondstone/bondstone/internal/dist"
)

const usage = "give -engine <version>, -library <version> or both"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	return build(args, stdout, stderr)
}

// build builds the packages that the options name.
func build(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("dist", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("o", "", "the folder to write into, which must be empty or not exist")
	engine := fs.String("engine", "", "the version of the engine's package to build")
	library := fs.String("library", "", "the version of the library's package to build")
	commit := fs.String("commit", "HEAD", "the commit to build from")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	switch {
	case fs.NArg() > 0:
		fmt.Fprintf(stderr, "dist: unexpected argument %q\n", fs.Arg(0))
		return 2
	case *engine == "" && *library == "":
		fmt.Fprintln(stderr, "dist: "+usage)
		return 2
	case *out == "":
		fmt.Fprintln(stderr, "dist: give -o <folder>, the folder to write into")
		return 2
	}
	written, err := dist.Build(".", *commit, *engine, *library, *out)
	if err != nil {
		fmt.Fprintf(stderr, "dist: %v\n", err)
		return 1
	}
	for _, name := range written {
		fmt.Fprintf(stdout, "wrote %s\n", name)
	}
	return 0
}
