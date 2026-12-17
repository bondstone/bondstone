package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/bondstone/bondstone/internal/cli"
)

// block is one fenced code block of the README: its language and its lines.
type block struct {
	lang  string
	lines []string
}

// readmeBlocks gives the fenced code blocks of this repository's README.
func readmeBlocks(t *testing.T) []block {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	var out []block
	open := false
	for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		lang, fence := strings.CutPrefix(strings.TrimSpace(line), "```")
		switch {
		case fence && !open:
			out, open = append(out, block{lang: lang}), true
		case fence:
			open = false
		case open:
			out[len(out)-1].lines = append(out[len(out)-1].lines, line)
		}
	}
	if open || len(out) == 0 {
		t.Fatal("the README has no code blocks, or one that is not closed")
	}
	return out
}

// words splits a line as a shell would for the README's examples: at spaces, with text in single
// or double quotes kept together, and up to a redirection, an operator or a comment.
func words(line string) []string {
	var out []string
	var word strings.Builder
	quote, in := rune(0), false
	end := func() {
		if in {
			out = append(out, word.String())
			word.Reset()
			in = false
		}
	}
	for _, c := range line {
		switch {
		case quote != 0 && c == quote:
			quote = 0
		case quote != 0:
			word.WriteRune(c)
		case c == '\'' || c == '"':
			quote, in = c, true
		case c == ' ' || c == '\t':
			end()
		case strings.ContainsRune(";|&>", c) || c == '#' && !in:
			end()
			return out
		default:
			word.WriteRune(c)
			in = true
		}
	}
	end()
	return out
}

// bondstoneLines gives the command lines of bondstone in a line of a code block: it starts with
// bondstone, after a $ or a word of the shell that a command can follow.
func bondstoneLines(line string) []string {
	var out []string
	rest := strings.TrimSpace(line)
	for {
		for {
			before := rest
			for _, lead := range []string{"$ ", "if ", "then ", "else ", "elif ", "exec ", "! ", "&& ", "|| ", "; "} {
				rest = strings.TrimSpace(strings.TrimPrefix(rest, lead))
			}
			if rest == before {
				break
			}
		}
		if strings.HasPrefix(rest, "bondstone ") {
			out = append(out, rest)
		}
		next := -1
		for _, op := range []string{" && ", " || ", "; "} {
			if at := strings.Index(rest, op); at >= 0 && (next < 0 || at < next) {
				next = at
			}
		}
		if next < 0 {
			return out
		}
		rest = strings.TrimSpace(rest[next:])
	}
}

// The scenario The commands of the README of REQ-SET-015.
// bondstone: REQ-SET-015
func TestReadmeCommands(t *testing.T) {
	found := 0
	for _, b := range readmeBlocks(t) {
		for _, line := range b.lines {
			for _, command := range bondstoneLines(line) {
				found++
				if err := cli.ParseOnly(words(command)[1:]); err != nil {
					t.Errorf("%s: %v", command, err)
				}
			}
		}
	}
	if found < 10 {
		t.Errorf("only %d command lines of bondstone were read", found)
	}
}

// readmeRepo is a repository set up with init on an installed library and committed, on main,
// with a bare repository as its origin that holds main.
type readmeRepo struct {
	t   *testing.T
	dir string
}

func newReadmeRepo(t *testing.T) *readmeRepo {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the hooks of the README are for sh")
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh is not on PATH")
	}
	tmp := t.TempDir()
	prefix := filepath.Join(tmp, "prefix")
	if err := installEngine(prefix); err != nil {
		t.Fatal(err)
	}
	if err := installLibrary(prefix); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(prefix, "bin")+string(filepath.ListSeparator)+os.Getenv("PATH"))
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	gitconfig := "[user]\n\tname = Bondstone Test\n\temail = test@example.com\n[core]\n\tautocrlf = false\n"
	if err := os.WriteFile(filepath.Join(tmp, ".gitconfig"), []byte(gitconfig), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &readmeRepo{t: t, dir: filepath.Join(tmp, "repo")}
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	r.must("git", "init", "-q")
	r.must("git", "symbolic-ref", "HEAD", "refs/heads/main")
	r.must(filepath.Join(prefix, "bin", "bondstone"), "init", "--preset", "starter")
	r.must("git", "add", "-A")
	r.must("git", "commit", "-qm", "chore: adopt bondstone")
	r.must("git", "init", "-q", "--bare", "../origin.git")
	r.must("git", "remote", "add", "origin", "../origin.git")
	r.must("git", "push", "-q", "origin", "main")
	return r
}

