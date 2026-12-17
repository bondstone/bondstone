// Package cli is bondstone's command line.
package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
)

// Commands names every command of bondstone, in the order that the usage hint lists them.
var Commands = []string{checkName, profileCheckName, genName, initName, contextName, baselineName, reportName, newName, statusName, supersedeName,
	waiveName, rulesName, explainName, graphName, packTestName, packsName, updateName}

// Main runs bondstone with its arguments, the program's name first, and gives its exit
// status. The program's name is the path that the engine was started as, which the library
// is found beside.
func Main(args []string, stdout, stderr io.Writer) int {
	started := ""
	if len(args) > 0 {
		started = args[0]
		args = args[1:]
	}
	switch {
	case len(args) == 0:
		return usage(stderr, "no command given")
	case args[0] == checkName:
		return command(checkName, checkForHosts, args[1:], started, stdout, stderr)
	case args[0] == genName:
		return command(genName, runGen, args[1:], started, stdout, stderr)
	case args[0] == initName:
		return command(initName, runInit, args[1:], started, stdout, stderr)
	case len(args) >= 2 && args[0] == "pack" && args[1] == "test":
		return command(packTestName, runPackTest, args[2:], started, stdout, stderr)
	case len(args) >= 2 && args[0] == "profile" && args[1] == "check":
		return command(profileCheckName, profileCheck, args[2:], started, stdout, stderr)
	case args[0] == contextName:
		return command(contextName, runContext, args[1:], started, stdout, stderr)
	case args[0] == baselineName:
		return command(baselineName, runBaseline, args[1:], started, stdout, stderr)
	case args[0] == reportName:
		return command(reportName, runReport, args[1:], started, stdout, stderr)
	case args[0] == explainName:
		return command(explainName, runExplain, args[1:], started, stdout, stderr)
	case args[0] == graphName:
		return command(graphName, runGraph, args[1:], started, stdout, stderr)
	case args[0] == rulesName:
		return command(rulesName, runRules, args[1:], started, stdout, stderr)
	case args[0] == packsName:
		return command(packsName, runPacks, args[1:], started, stdout, stderr)
	case args[0] == updateName:
		return command(updateName, runUpdate, args[1:], started, stdout, stderr)
	case args[0] == newName:
		return command(newName, runNew, args[1:], started, stdout, stderr)
	case args[0] == statusName:
		return command(statusName, runStatus, args[1:], started, stdout, stderr)
	case args[0] == supersedeName:
		return command(supersedeName, runSupersede, args[1:], started, stdout, stderr)
	case args[0] == waiveName:
		return command(waiveName, runWaive, args[1:], started, stdout, stderr)
	case args[0] == "profile" && len(args) == 1:
		return usage(stderr, `"profile" needs a command: check`)
	case args[0] == "profile":
		return usage(stderr, fmt.Sprintf("unknown command %q", "profile "+args[1]))
	case args[0] == "pack" && len(args) == 1:
		return usage(stderr, `"pack" needs a command: test`)
	case args[0] == "pack":
		return usage(stderr, fmt.Sprintf("unknown command %q", "pack "+args[1]))
	default:
		return usage(stderr, fmt.Sprintf("unknown command %q", args[0]))
	}
}

// ParseOnly tells whether bondstone accepts a command line, the arguments after the program's
// name: it names a command and every option and argument is one that the command takes. It
// opens no repository and runs nothing.
func ParseOnly(args []string) error {
	for _, name := range Commands {
		words := strings.Fields(name)
		if len(args) < len(words) || !slices.Equal(args[:len(words)], words) {
			continue
		}
		var errs bytes.Buffer
		if command(name, nil, args[len(words):], "", io.Discard, &errs) != 0 {
			return errors.New(strings.TrimSpace(errs.String()))
		}
		return nil
	}
	return fmt.Errorf("%q names no command", strings.Join(args, " "))
}

// usage reports a command line that cannot be run.
func usage(stderr io.Writer, msg string) int {
	diag.WriteEnvText(stderr, &diag.EnvError{Message: msg, Hint: "The commands are: " + strings.Join(Commands, ", ") + "."})
	return diag.Environment.ExitStatus()
}
