package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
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
}

// checkThisRepository runs profile check as JSON at the root of this repository.
func checkThisRepository(t *testing.T) (jsonReport, int) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	status := cli.Main([]string{"bondstone", "profile", "check", "--format", "json", "-C", root}, &out, io.Discard)
	var r jsonReport
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("the output does not parse: %v\n%s", err, out.String())
	}
	return r, status
}

// The rules of this repository: nothing is reported in any file that declares a rule.
func TestRulesOfThisRepository(t *testing.T) {
	r, _ := checkThisRepository(t)
	for _, d := range r.Diagnostics {
		if declaresRules(t, d.File) {
			t.Errorf("%s: %s %s: %s", d.File, d.Severity, d.Rule, d.Message)
		}
	}
}

// This repository: its configuration has no error and no warning.
func TestThisRepository(t *testing.T) {
	r, status := checkThisRepository(t)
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
