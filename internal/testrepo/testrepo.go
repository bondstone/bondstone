// Package testrepo makes git repositories for unit tests.
package testrepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
)

// New makes a repository on the branch main that holds the files, none of them committed, and
// gives its root.
func New(t testing.TB, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	Git(t, dir, "init", "-q")
	Git(t, dir, "symbolic-ref", "HEAD", "refs/heads/main")
	Write(t, dir, files)
	return dir
}

// Write writes files into a repository.
func Write(t testing.TB, dir string, files map[string]string) {
	t.Helper()
	for path, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// Git runs git in a folder, with an identity of its own and no configuration of the user's, and
// gives what it printed.
func Git(t testing.TB, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "commit.gpgsign=false", "-c", "core.autocrlf=false"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "HOME="+dir,
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// Commit commits everything in a repository and gives the id of the commit.
func Commit(t testing.TB, dir, message string) string {
	t.Helper()
	Git(t, dir, "add", "-A")
	Git(t, dir, "commit", "-q", "--allow-empty", "-m", message)
	return Git(t, dir, "rev-parse", "HEAD")
}

// Load opens the working tree of a repository and reads its configuration, which must be valid.
func Load(t testing.TB, dir string) (*repo.Repo, *config.Model) {
	t.Helper()
	r, env := repo.Open(dir)
	if env != nil {
		t.Fatal(env)
	}
	m, diags, env := config.Load(r, &library.Library{}, nil)
	if env != nil {
		t.Fatal(env)
	}
	for _, d := range diags {
		if d.Severity == "error" {
			t.Fatalf("the configuration: %v", diags)
		}
	}
	return r, m
}

// Notes is a pack of notes: NOTE-<n> in docs/notes/, a lifecycle from open to done, and code
// tags for those that are done. Its rule signed is never known.
const Notes = `version: 1.0.0
engine: ^1.0
description: The pack notes.
types:
  note:
    description: A note.
    id: NOTE-{n}
    path: docs/notes/{id}.md
    traits:
      lifecycle:
        statuses: [open, done, gone]
        new: [open, done]
        steps: {open: [done], done: [gone]}
      code-traceable:
        needs-code: [done]
        retired: [gone]
rules:
  signed:
    description: A note is signed.
    severity: warn
    known: false
    select: {type: note}
    require: {section: Signature}
`

// NotesRepo gives the files of a repository that uses the pack Notes, with more lines of the
// profile.
func NotesRepo(profile string) map[string]string {
	return map[string]string{
		".bondstone/profile.yaml":                  "engine: ^1.0\ntarget: main\npacks: [notes@^1.0]\n" + profile,
		".bondstone/packs/notes/pack.yaml":         Notes,
		".bondstone/packs/notes/templates/note.md": "Text.\n",
	}
}

// Note gives a note with a status.
func Note(n, status string) string {
	return "---\nid: NOTE-" + n + "\ntype: note\ntitle: Note " + n + "\nstatus: " + status + "\n---\n\nText.\n"
}
