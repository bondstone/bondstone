package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/config"
)

func TestCommandLineThatCannotBeRun(t *testing.T) {
	const baselineHint = "baseline takes --prune or --adopted=<rev>, --date YYYY-MM-DD, --format text|json and -C <dir>."
	const reportHint = "report takes --base[=<rev>], --trailer <key>: <value> and --no-exemptions with --base, --days <n>, --date YYYY-MM-DD, --format text|json and -C <dir>."
	for _, c := range []struct {
		args       []string
		says, hint string
	}{
		{[]string{"check", "--frmat", "json"}, `"--frmat"`, "check takes --base[=<rev>], --trailer <key>: <value> and --no-exemptions with --base, --format text|json|sarif, --strict, --date YYYY-MM-DD and -C <dir>."},
		{[]string{"profile", "check", "--frmat", "json"}, `"--frmat"`, "profile check takes --format text|json, --strict, --date YYYY-MM-DD and -C <dir>."},
		{[]string{"packs", "--frmat", "json"}, `"--frmat"`, "packs takes --format text|json and -C <dir>."},
		{[]string{"update", "--frmat", "json"}, `"--frmat"`, "update takes <name>..., --restore, --format text|json and -C <dir>."},
		{[]string{"packs", "adr"}, `"adr"`, "packs takes --format text|json and -C <dir>."},
		{[]string{"baseline", "--prune", "--adopted=HEAD"}, "exclude each other", baselineHint},
		{[]string{"baseline", "--adopted"}, `"--adopted"`, baselineHint},
		{[]string{"baseline", "--adopted="}, `"--adopted"`, baselineHint},
		{[]string{"baseline", "--adopted", "HEAD"}, `"--adopted"`, baselineHint},
		{[]string{"baseline", "extra"}, `"extra"`, baselineHint},
		{[]string{"baseline", "--strict"}, `"--strict"`, baselineHint},
		{[]string{"report", "--trailer", "Spec-Impact: x"}, `--trailer of "report" needs --base`, reportHint},
		{[]string{"report", "--no-exemptions"}, `--no-exemptions of "report" needs --base`, reportHint},
		{[]string{"report", "--base", "main"}, "write --base=main", "Write the value of --base after =, as --base=main."},
		{[]string{"report", "--days", "1.5"}, `was given "1.5"`, reportHint},
		{[]string{"report", "--days="}, `was given ""`, reportHint},
		{nil, "no command given", "The commands are: check, profile check, gen, context, baseline, report, new, status, supersede, waive, rules, explain, graph, pack test, packs, update."},
		{[]string{"nosuch"}, `"nosuch"`, "The commands are: check, profile check, gen, context, baseline, report, new, status, supersede, waive, rules, explain, graph, pack test, packs, update."},
	} {
		var out, errs bytes.Buffer
		status := Main(append([]string{"bondstone"}, c.args...), &out, &errs)
		if status != 3 || out.Len() != 0 {
			t.Errorf("%v: exit status %d, standard output %q; want 3 and nothing", c.args, status, out.String())
		}
		if !strings.Contains(errs.String(), c.says) || !strings.Contains(errs.String(), "Hint: "+c.hint+"\n") {
			t.Errorf("%v: standard error %q", c.args, errs.String())
		}
	}
}

// A fix is offered when the engine has its command: the commands that the list of fixes marks
// as built are those that the command line runs, and the others are unknown to it.
func TestFixCommandsThatAreBuilt(t *testing.T) {
	for _, c := range config.Commands {
		var out, errs bytes.Buffer
		Main(append(append([]string{"bondstone"}, strings.Fields(c.Name)...), "--no-such-option"), &out, &errs)
		if unknown := strings.Contains(errs.String(), "unknown command"); unknown == c.Built {
			t.Errorf("%s: marked built %v, and the command line says %q", c.Name, c.Built, errs.String())
		}
	}
}

// Names and options of update come in any order.
func TestUpdateNamesInAnyOrder(t *testing.T) {
	run := func(args ...string) (int, string) {
		var out, errs bytes.Buffer
		status := Main(append([]string{"bondstone", "update"}, args...), &out, &errs)
		return status, out.String() + errs.String()
	}
	dir := t.TempDir() + "/nosuch"
	s1, o1 := run("adr", "--format", "json", "-C", dir)
	s2, o2 := run("--format", "json", "adr", "-C", dir)
	s3, o3 := run("-C", dir, "--format", "json", "adr")
	if s1 != 3 || s1 != s2 || s2 != s3 || o1 != o2 || o2 != o3 {
		t.Errorf("the same command line in three orders gave %d %q, %d %q, %d %q", s1, o1, s2, o2, s3, o3)
	}
	if !strings.Contains(o1, `"command": "update"`) {
		t.Errorf("update did not run: %q", o1)
	}
}

