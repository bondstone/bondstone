package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/repo"
)

const profileCheckName = "profile check"

const profileCheckOptions = "profile check takes --format text|json and -C <dir>."

// profileCheck runs bondstone profile check: it reads the profile and the components it
// names, and reports every problem in them.
// bondstone: CMD-profile-check
func profileCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(profileCheckName, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	format := fs.String("format", "text", "")
	dir := fs.String("C", "", "")
	if err := fs.Parse(args); err != nil {
		return badCommandLine(stderr, args, err)
	}
	if fs.NArg() > 0 {
		return commandLineError(stderr, fmt.Sprintf("unexpected argument %q for %q", fs.Arg(0), profileCheckName))
	}
	if *format != "text" && *format != "json" {
		return commandLineError(stderr, fmt.Sprintf("unknown format %q for --format", *format))
	}
	report := run(*dir)
	if *format == "json" {
		diag.WriteJSON(stdout, report)
	} else if report.Error != nil {
		diag.WriteEnvText(stderr, report.Error)
	} else {
		diag.WriteText(stdout, report)
	}
	return report.Outcome.ExitStatus()
}

// run checks the configuration of the repository that holds dir, or the current folder.
func run(dir string) *diag.Report {
	start, env := startDir(dir)
	if env != nil {
		return diag.NewEnvReport(profileCheckName, env)
	}
	r, env := repo.Open(start)
	if env != nil {
		return diag.NewEnvReport(profileCheckName, env)
	}
	m, diags, env := config.Load(r)
	if env != nil {
		return diag.NewEnvReport(profileCheckName, env)
	}
	return diag.NewReport(profileCheckName, diags, &m.Counts)
}

// startDir resolves -C against the current folder.
// bondstone: REQ-CFG-001
func startDir(dir string) (string, *diag.EnvError) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", &diag.EnvError{Message: "the current folder cannot be read: " + err.Error(), Hint: "Run bondstone in a folder that exists, or name one with -C <dir>."}
	}
	if dir == "" {
		return cwd, nil
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(cwd, dir)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return "", &diag.EnvError{Message: fmt.Sprintf("the folder %s that -C names does not exist", dir), Hint: "Name with -C a folder that exists."}
	}
	return dir, nil
}

// badCommandLine reports, on standard error only, an option that cannot be parsed, as typed,
// with the options of the command.
// bondstone: REQ-OUT-003
func badCommandLine(stderr io.Writer, args []string, err error) int {
	msg := err.Error()
	switch {
	case strings.HasPrefix(msg, "flag provided but not defined: "):
		msg = fmt.Sprintf("unknown option %q for %q", typed(args, strings.TrimPrefix(msg, "flag provided but not defined: -")), profileCheckName)
	case strings.HasPrefix(msg, "flag needs an argument: "):
		msg = fmt.Sprintf("the option %q of %q needs a value", typed(args, strings.TrimPrefix(msg, "flag needs an argument: -")), profileCheckName)
	case err == flag.ErrHelp:
		msg = fmt.Sprintf("unknown option %q for %q", typed(args, "help"), profileCheckName)
	}
	return commandLineError(stderr, msg)
}

// commandLineError writes a command line error and gives the exit status of the environment.
func commandLineError(stderr io.Writer, msg string) int {
	diag.WriteEnvText(stderr, &diag.EnvError{Message: msg, Hint: profileCheckOptions})
	return diag.Environment.ExitStatus()
}

// typed finds an option as it was typed, with its dashes.
func typed(args []string, name string) string {
	for _, a := range args {
		if a == "--" {
			break
		}
		opt := strings.SplitN(a, "=", 2)[0]
		if strings.TrimLeft(opt, "-") == name && strings.HasPrefix(opt, "-") {
			return opt
		}
		if name == "help" && (opt == "-h" || opt == "--h") {
			return opt
		}
	}
	return "-" + name
}
