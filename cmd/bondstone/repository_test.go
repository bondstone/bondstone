package main

import (
	"go.yaml.in/yaml/v3"

	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bondstone/bondstone/internal/cli"
	"github.com/bondstone/bondstone/internal/text"
)

type jsonReport struct {
	Outcome     string `json:"outcome"`
	Diagnostics []struct {
		Rule     string   `json:"rule"`
		Severity string   `json:"severity"`
		File     string   `json:"file"` // empty when it is null: on the change as a whole
		Line     *int     `json:"line"`
		Message  string   `json:"message"`
		Files    []string `json:"files"`
	} `json:"diagnostics"`
	Checked struct {
		Documents int `json:"documents"`
	} `json:"checked"`
}

// checkThisRepository runs a command as JSON at the root of this repository.
func checkThisRepository(t *testing.T, command ...string) (jsonReport, int) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return runInstalled(t, root, command...)
}

// runInstalled runs a command as JSON in a folder, with the library of this repository
// installed beside the engine as users have it: the engine is started as <tmp>/bin/bondstone,
// and finds the library at <tmp>/share/bondstone/library.
func runInstalled(t *testing.T, dir string, command ...string) (jsonReport, int) {
	t.Helper()
	prefix := t.TempDir()
	if err := installLibrary(prefix); err != nil {
		t.Fatal(err)
	}
	return runAt(t, prefix, dir, command...)
}

// runAt runs a command as JSON in a folder with the engine of a prefix.
func runAt(t *testing.T, prefix, dir string, command ...string) (jsonReport, int) {
	t.Helper()
	var out bytes.Buffer
	args := append([]string{filepath.Join(prefix, "bin", "bondstone")}, command...)
	status := cli.Main(append(args, "--format", "json", "-C", dir), &out, io.Discard)
	var r jsonReport
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("the output does not parse: %v\n%s", err, out.String())
	}
	return r, status
}

// The rules of this repository: nothing is reported in any file that declares a rule.
func TestRulesOfThisRepository(t *testing.T) {
	r, _ := checkThisRepository(t, "profile", "check")
	for _, d := range r.Diagnostics {
		if declaresRules(t, d.File) {
			t.Errorf("%s: %s %s: %s", d.File, d.Severity, d.Rule, d.Message)
		}
	}
}

// This repository: its configuration has no error and no warning.
func TestThisRepository(t *testing.T) {
	r, status := checkThisRepository(t, "profile", "check")
	wantNothing(t, r, status)
}

