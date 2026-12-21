package repo

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWith(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	for name, content := range map[string]string{"a.md": "a\n", "b.md": "b\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r, env := Open(dir)
	if env != nil {
		t.Fatal(env)
	}
	w := r.With(map[string][]byte{"a.md": []byte("A\n"), "docs/new.md": []byte("new\n")})

	read := func(r *Repo, path, want string) {
		t.Helper()
		b, err := r.Read(path)
		if err != nil || string(b) != want {
			t.Errorf("Read(%s) = %q, %v; want %q", path, b, err, want)
		}
	}
	read(w, "a.md", "A\n")
	read(w, "b.md", "b\n")
	read(w, "docs/new.md", "new\n")
	if !w.Present("docs/new.md") {
		t.Error("a created file is not present")
	}
	if e, ok := w.Lookup("docs/new.md"); !ok || e.Tracked {
		t.Errorf("a created file is listed as %+v, %v; want untracked", e, ok)
	}
	if !w.HasDir("docs") {
		t.Error("the folder of a created file is not there")
	}

	read(r, "a.md", "a\n")
	if r.Present("docs/new.md") {
		t.Error("the repository itself has the created file")
	}
	if _, err := os.Stat(filepath.Join(dir, "docs")); !os.IsNotExist(err) {
		t.Errorf("the disk changed: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.md")); string(b) != "a\n" {
		t.Errorf("the disk changed: a.md holds %q", b)
	}
}
