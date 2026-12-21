package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/trailer"
)

// hints gives the hint of a command line that cannot be parsed, for each command.
var hints = map[string]string{
	checkName:        "check takes --base[=<rev>], --trailer <key>: <value> and --no-exemptions with --base, --format text|json|sarif, --strict, --date YYYY-MM-DD and -C <dir>.",
	baselineName:     "baseline takes --prune or --adopted=<rev>, --date YYYY-MM-DD, --format text|json and -C <dir>.",
	reportName:       "report takes --base[=<rev>], --trailer <key>: <value> and --no-exemptions with --base, --days <n>, --date YYYY-MM-DD, --format text|json and -C <dir>.",
	profileCheckName: "profile check takes --format text|json, --strict, --date YYYY-MM-DD and -C <dir>.",
	genName:          "gen takes --format text|json and -C <dir>.",
	initName:         "init takes --preset, --adapter, --target, --managed and --code with a value, --dry-run, --format text|json and -C <dir>.",
	packTestName:     "pack test takes <folder>..., --format text|json and -C <dir>.",
	explainName:      "explain takes one name, --format text|json and -C <dir>.",
	graphName:        "graph takes ids, --depth <n> with ids, --format text|json|mermaid, --date YYYY-MM-DD and -C <dir>.",
	contextName:      "context takes <file>..., --base[=<rev>], --format text|json, --date YYYY-MM-DD and -C <dir>.",
	rulesName:        "rules takes --format text|json and -C <dir>.",
	packsName:        "packs takes --format text|json and -C <dir>.",
	updateName:       "update takes <name>..., --restore, --format text|json and -C <dir>.",
	newName:          "new takes <type> <title>, --status <status>, --owner <name>, --set <key>=<value>..., --dry-run, --date YYYY-MM-DD, --format text|json and -C <dir>.",
	statusName:       "status takes <id> <status>, --date YYYY-MM-DD, --format text|json and -C <dir>.",
	supersedeName:    "supersede takes <id> <title>, --status <status>, --owner <name>, --set <key>=<value>..., --date YYYY-MM-DD, --format text|json and -C <dir>.",
	waiveName:        "waive takes <rule>, --node <id>, --file <path> or --all, --until YYYY-MM-DD, --reason <text>, --date YYYY-MM-DD, --format text|json and -C <dir>.",
}

// arguments gives, for each editing command, how many arguments it takes and what they are.
var arguments = map[string]struct {
	count int
	what  string
}{
	newName:       {2, "a type and a title"},
	statusName:    {2, "an id and a status"},
	supersedeName: {2, "an id and a title"},
	waiveName:     {1, "one rule"},
}

// options is what a command line gives.
type options struct {
	format  string
	dir     string
	strict  bool
	date    string // YYYY-MM-DD: the date of the run
	restore bool
	names   []string
	// base is the revision of --base=<rev>; baseTarget says that --base came alone, which
	// means the target branch.
	base       string
	baseTarget bool
	// trailers are those of --trailer, in the order given; noExemptions is --no-exemptions.
	trailers     []string
	noExemptions bool
	started      string // the path the engine was started as

	// The options of the editing commands: set holds each --set as given; status, owner and
	// dryRun are those of new and supersede; the others are those of waive, node, file and reason
	// nil when not given.
	set    []string
	status *string
	owner  *string
	dryRun bool
	node   *string
	file   *string
	all    bool
	until  string
	reason *string
	// The options of baseline: prune is --prune and adopted the revision of --adopted=<rev>.
	prune   bool
	adopted string
	// days is --days of report.
	days int
	// depth is --depth of graph as given, nil when it was not.
	depth *string
	// init holds the options of init.
	init initOptions
}

// env is what a command runs on: the repository, the installed library and the options.
type env struct {
	repo  *repo.Repo // nil for pack test with folders, which needs no git working tree
	lib   *library.Library
	opts  options
	start string // the folder the command runs in: the current folder, or -C

}