// This repository: its documents and its code tags have no error and no warning, and each
// folder of specs/ that holds a spec.md is read as a feature, a document of its own, on top of
// the documents of docs/ that the profile does not list under not-documents.
// bondstone: REQ-ADP-009
func TestDocumentsOfThisRepository(t *testing.T) {
	r, status := checkThisRepository(t, "check")
	wantNothing(t, r, status)

	root := filepath.Join("..", "..")
	features := 0
	entries, err := os.ReadDir(filepath.Join(root, "specs"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if _, err := os.Stat(filepath.Join(root, "specs", e.Name(), "spec.md")); err == nil {
			features++
		}
	}
	documents := 0
	err = filepath.WalkDir(filepath.Join(root, "docs"), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if !d.IsDir() && filepath.Ext(rel) == ".md" && rel != "docs/design.md" && rel != "docs/format.md" {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if _, generated := text.GeneratedView(b); !generated {
				documents++
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if features == 0 {
		t.Fatal("specs/ holds no feature")
	}
	if r.Checked.Documents != documents+features {
		t.Errorf("checked %d documents; want %d of docs/ and %d features of specs/", r.Checked.Documents, documents, features)
	}
}

// This repository and its example: the pins of each hold for the library installed from the
// sources in library/, so that a change to a component of the library fails this test until
// both repositories are pinned again with bondstone update.
func TestPinsOfThisRepository(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	r, status := runInstalled(t, root, "update", "--restore")
	wantNothing(t, r, status)

	// Inside this repository example/ is no repository, so it is copied and given a git of its own.
	scratch := filepath.Join(t.TempDir(), "example")
	if err := copyTree(filepath.Join(root, "example"), scratch); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}} {
		cmd := exec.Command("git", append([]string{"-C", scratch}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	r, status = runInstalled(t, scratch, "update", "--restore")
	wantNothing(t, r, status)
	// Its documents and code tags are checked as well, with the rules: no error and no warning,
	// so that its waiver of a rule of a bridge drops a violation and is not reported as unused.
	// The date is given, before that waiver expires, so that the test does not fail once it has.
	r, status = runInstalled(t, scratch, "check", "--date", "2027-01-01")
	wantNothing(t, r, status)
}

// The scenario This repository of REQ-VEW-013: on a git worktree of this repository at HEAD,
// check reports nothing about a view, and gen writes and deletes nothing.
// bondstone: REQ-VEW-013
func TestViewsOfThisRepository(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	wt := filepath.Join(t.TempDir(), "wt")
	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	git(root, "worktree", "add", "--detach", wt, "HEAD")
	t.Cleanup(func() { git(root, "worktree", "remove", "--force", wt) })
	prefix := t.TempDir()
	if err := installLibraryFrom(filepath.Join(wt, "library"), prefix); err != nil {
		t.Fatal(err)
	}

	r, _ := runAt(t, prefix, wt, "check")
	for _, d := range r.Diagnostics {
		if strings.HasPrefix(d.Rule, "view.") {
			t.Errorf("%s: %s %s: %s", d.File, d.Severity, d.Rule, d.Message)
		}
	}

	var out bytes.Buffer
	status := cli.Main([]string{filepath.Join(prefix, "bin", "bondstone"), "gen", "--format", "json", "-C", wt}, &out, io.Discard)
	var gen struct {
		Changes []struct{ Action, File string } `json:"changes"`
	}
	if err := json.Unmarshal(out.Bytes(), &gen); err != nil {
		t.Fatalf("the output does not parse: %v\n%s", err, out.String())
	}
	if status != 0 || gen.Changes == nil || len(gen.Changes) != 0 {
		t.Errorf("gen: exit status %d, changes %v; want 0 and none", status, gen.Changes)
	}
	if changed := git(wt, "status", "--porcelain"); changed != "" {
		t.Errorf("gen changed the working tree:\n%s", changed)
	}
}

// The scenario This repository of REQ-RUL-028, and acceptance 7 of section 17 of
// docs/design.md: a copy of this repository at HEAD, a git worktree, so that work in progress of
// the working tree cannot fail it, passes a check against HEAD; with a line of its Go source
// edited and no change record created or edited, starter-cli/change-recorded fails it.
func TestChangeOfThisRepository(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	wt := filepath.Join(t.TempDir(), "wt")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("worktree", "add", "--detach", wt, "HEAD")
	t.Cleanup(func() { git("worktree", "remove", "--force", wt) })
	// The library of the copy itself, so that its pins hold whatever the working tree holds.
	prefix := t.TempDir()
	if err := installLibraryFrom(filepath.Join(wt, "library"), prefix); err != nil {
		t.Fatal(err)
	}

	r, status := runAt(t, prefix, wt, "check", "--base=HEAD")
	wantNothing(t, r, status)

	const edited = "internal/cli/check.go"
	file := filepath.Join(wt, filepath.FromSlash(edited))
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	// A line outside every tagged region, so that no spec and no reference is asked to change.
	changed := bytes.Replace(b, []byte(`const checkName = "check"`), []byte(`const checkName = "check" // edited`), 1)
	if bytes.Equal(changed, b) {
		t.Fatalf("%s no longer holds the line that this test edits", edited)
	}
	if err := os.WriteFile(file, changed, 0o644); err != nil {
		t.Fatal(err)
	}

	r, status = runAt(t, prefix, wt, "check", "--base=HEAD")
	if len(r.Diagnostics) != 1 {
		t.Fatalf("diagnostics: %+v; want one", r.Diagnostics)
	}
	d := r.Diagnostics[0]
	if d.Rule != "starter-cli/change-recorded" || d.Severity != "error" || d.File != "" || !slices.Equal(d.Files, []string{edited}) {
		t.Errorf("got %s %s in %q with the files %q; want the error starter-cli/change-recorded on the change, with %s",
			d.Severity, d.Rule, d.File, d.Files, edited)
	}
	if status != 1 {
		t.Errorf("exit status %d, want 1", status)
	}
}

// The library: every fixture of library/ passes and none is skipped, among them those whose commit
// message holds a trailer that exempts: exempted of the bridge bug-capability and of the presets
// starter and starter-cli.
// bondstone: REQ-FXT-008
func TestFixturesOfTheLibrary(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	command := []string{"pack", "test"}
	for _, kind := range []string{"packs", "bridges", "adapters", "presets"} {
		entries, err := os.ReadDir(filepath.Join(root, "library", kind))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.IsDir() {
				command = append(command, "library/"+kind+"/"+e.Name())
			}
		}
	}
	prefix := t.TempDir()
	if err := installLibrary(prefix); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	args := append([]string{filepath.Join(prefix, "bin", "bondstone")}, command...)
	status := cli.Main(append(args, "--format", "json", "-C", root), &out, io.Discard)
	var r struct {
		Outcome     string `json:"outcome"`
		Diagnostics []struct {
			File, Message string
		} `json:"diagnostics"`
		Fixtures []struct {
			Component struct{ Kind, Name string }
			Fixture   string
			Result    string
			Reason    *string
		} `json:"fixtures"`
	}
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("the output does not parse: %v\n%s", err, out.String())
	}
	for _, d := range r.Diagnostics {
		t.Errorf("%s: %s", d.File, d.Message)
	}
	passed := map[string]bool{}
	for _, f := range r.Fixtures {
		if f.Result != "pass" {
			t.Errorf("the fixture %s of the %s %s does not pass: %s", f.Fixture, f.Component.Kind, f.Component.Name, f.Result)
			continue
		}
		passed[f.Component.Name+" "+f.Fixture] = true
	}
	for _, name := range []string{"bug-capability exempted", "starter exempted", "starter-cli exempted"} {
		if !passed[name] {
			t.Errorf("the fixture %s did not pass", name)
		}
	}
	if status != 0 || r.Outcome != "ok" {
		t.Errorf("exit status %d, outcome %q; want 0 and ok", status, r.Outcome)
	}
}

// Fast, and acceptance 20: on a generated repository of 1,000 documents and 10,000 code files
// with the full profile of starter-cli, a check takes less than 2 seconds, and a check against
// a base with 100 files changed less than 5, measured over the whole run of the command, the
// fastest of three runs of each.
// bondstone: REQ-HIS-013
func TestCheckWithinSeconds(t *testing.T) {
	tmp := t.TempDir()
	prefix := filepath.Join(tmp, "prefix")
	if err := installEngine(prefix); err != nil {
		t.Fatal(err)
	}
	if err := installLibrary(prefix); err != nil {
		t.Fatal(err)
	}
	g := generated{t: t, dir: filepath.Join(tmp, "repo")}
	g.base()
	run := func(name string, args ...string) (string, int) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = g.dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "HOME="+tmp,
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com")
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		err := cmd.Run()
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			t.Fatalf("%s %v: %v", name, args, err)
		}
		return out.String(), cmd.ProcessState.ExitCode()
	}
	must := func(name string, args ...string) {
		t.Helper()
		if out, status := run(name, args...); status != 0 {
			t.Fatalf("%s %v: status %d\n%s", name, args, status, out)
		}
	}
	engine := filepath.Join(prefix, "bin", "bondstone"+exeSuffix())
	must("git", "init", "-q")
	must("git", "symbolic-ref", "HEAD", "refs/heads/main")
	must(engine, "update")
	// No automatic repacking, which would run on while the checks are timed.
	must("git", "config", "gc.auto", "0")
	must(engine, "gen")
	must("git", "add", "-A")
	must("git", "commit", "-q", "-m", "base")
	must("git", "checkout", "-q", "-b", "work")
	g.change()
	must(engine, "gen")
	must("git", "add", "-A")
	must("git", "commit", "-q", "-m", "change", "-m", "Spec-Impact: none (a new function that does nothing)")
	// The views that the change makes stale are written again, besides its 100 files.
	changed, _ := run("git", "diff", "--name-only", "main")
	files := 0
	for _, f := range strings.Fields(changed) {
		b, err := os.ReadFile(filepath.Join(g.dir, f))
		if _, generated := text.GeneratedView(b); err != nil || !generated {
			files++
		}
	}
	if files != 100 {
		t.Fatalf("the branch changes %d files besides views, want 100", files)
	}

	// Each command runs three times and its fastest run counts, so that a run that the machine
	// itself slows down, such as the first read of the files just written, does not.
	for _, c := range []struct {
		args  []string
		limit time.Duration
	}{
		{[]string{"check"}, 2 * time.Second},
		{[]string{"check", "--base=main"}, 5 * time.Second},
	} {
		command := strings.Join(c.args, " ")
		var took []time.Duration
		for range 3 {
			start := time.Now()
			out, status := run(engine, c.args...)
			took = append(took, time.Since(start).Round(time.Millisecond))
			// The repository is valid, so that the time is that of a check that runs to its
			// end: the 1,000 documents of main, and the change record that the branch adds.
			if status != 0 || !strings.Contains(out, "Checked 1001 documents and 500 items.") {
				lines := strings.SplitAfterN(out, "\n", 21)
				t.Fatalf("bondstone %s: exit status %d\n%s", command, status, strings.Join(lines[:min(len(lines), 20)], ""))
			}
		}
		fastest := slices.Min(took)
		t.Logf("bondstone %s: %s, the fastest of %v", command, fastest, took)
		if fastest >= c.limit {
			t.Errorf("bondstone %s took at least %s in three runs, %v, want less than %s", command, fastest, took, c.limit)
		}
	}
}

// copyTree copies the files of a folder.
func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		return copyFile(p, filepath.Join(to, rel), 0o644)
	})
}

