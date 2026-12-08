// Package cli is bondstone's command line.
package cli

import (
	"fmt"
	"io"

	"github.com/bondstone/bondstone/internal/diag"
)

// Main runs bondstone with its arguments, the program's name first, and gives its exit
// status.
func Main(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		args = args[1:]
	}
	switch {
	case len(args) == 0:
		return usage(stderr, "no command given")
	case args[0] == checkName:
		return command(checkName, runCheck, args[1:], stdout, stderr)
	case len(args) >= 2 && args[0] == "profile" && args[1] == "check":
		return command(profileCheckName, profileCheck, args[2:], stdout, stderr)
	case args[0] == "profile" && len(args) == 1:
		return usage(stderr, `"profile" needs a command: check`)
	case args[0] == "profile":
		return usage(stderr, fmt.Sprintf("unknown command %q", "profile "+args[1]))
	default:
		return usage(stderr, fmt.Sprintf("unknown command %q", args[0]))
	}
}

// usage reports a command line that cannot be run.
func usage(stderr io.Writer, msg string) int {
	diag.WriteEnvText(stderr, &diag.EnvError{Message: msg, Hint: "The commands are: check, profile check."})
	return diag.Environment.ExitStatus()
}
