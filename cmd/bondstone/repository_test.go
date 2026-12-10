package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/bondstone/bondstone/internal/cli"
)

type jsonReport struct {
	Outcome     string `json:"outcome"`
	Diagnostics []struct {
		Rule     string `json:"rule"`
		Severity string `json:"severity"`
		File     string `json:"file"`
		Line     *int   `json:"line"`
		Message  string `json:"message"`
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
			documents++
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
	r, status = runInstalled(t, scratch, "check")
	wantNothing(t, r, status)
}

// The library: no fixture of library/ fails.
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
		} `json:"fixtures"`
	}
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("the output does not parse: %v\n%s", err, out.String())
	}
	for _, d := range r.Diagnostics {
		t.Errorf("%s: %s", d.File, d.Message)
	}
	passed := 0
	for _, f := range r.Fixtures {
		switch f.Result {
		case "fail":
			t.Errorf("the fixture %s of the %s %s fails", f.Fixture, f.Component.Kind, f.Component.Name)
		case "pass":
			passed++
		}
	}
	if passed == 0 {
		t.Error("no fixture passed")
	}
	if status != 0 || r.Outcome != "ok" {
		t.Errorf("outcome %s, exit status %d; want ok, 0", r.Outcome, status)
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