// run runs a program in the repository and gives what it wrote and its exit status.
func (r *readmeRepo) run(name string, args ...string) (stdout, stderr string, status int) {
	r.t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = r.dir
	var out, errs strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errs
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case errors.As(err, &exit):
		status = exit.ExitCode()
	case err != nil:
		r.t.Fatal(err)
	}
	return out.String(), errs.String(), status
}

func (r *readmeRepo) must(name string, args ...string) string {
	r.t.Helper()
	out, errs, status := r.run(name, args...)
	if status != 0 {
		r.t.Fatalf("%s %v: status %d\n%s%s", name, args, status, out, errs)
	}
	return out
}

// decide writes a decision, with or without its section Consequences, and the views that follow
// from it.
func (r *readmeRepo) decide(withConsequences bool) {
	r.t.Helper()
	text := "---\nid: ADR-001\ntype: adr\ntitle: Keep it small\nstatus: proposed\nowner: Sam\ndate: 2026-12-01\n---\n" +
		"## Context\n\nText.\n\n## Decision\n\nText.\n\n## Alternatives\n\nText.\n"
	if withConsequences {
		text += "\n## Consequences\n\nText.\n"
	}
	dir := filepath.Join(r.dir, "docs", "adr")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ADR-001-keep-it-small.md"), []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
	r.must("bondstone", "gen")
}

