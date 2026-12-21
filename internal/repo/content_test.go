package repo

import (
	"os"
	"path/filepath"
	"testing"
)

// Content gives the bytes that git records: of a plain file its bytes, and of a symbolic link
// its target, in the working tree and at a commit.
func TestContent(t *testing.T) {
	dir := newRepo(t, t.TempDir())
	put(t, dir, "docs/a.md", "\xEF\xBB\xBFone\r\n")
	if err := os.Symlink(filepath.Join("docs", "a.md"), filepath.Join(dir, "link")); err != nil {
		t.Skip("this platform cannot make a symbolic link: " + err.Error())
	}
	gitIn(t, dir, "-c", "core.autocrlf=false", "-c", "core.symlinks=true", "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "files")
	head, env := Open(dir)
	if env != nil {
		t.Fatal(env.Message)
	}
	at, env := AtCommit(dir, gitIn(t, dir, "rev-parse", "HEAD"))
	if env != nil {
		t.Fatal(env.Message)
	}
	defer at.Close()
	for name, r := range map[string]*Repo{"the working tree": head, "the commit": at} {
		for path, want := range map[string]string{"docs/a.md": "\xEF\xBB\xBFone\r\n", "link": "docs/a.md"} {
			got, err := r.Content(path)
			if err != nil || string(got) != want {
				t.Errorf("%s: Content(%q) = %q, %v, want %q", name, path, got, err, want)
			}
		}
		if _, err := r.Content("absent"); err == nil {
			t.Errorf("%s: Content of an absent path gave no error", name)
		}
	}

	// Where the checkout wrote no link, the file holds the target.
	if err := os.Remove(filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	put(t, dir, "link", "docs/a.md")
	if got, err := head.Content("link"); err != nil || string(got) != "docs/a.md" {
		t.Errorf("a link written as a file: %q, %v", got, err)
	}
}