// command runs a command: it parses its options, opens the repository there, runs the
// command on it, and writes its report. With reports set the command reports on the
// repository, so --strict and --date are options of it.
func command(name string, run func(*env) *diag.Report, args []string, started string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	o := options{started: started}
	fs.StringVar(&o.format, "format", "text", "")
	fs.StringVar(&o.dir, "C", "", "")
	var date *string
	switch name {
	case checkName, profileCheckName:
		fs.BoolVar(&o.strict, "strict", false, "")
		date = fs.String("date", "", "")
	case updateName:
		fs.BoolVar(&o.restore, "restore", false, "")
	case contextName:
		date = fs.String("date", "", "")
	case baselineName:
		fs.BoolVar(&o.prune, "prune", false, "")
		date = fs.String("date", "", "")
	case reportName:
		date = fs.String("date", "", "")
	case graphName:
		date = fs.String("date", "", "")
		fs.Func("depth", "", func(s string) error {
			o.depth = &s
			return nil
		})
	}
	if name == initName {
		initFlags(fs, &o.init)
	}
	var days *string
	if name == reportName {
		days = fs.String("days", "30", "")
	}
	if _, editing := arguments[name]; editing {
		date = fs.String("date", "", "")
		editOptions(fs, name, &o)
	}
	if name == checkName || name == reportName {
		fs.Func("trailer", "", func(s string) error {
			o.trailers = append(o.trailers, s)
			return nil
		})
		fs.BoolVar(&o.noExemptions, "no-exemptions", false, "")
	}
	rest := args
	// spaced holds the places in rest of the arguments that directly follow --base alone.
	var spaced map[int]bool
	if name == baselineName {
		var without string
		if rest, without = takeAdopted(args, &o); without != "" {
			return commandLineError(stderr, name, fmt.Sprintf("the option %q of %q needs a value after =", without, name))
		}
	}
	if name == checkName || name == contextName || name == reportName {
		var empty string
		if rest, spaced, empty = takeBase(args, &o); empty != "" {
			return commandLineError(stderr, name, fmt.Sprintf("the option %q of %q needs a value", empty, name))
		}
	}
	for {
		if err := fs.Parse(rest); err != nil {
			return badCommandLine(stderr, name, args, err)
		}
		if fs.NArg() == 0 {
			break
		}
		if at := len(rest) - fs.NArg(); spaced[at] && (name == checkName || name == reportName) {
			return valueAfterSpace(stderr, name, fs.Arg(0))
		}
		if _, editing := arguments[name]; !editing && name != updateName && name != explainName && name != packTestName && name != contextName && name != graphName {
			return commandLineError(stderr, name, fmt.Sprintf("unexpected argument %q for %q", fs.Arg(0), name))
		}
		o.names = append(o.names, fs.Arg(0))
		rest = fs.Args()[1:]
	}
	if !writesFormat(name, o.format) {
		msg := fmt.Sprintf("unknown format %q for --format", o.format)
		// The command is named, since another one takes the format.
		if o.format == "sarif" {
			diag.WriteRefusal(stderr, name, &diag.EnvError{Message: msg, Hint: hints[name]})
			return diag.Environment.ExitStatus()
		}
		return commandLineError(stderr, name, msg)
	}
	if msg := misusedExemptions(o); msg != "" {
		return commandLineError(stderr, name, strings.Replace(msg, `"check"`, fmt.Sprintf("%q", name), 1))
	}
	if o.prune && o.adopted != "" {
		return commandLineError(stderr, name, "the options --prune and --adopted of \"baseline\" exclude each other")
	}
	if msg := misusedDepth(name, o); msg != "" {
		return commandLineError(stderr, name, msg)
	}
	if days != nil {
		var msg string
		if o.days, msg = daysOf(*days); msg != "" {
			return commandLineError(stderr, name, msg)
		}
	}
	// Every command that judges waivers, update too, takes today in UTC unless --date is given.
	// bondstone: REQ-CFG-038
	o.date = time.Now().UTC().Format("2006-01-02")
	if date != nil {
		if *date != "" {
			if _, err := time.Parse("2006-01-02", *date); err != nil || len(*date) != 10 {
				return commandLineError(stderr, name, fmt.Sprintf("%q is not a valid date YYYY-MM-DD for --date", *date))
			}
			o.date = *date
		}
	}
	if name == explainName && len(o.names) != 1 {
		return commandLineError(stderr, name, fmt.Sprintf("explain takes one name, and was given %d", len(o.names)))
	}
	if a, editing := arguments[name]; editing && len(o.names) != a.count {
		return commandLineError(stderr, name, fmt.Sprintf("%s takes %s, and was given %s", name, a.what, argumentCount(len(o.names))))
	}
	if msg := misusedUntil(name, o); msg != "" {
		return commandLineError(stderr, name, msg)
	}
	if name == contextName && len(o.names) == 0 && o.base == "" && !o.baseTarget {
		diag.WriteEnvText(stderr, &diag.EnvError{Message: "context needs files or --base",
			Hint: "Name the files at hand, or give --base to take those that the change touched since the base."})
		return diag.Environment.ExitStatus()
	}
	if o.restore && len(o.names) > 0 {
		return commandLineError(stderr, name, fmt.Sprintf("--restore takes no names, and was given %q", o.names[0]))
	}
	// Without a function to run, only the command line was asked about.
	if run == nil {
		return 0
	}
	report := open(name, o, run)
	if report.Init != nil {
		diag.WriteInit(stdout, stderr, o.format, report)
	} else if o.format == "json" {
		diag.WriteJSON(stdout, report)
	} else if o.format == "sarif" {
		diag.WriteSARIF(stdout, report)
	} else if report.Error != nil {
		diag.WriteEnvText(stderr, report.Error)
	} else if report.Graph != nil {
		writeGraphStreams(stdout, stderr, o.format, report)
	} else if report.Edit != nil {
		diag.WriteEdit(stdout, stderr, report)
	} else if report.Baseline != nil && report.Baseline.Refused != nil {
		diag.WriteText(stdout, report)
		diag.WriteRefusal(stderr, name, report.Baseline.Refused)
	} else if report.Context != nil && report.Context.Refused != nil {
		diag.WriteRefusal(stderr, name, report.Context.Refused)
	} else if report.Update != nil && report.Update.Refused != nil {
		diag.WriteEnvText(stderr, report.Update.Refused)
	} else {
		diag.WriteText(stdout, report)
	}
	return report.Outcome.ExitStatus()
}

