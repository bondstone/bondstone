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
	if len(args) > 0 && args[0] == "tag" {
		return tag(args[1:], stdout, stderr)
	}
	return build(args, stdout, stderr)
}

// tag says what a tag publishes from the commit that is checked out, one value per line as a
// workflow reads its outputs.
func tag(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "dist: give tag <tag>")
		return 2
	}
	engine, err := dist.EngineVersionAt(".", "HEAD")
	if err == nil {
		var p dist.Plan
		if p, err = dist.Tag(args[0], engine); err == nil {
			fmt.Fprintf(stdout, "package=%s\nversion=%s\nprerelease=%t\n", p.Package, p.Version, p.Prerelease)
			return 0
		}
	}
	fmt.Fprintf(stderr, "dist: %v\n", err)
	return 1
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