// The scenario The git hooks of the README of REQ-SET-015.
// bondstone: REQ-SET-015
func TestReadmeGitHooks(t *testing.T) {
	blocks := readmeBlocks(t)
	r := newReadmeRepo(t)
	for _, hook := range []string{"pre-commit", "pre-push"} {
		text := ""
		for _, b := range blocks {
			if len(b.lines) > 0 && b.lines[0] == "# .git/hooks/"+hook {
				text = strings.Join(b.lines[1:], "\n") + "\n"
			}
		}
		if !strings.HasPrefix(text, "#!/bin/sh\n") {
			t.Fatalf("the README shows no %s hook: a code block whose first line is # .git/hooks/%s", hook, hook)
		}
		if err := os.MkdirAll(filepath.Join(r.dir, ".git", "hooks"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(r.dir, ".git", "hooks", hook), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	head := r.must("git", "rev-parse", "HEAD")

	r.decide(false)
	r.must("git", "add", "-A")
	out, errs, status := r.run("git", "commit", "-qm", "docs: decide")
	if status == 0 || r.must("git", "rev-parse", "HEAD") != head {
		t.Fatalf("a decision without Consequences was committed\n%s%s", out, errs)
	}
	if !strings.Contains(out+errs, "Consequences") {
		t.Errorf("the pre-commit hook does not name what the check reported:\n%s%s", out, errs)
	}

	r.decide(true)
	r.must("git", "add", "-A")
	out, errs, status = r.run("git", "commit", "-qm", "docs: decide")
	if status != 0 || r.must("git", "rev-parse", "HEAD") == head {
		t.Fatalf("the decision with Consequences was not committed\n%s%s", out, errs)
	}
	if !strings.Contains(out+errs, "0 errors, 0 warnings") {
		t.Errorf("the pre-commit hook does not name what the check reported:\n%s%s", out, errs)
	}
	out, errs, status = r.run("git", "push", "origin", "main")
	if status != 0 {
		t.Fatalf("the push did not succeed\n%s%s", out, errs)
	}
	if !strings.Contains(out+errs, "Compared with origin/main") || !strings.Contains(out+errs, "0 errors, 0 warnings") {
		t.Errorf("the pre-push hook does not name what the check against the base reported:\n%s%s", out, errs)
	}
}

// The scenario The stop hook of the README of REQ-SET-015.
// bondstone: REQ-SET-015
func TestReadmeStopHook(t *testing.T) {
	command := ""
	for _, b := range readmeBlocks(t) {
		var settings struct {
			Hooks struct {
				Stop []struct {
					Hooks []struct {
						Command string `json:"command"`
					} `json:"hooks"`
				} `json:"Stop"`
			} `json:"hooks"`
		}
		if b.lang != "json" || json.Unmarshal([]byte(strings.Join(b.lines, "\n")), &settings) != nil {
			continue
		}
		if s := settings.Hooks.Stop; len(s) == 1 && len(s[0].Hooks) == 1 {
			command = s[0].Hooks[0].Command
		}
	}
	if command == "" {
		t.Fatal("the README shows no agent stop hook: a json block with one command under hooks.Stop")
	}
	r := newReadmeRepo(t)
	r.must("git", "checkout", "-q", "-b", "work")

	r.decide(false)
	out, errs, status := r.run("sh", "-c", command)
	if status != 2 {
		t.Fatalf("the hook ended with status %d, want 2, which tells the agent to go on\n%s%s", status, out, errs)
	}
	if !strings.Contains(errs, "Consequences") || out != "" {
		t.Errorf("the diagnostic is not on standard error:\nstdout %q\nstderr %q", out, errs)
	}

	r.decide(true)
	if out, errs, status := r.run("sh", "-c", command); status != 0 {
		t.Errorf("once the section is written, the hook ends with status %d\n%s%s", status, out, errs)
	}
}

// The scenario The CI of the README of REQ-SET-015.
// bondstone: REQ-SET-015
func TestReadmeCI(t *testing.T) {
	type workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				Uses string            `yaml:"uses"`
				Run  string            `yaml:"run"`
				With map[string]any    `yaml:"with"`
				Env  map[string]string `yaml:"env"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	var found *workflow
	for _, b := range readmeBlocks(t) {
		var w workflow
		if b.lang == "yaml" && yaml.Unmarshal([]byte(strings.Join(b.lines, "\n")), &w) == nil && len(w.Jobs) == 1 {
			found = &w
		}
	}
	if found == nil {
		t.Fatal("the README shows no CI workflow: a yaml block with one job")
	}
	depth, restore, check, base := -1, -1, -1, ""
	var run string
	for _, job := range found.Jobs {
		for i, s := range job.Steps {
			if strings.HasPrefix(s.Uses, "actions/checkout@") && s.With["fetch-depth"] == 0 {
				depth = i
			}
			if strings.Contains(s.Run, "bondstone update --restore") {
				restore = i
			}
			if strings.Contains(s.Run, "bondstone check") {
				check, base, run = i, s.Env["BASE"], s.Run
			}
		}
	}
	if depth < 0 {
		t.Error("the workflow does not check out with fetch-depth: 0")
	}
	if restore < 0 || check < 0 || restore > check || depth > restore {
		t.Errorf("the workflow does not run bondstone update --restore between the checkout and bondstone check: steps %d, %d, %d", depth, restore, check)
	}
	// The base is the branch that the pull request goes to, and none when it comes from the target.
	const want = "${{ github.event_name == 'pull_request' && github.head_ref != 'main' && format('origin/{0}', github.base_ref) || '' }}"
	if base != want {
		t.Errorf("the base of the check is %q, want %q", base, want)
	}
	if !strings.Contains(run, `bondstone check --base="$BASE"`) || !strings.Contains(run, "bondstone check\n") {
		t.Errorf("the workflow does not check with the base when there is one and without it otherwise:\n%s", run)
	}
}
