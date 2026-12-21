package repo

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// put writes a file of a repository.
func put(t *testing.T, dir, path, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The files of a commit are read as git stores them, whatever the working tree holds now.
func TestAtCommitReadsTheCommitAsStored(t *testing.T) {
	dir := newRepo(t, t.TempDir())
	const marked = "\xEF\xBB\xBFone\r\ntwo\r\n"
	put(t, dir, "docs/a.md", marked)
	put(t, dir, "docs/b.md", "b\n")
	put(t, dir, "docs/empty.md", "")
	put(t, dir, "docs/other/.bondstone/profile.yaml", "engine: ^1.0\n")
	gitIn(t, dir, "add", "-A")
	// A symbolic link and a submodule, written into the index as git records them.
	blob := gitIn(t, dir, "hash-object", "-w", "docs/b.md")
	gitIn(t, dir, "update-index", "--add", "--cacheinfo", "120000,"+blob+",docs/link.md")
	gitIn(t, dir, "commit", "-q", "-m", "files")
	first := gitIn(t, dir, "rev-parse", "HEAD")
	gitIn(t, dir, "update-index", "--add", "--cacheinfo", "160000,"+first+",docs/sub")
	gitIn(t, dir, "commit", "-q", "-m", "submodule")
	at := gitIn(t, dir, "rev-parse", "HEAD")
	gitIn(t, dir, "config", "core.autocrlf", "true")
	if err := os.Remove(filepath.Join(dir, "docs", "a.md")); err != nil {
		t.Fatal(err)
	}
	put(t, dir, "docs/new.md", "new\n")

	r, env := AtCommit(dir, at)
	if env != nil {
		t.Fatal(env.Message)
	}
	var paths []string
	for p := range r.Files {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	want := "docs/a.md docs/b.md docs/empty.md docs/link.md docs/other/.bondstone/profile.yaml docs/sub"
	if got := strings.Join(paths, " "); got != want {
		t.Errorf("files %q, want %q", got, want)
	}
	if got := strings.Join(r.Others, " "); got != "docs/other docs/sub" {
		t.Errorf("others %q", got)
	}
	for path, content := range map[string]string{"docs/a.md": marked, "docs/b.md": "b\n", "docs/empty.md": ""} {
		b, err := r.Read(path)
		if err != nil || string(b) != content {
			t.Errorf("%s: read %q, %v; want %q", path, b, err, content)
		}
	}
	if _, err := r.Read("docs/link.md"); !errors.Is(err, ErrSymlink) {
		t.Errorf("a symbolic link: %v", err)
	}
	if _, err := r.Read("docs/new.md"); !errors.Is(err, ErrAbsent) {
		t.Errorf("a file that the commit lacks: %v", err)
	}
	if !r.Present("docs/a.md") || r.Present("docs/new.md") {
		t.Error("present is not what the commit holds")
	}
	if err := r.Close(); err != nil {
		t.Errorf("close: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Errorf("close again: %v", err)
	}
}