// writesFormat tells whether a command writes its result in a format: every one in text and
// JSON, only check in SARIF, since what the others report is no result of a check, and only graph
// as a Mermaid flowchart.
// bondstone: REQ-OUT-007
func writesFormat(name, format string) bool {
	return format == "text" || format == "json" || format == "sarif" && name == checkName || format == "mermaid" && name == graphName
}

// takeAdopted takes --adopted=<rev> out of the arguments of baseline, whose value goes after =
// only. It gives the other arguments, and the option as typed when it has no value.
func takeAdopted(args []string, o *options) (rest []string, without string) {
	for i, a := range args {
		if a == "--" {
			return append(rest, args[i:]...), ""
		}
		option, value, _ := strings.Cut(a, "=")
		if option != "--adopted" && option != "-adopted" {
			rest = append(rest, a)
			continue
		}
		if value == "" {
			return nil, option
		}
		o.adopted = value
	}
	return rest, ""
}

var wholeNumber = regexp.MustCompile(`^[0-9]+$`)

// daysOf reads --days, a whole number from 0, whose default is 30, or says why it is none.
// bondstone: REQ-REP-003
func daysOf(given string) (int, string) {
	if days, err := strconv.Atoi(given); err == nil && wholeNumber.MatchString(given) {
		return days, ""
	}
	return 0, fmt.Sprintf("--days takes a number of days, and was given %q", given)
}

// editOptions declares the options of an editing command besides --date, --format and -C.
func editOptions(fs *flag.FlagSet, name string, o *options) {
	// given keeps a value that may be empty apart from one that was not given.
	given := func(option string, into **string) {
		fs.Func(option, "", func(s string) error {
			*into = &s
			return nil
		})
	}
	switch name {
	case newName, supersedeName:
		given("status", &o.status)
		given("owner", &o.owner)
		fs.Func("set", "", func(s string) error {
			o.set = append(o.set, s)
			return nil
		})
		if name == newName {
			fs.BoolVar(&o.dryRun, "dry-run", false, "")
		}
	case waiveName:
		given("node", &o.node)
		given("file", &o.file)
		given("reason", &o.reason)
		fs.BoolVar(&o.all, "all", false, "")
		fs.StringVar(&o.until, "until", "", "")
	}
}

// initFlags declares the options of init besides --format and -C.
func initFlags(fs *flag.FlagSet, o *initOptions) {
	each := func(option string, into *[]string) {
		fs.Func(option, "", func(s string) error {
			*into = append(*into, s)
			return nil
		})
	}
	each("preset", &o.Presets)
	each("adapter", &o.Adapters)
	each("managed", &o.Managed)
	each("code", &o.Code)
	fs.StringVar(&o.Target, "target", "", "")
	fs.BoolVar(&o.DryRun, "dry-run", false, "")
}

// misusedUntil says why the --until of waive cannot be taken as given: it must be a date. It
// gives "" when it can, and for every other command.
func misusedUntil(name string, o options) string {
	if name != waiveName {
		return ""
	}
	if o.until == "" {
		return `"waive" needs --until YYYY-MM-DD`
	}
	if _, err := time.Parse("2006-01-02", o.until); err != nil || len(o.until) != 10 {
		return fmt.Sprintf("%q is not a valid date YYYY-MM-DD for --until", o.until)
	}
	return ""
}

