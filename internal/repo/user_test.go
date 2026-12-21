package repo

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestUserName(t *testing.T) {
	// No configuration but the repository's own.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	r, env := Open(dir)
	if env != nil {
		t.Fatal(env)
	}
	if got := r.UserName(); got != "" {
		t.Errorf("without user.name: %q", got)
	}
	run("config", "user.name", "Kim Doe")
	if got := r.UserName(); got != "Kim Doe" {
		t.Errorf("UserName = %q, want Kim Doe", got)
	}
}