// gen takes --format and -C only.
func TestGenOptions(t *testing.T) {
	for _, args := range [][]string{{"gen", "--strict"}, {"gen", "--date", "2027-01-01"}, {"gen", "--base"}} {
		var out, errs bytes.Buffer
		status := Main(append([]string{"bondstone"}, args...), &out, &errs)
		if status != 3 || out.Len() != 0 {
			t.Errorf("%v: exit status %d, standard output %q; want 3 and nothing", args, status, out.String())
		}
		if !strings.HasPrefix(errs.String(), "bondstone: ") || !strings.Contains(errs.String(), "Hint: gen takes --format text|json and -C <dir>.\n") {
			t.Errorf("%v: standard error %q", args, errs.String())
		}
	}
}

// A command line of an editing command that cannot be parsed names the command and gives its
// options.
func TestEditingCommandLines(t *testing.T) {
	newHint := "new takes <type> <title>, --status <status>, --owner <name>, --set <key>=<value>..., --dry-run, --date YYYY-MM-DD, --format text|json and -C <dir>."
	statusHint := "status takes <id> <status>, --date YYYY-MM-DD, --format text|json and -C <dir>."
	supersedeHint := "supersede takes <id> <title>, --status <status>, --owner <name>, --set <key>=<value>..., --date YYYY-MM-DD, --format text|json and -C <dir>."
	waiveHint := "waive takes <rule>, --node <id>, --file <path> or --all, --until YYYY-MM-DD, --reason <text>, --date YYYY-MM-DD, --format text|json and -C <dir>."
	for _, c := range []struct {
		args []string
		hint string
	}{
		{[]string{"new", "adr"}, newHint},
		{[]string{"new", "adr", "A", "B"}, newHint},
		{[]string{"new", "adr", "A", "--nosuch"}, newHint},
		{[]string{"new", "adr", "A", "--format", "xml"}, newHint},
		{[]string{"new", "adr", "A", "--date", "2027-6-30"}, newHint},
		{[]string{"status", "ADR-001"}, statusHint},
		{[]string{"status", "ADR-001", "accepted", "more"}, statusHint},
		{[]string{"status", "ADR-001", "accepted", "--dry-run"}, statusHint},
		{[]string{"status", "ADR-001", "accepted", "--owner", "sam"}, statusHint},
		{[]string{"supersede", "ADR-001"}, supersedeHint},
		{[]string{"supersede", "ADR-001", "A", "B"}, supersedeHint},
		{[]string{"supersede", "ADR-001", "A", "--dry-run"}, supersedeHint},
		{[]string{"waive", "--all", "--until", "2027-06-30"}, waiveHint},
		{[]string{"waive", "a", "b", "--all", "--until", "2027-06-30"}, waiveHint},
		{[]string{"waive", "link.broken", "--all", "--until", "2027-6-30"}, waiveHint},
		{[]string{"waive", "link.broken", "--all"}, waiveHint},
		{[]string{"waive", "link.broken", "--all", "--until", "2027-06-30", "--set", "a=b"}, waiveHint},
	} {
		var out, errs bytes.Buffer
		status := Main(append([]string{"bondstone"}, c.args...), &out, &errs)
		if status != 3 || out.Len() != 0 {
			t.Errorf("%v: exit status %d, standard output %q; want 3 and nothing", c.args, status, out.String())
		}
		if !strings.HasPrefix(errs.String(), "bondstone "+c.args[0]+": ") || !strings.Contains(errs.String(), "Hint: "+c.hint+"\n") {
			t.Errorf("%v: standard error %q", c.args, errs.String())
		}
	}
}

// A command line of context that cannot be run: it needs files or --base, and takes its own
// options.
func TestContextCommandLines(t *testing.T) {
	needs := "Name the files at hand, or give --base to take those that the change touched since the base."
	options := "context takes <file>..., --base[=<rev>], --format text|json, --date YYYY-MM-DD and -C <dir>."
	for _, c := range []struct {
		args       []string
		says, hint string
	}{
		{[]string{"context"}, "context needs files or --base", needs},
		{[]string{"context", "--format", "json"}, "context needs files or --base", needs},
		{[]string{"context", "--base="}, `"--base" of "context" needs a value`, options},
		{[]string{"context", "a.py", "--frmat", "json"}, `"--frmat"`, options},
		{[]string{"context", "a.py", "--strict"}, `"--strict"`, options},
		{[]string{"context", "a.py", "--format", "xml"}, `"xml"`, options},
		{[]string{"context", "a.py", "--date", "2027-1-1"}, `"2027-1-1"`, options},
	} {
		var out, errs bytes.Buffer
		status := Main(append([]string{"bondstone"}, c.args...), &out, &errs)
		if status != 3 || out.Len() != 0 {
			t.Errorf("%v: exit status %d, standard output %q; want 3 and nothing", c.args, status, out.String())
		}
		if !strings.Contains(errs.String(), c.says) || !strings.Contains(errs.String(), "Hint: "+c.hint+"\n") {
			t.Errorf("%v: standard error %q", c.args, errs.String())
		}
	}
}
