package repo

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"
)

// Ignored says what the repository's own .gitignore files ignore, of files that need not exist,
// and changes nothing of the repository.
func TestIgnored(t *testing.T) {
	dir := newRepo(t, t.TempDir())
	put(t, dir, ".gitignore", "listed.md\nout/\n*.gen.md\n!kept.gen.md\n")
	put(t, dir, "sub/.gitignore", "inner.md\n")
	put(t, dir, ".git/info/exclude", "excluded.md\n")
	global := filepath.Join(t.TempDir(), "ignore")
	put(t, filepath.Dir(global), "ignore", "global.md\n")
	gitIn(t, dir, "config", "core.excludesFile", global)
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "files")
	r, env := Open(dir)
	if env != nil {
		t.Fatal(env.Message)
	}
	index, err := os.ReadFile(filepath.Join(dir, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	objects := gitIn(t, dir, "count-objects")

	got, env := r.Ignored([]string{
		"listed.md", "deep/listed.md", "out/below/view.md", "a.gen.md", "kept.gen.md",
		"sub/inner.md", "inner.md", "excluded.md", "global.md", "plain.md", "with \"quotes\".md",
	})
	if env != nil {
		t.Fatal(env.Message)
	}
	var ignored []string
	for p, yes := range got {
		if yes {
			ignored = append(ignored, p)
		}
	}
	sort.Strings(ignored)
	want := []string{"a.gen.md", "deep/listed.md", "listed.md", "out/below/view.md", "sub/inner.md"}
	if !slices.Equal(ignored, want) {
		t.Errorf("ignored = %v, want %v", ignored, want)
	}

	if after, err := os.ReadFile(filepath.Join(dir, ".git", "index")); err != nil || !bytes.Equal(index, after) {
		t.Errorf("the index of the repository changed (%v)", err)
	}
	if after := gitIn(t, dir, "count-objects"); after != objects {
		t.Errorf("the objects changed: %s, then %s", objects, after)
	}
}

// No git runs when there is nothing to ask.
func TestIgnoredNothing(t *testing.T) {
	r := &Repo{Root: filepath.Join(t.TempDir(), "no such folder")}
	if got, env := r.Ignored(nil); env != nil || len(got) != 0 {
		t.Errorf("Ignored(nil) = %v, %v", got, env)
	}
}