// wantNothing fails on any diagnostic, and on an outcome other than ok.
func wantNothing(t *testing.T, r jsonReport, status int) {
	t.Helper()
	for _, d := range r.Diagnostics {
		t.Errorf("%s: %s %s: %s", d.File, d.Severity, d.Rule, d.Message)
	}
	if status != 0 || r.Outcome != "ok" {
		t.Errorf("outcome %s, exit status %d; want ok, 0", r.Outcome, status)
	}
}

// declaresRules tells whether a file of the configuration has rules.
func declaresRules(t *testing.T, file string) bool {
	t.Helper()
	b, err := readRepoFile(file)
	if err != nil {
		return true // a file that cannot be read may hold rules
	}
	return bytes.Contains(b, []byte("\nrules:"))
}

func readRepoFile(file string) ([]byte, error) {
	return os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(file)))
}

// The scenario Only the adapter names Spec Kit of REQ-ADP-010, which is also the last sentence of
// acceptance 11, Any tool: no manifest or template of another component of the library, and no
// code of the engine but its tests, names the tool, so that another one needs an adapter of its
// own and nothing else.
// bondstone: REQ-ADP-010
func TestOnlyTheAdapterNamesSpecKit(t *testing.T) {
	root := filepath.Join("..", "..")
	var files []string
	components, err := filepath.Glob(filepath.Join(root, "library", "*", "*"))
	if err != nil || len(components) == 0 {
		t.Fatal("no components in library/", err)
	}
	for _, dir := range components {
		if dir == filepath.Join(root, "library", "adapters", "speckit") {
			continue
		}
		manifests, _ := filepath.Glob(filepath.Join(dir, "*.yaml"))
		files = append(files, manifests...)
		filepath.WalkDir(filepath.Join(dir, "templates"), func(path string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				files = append(files, path)
			}
			return nil
		})
	}
	manifests := len(files)
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if manifests == 0 || len(files) == manifests {
		t.Fatalf("%d files of the library and %d of the engine were found", manifests, len(files)-manifests)
	}
	for _, path := range files {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ToLower(string(b))
		for _, name := range []string{"spec kit", "speckit", "spec-kit"} {
			if strings.Contains(text, name) {
				t.Errorf("%s names %s", path, name)
			}
		}
	}
}

