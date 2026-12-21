package library_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
)

func TestFromFiles(t *testing.T) {
	const prefix = "<file:///x/team.git@v1>/bondstone/"
	content := map[string]string{
		"packs/notes/pack.yaml":         "version: 1.0.0\n",
		"packs/notes/templates/note.md": "text\n",
	}
	files := map[string]repo.Entry{}
	for rel := range content {
		files[prefix+rel] = repo.Entry{Path: prefix + rel}
	}
	files[prefix+"packs/linked"] = repo.Entry{Path: prefix + "packs/linked", Symlink: true}
	files[prefix+"packs/sub"] = repo.Entry{Path: prefix + "packs/sub", Gitlink: true}
	read := func(path string) ([]byte, error) { return []byte(content[path[len(prefix):]]), nil }
	l := library.FromFiles(prefix, files, read)

	if want := []string{"linked", "notes", "sub"}; !slices.Equal(l.Components["pack"], want) {
		t.Errorf("components %v, want %v", l.Components["pack"], want)
	}
	if !l.Installed() || !l.Has("pack", "notes") || l.Has("pack", "Notes") || !l.Has("pack", "linked") || !l.Has("pack", "sub") {
		t.Error("the library does not hold what the listing gives")
	}
	if b, err := l.Read(prefix + "packs/notes/pack.yaml"); err != nil || string(b) != "version: 1.0.0\n" {
		t.Errorf("%q %v", b, err)
	}
	if _, err := l.Read(prefix + "packs/sub"); !errors.Is(err, library.ErrSubmodule) {
		t.Errorf("a submodule gives %v", err)
	}
	if _, err := l.Read(prefix + "packs/linked"); !errors.Is(err, library.ErrSymlink) {
		t.Errorf("a symbolic link gives %v", err)
	}
	// The same files read from a folder give the same fingerprint.
	dir := t.TempDir()
	for rel, text := range content {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a, ok := l.Fingerprint("pack", "notes")
	b, ok2 := library.Open(dir, nil).Fingerprint("pack", "notes")
	if !ok || !ok2 || a != b {
		t.Errorf("fingerprints %s %v and %s %v", a, ok, b, ok2)
	}
}