// argumentCount writes how many arguments were given.
func argumentCount(n int) string {
	if n == 1 {
		return "1 argument"
	}
	return fmt.Sprintf("%d arguments", n)
}

// misusedExemptions says why --trailer and --no-exemptions cannot be taken as given: each needs
// --base, they exclude each other, and a trailer is written <key>: <value>. It gives "" when
// they can.
// bondstone: REQ-EXM-006
func misusedExemptions(o options) string {
	based := o.base != "" || o.baseTarget
	switch {
	case len(o.trailers) > 0 && !based:
		return `the option --trailer of "check" needs --base`
	case o.noExemptions && !based:
		return `the option --no-exemptions of "check" needs --base`
	case len(o.trailers) > 0 && o.noExemptions:
		return `the options --trailer and --no-exemptions of "check" exclude each other`
	}
	for _, s := range o.trailers {
		if _, ok := trailer.Given(s); !ok {
			return fmt.Sprintf("%q is no trailer for --trailer; write it as <key>: <value>", s)
		}
	}
	return ""
}

// takeBase takes --base out of the arguments of check before the flag parser reads them, since
// that cannot tell --base alone, which means the target branch, from --base=<rev>. It gives the
// other arguments, the places among them of those that directly follow --base alone, and the
// option as typed when it is written with = and no value.
// bondstone: REQ-HIS-001
func takeBase(args []string, o *options) (rest []string, spaced map[int]bool, empty string) {
	spaced = map[int]bool{}
	for i, a := range args {
		if a == "--" {
			return append(rest, args[i:]...), spaced, ""
		}
		option, value, hasValue := strings.Cut(a, "=")
		if option != "--base" && option != "-base" {
			rest = append(rest, a)
			continue
		}
		if hasValue && value == "" {
			return nil, nil, option
		}
		o.base, o.baseTarget = value, !hasValue
		if !hasValue {
			spaced[len(rest)] = true
		}
	}
	return rest, spaced, ""
}

// valueAfterSpace refuses a revision written after --base with a space, saying how to write it.
// bondstone: REQ-HIS-001
func valueAfterSpace(stderr io.Writer, name, value string) int {
	diag.WriteEnvText(stderr, &diag.EnvError{
		Message: fmt.Sprintf("%s takes no argument %q; write --base=%s", name, value, value),
		Hint:    fmt.Sprintf("Write the value of --base after =, as --base=%s.", value),
	})
	return diag.Environment.ExitStatus()
}

// open runs a command on the repository that holds dir, or the current folder.
func open(name string, o options, run func(*env) *diag.Report) *diag.Report {
	start, e := startDir(o.dir)
	if e != nil {
		return diag.NewEnvReport(name, e)
	}
	// pack test names the folders of its components, and needs a git working tree only without them.
	if name == packTestName && len(o.names) > 0 {
		return run(&env{lib: library.Find(o.started), opts: o, start: start})
	}
	r, e := repo.Open(start)
	if e != nil {
		return diag.NewEnvReport(name, e)
	}
	return run(&env{repo: r, lib: library.Find(o.started), opts: o, start: start})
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
func badCommandLine(stderr io.Writer, name string, args []string, err error) int {
	msg := err.Error()
	switch {
	case strings.HasPrefix(msg, "flag provided but not defined: "):
		msg = fmt.Sprintf("unknown option %q for %q", typed(args, strings.TrimPrefix(msg, "flag provided but not defined: -")), name)
	case strings.HasPrefix(msg, "flag needs an argument: "):
		msg = fmt.Sprintf("the option %q of %q needs a value", typed(args, strings.TrimPrefix(msg, "flag needs an argument: -")), name)
	case err == flag.ErrHelp:
		msg = fmt.Sprintf("unknown option %q for %q", typed(args, "help"), name)
	}
	return commandLineError(stderr, name, msg)
}

// commandLineError writes a command line error and gives the exit status of the environment.
// An editing command names itself, as it does when it refuses.
func commandLineError(stderr io.Writer, name, msg string) int {
	e := &diag.EnvError{Message: msg, Hint: hints[name]}
	if _, editing := arguments[name]; editing {
		diag.WriteRefusal(stderr, name, e)
	} else {
		diag.WriteEnvText(stderr, e)
	}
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