// The scenario The library of REQ-FXT-010: every pack, bridge, preset and adapter of this
// repository's library has a fixture that expects no error and no warning, and every rule of a
// pack, a bridge or a preset is expected by a fixture of its own component, a diff rule by one
// with a base.
// bondstone: REQ-FXT-010
func TestEveryRuleHasAFixture(t *testing.T) {
	components := 0
	rules := 0
	for _, kind := range []string{"pack", "bridge", "preset", "adapter"} {
		dirs, err := filepath.Glob(filepath.Join("..", "..", "library", kind+"s", "*"))
		if err != nil || len(dirs) == 0 {
			t.Fatalf("no %ss in library/: %v", kind, err)
		}
		for _, dir := range dirs {
			components++
			name := filepath.Base(dir)
			var manifest struct {
				Rules map[string]struct {
					Kind string `yaml:"kind"`
				} `yaml:"rules"`
			}
			readYAML(t, filepath.Join(dir, kind+".yaml"), &manifest)
			fixtures, err := filepath.Glob(filepath.Join(dir, "fixtures", "*", "fixture.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			passes := false
			expected := map[string]bool{}
			withBase := map[string]bool{}
			for _, path := range fixtures {
				var fixture struct {
					Expect []struct {
						Rule     string `yaml:"rule"`
						Severity string `yaml:"severity"`
					} `yaml:"expect"`
				}
				readYAML(t, path, &fixture)
				_, err := os.Stat(filepath.Join(filepath.Dir(path), "base"))
				clean := true
				for _, e := range fixture.Expect {
					if e.Severity == "info" {
						continue
					}
					clean = false
					expected[e.Rule] = true
					if err == nil {
						withBase[e.Rule] = true
					}
				}
				passes = passes || clean
			}
			if !passes {
				t.Errorf("the %s %s has no fixture that expects no error and no warning", kind, name)
			}
			if kind == "adapter" {
				continue
			}
			for short, rule := range manifest.Rules {
				rules++
				full := name + "/" + short
				switch {
				case !expected[full]:
					t.Errorf("no fixture of the %s %s expects a violation of %s", kind, name, full)
				case rule.Kind == "diff" && !withBase[full]:
					t.Errorf("no fixture of the %s %s with a base/ expects a violation of the diff rule %s", kind, name, full)
				}
			}
		}
	}
	if components == 0 || rules == 0 {
		t.Fatalf("%d components and %d rules were read", components, rules)
	}
}

// readYAML reads a YAML file of this repository into what it points at.
func readYAML(t *testing.T, path string, into any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(b, into); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}
