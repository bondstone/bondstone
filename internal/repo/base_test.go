package repo

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitIn runs git in a folder, with an identity of its own and no configuration of the user's,
// and gives what it printed.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-c", "commit.gpgsign=false", "-c", "core.autocrlf=false"}, args...)
	cmd := exec.Command("git", full...)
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

// newRepo makes a repository on the branch main.
func newRepo(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "symbolic-ref", "HEAD", "refs/heads/main")
	return dir
}

// commit adds an empty commit and gives its id.
func commit(t *testing.T, dir, message string) string {
	t.Helper()
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", message)
	return gitIn(t, dir, "rev-parse", "HEAD")
}

// cloned makes a repository with one commit and a clone of it, and gives both and the commit.
func cloned(t *testing.T) (origin, clone, first string) {
	t.Helper()
	tmp := t.TempDir()
	origin = newRepo(t, filepath.Join(tmp, "origin"))
	first = commit(t, origin, "first")
	gitIn(t, tmp, "clone", "-q", "origin", "clone")
	return origin, filepath.Join(tmp, "clone"), first
}

// The copy of the target branch that counts, and the commit where HEAD left it.
func TestFindBaseTakesTheTargetBranch(t *testing.T) {
	cases := []struct {
		name string
		make func(t *testing.T) (dir, ref, commit string)
	}{
		{"only a local copy", func(t *testing.T) (string, string, string) {
			dir := newRepo(t, t.TempDir())
			first := commit(t, dir, "first")
			gitIn(t, dir, "branch", "work")
			commit(t, dir, "second")
			gitIn(t, dir, "checkout", "-q", "work")
			commit(t, dir, "own")
			return dir, "main", first
		}},
		{"only a remote copy", func(t *testing.T) (string, string, string) {
			_, clone, first := cloned(t)
			gitIn(t, clone, "checkout", "-q", "-b", "work")
			gitIn(t, clone, "branch", "-q", "-D", "main")
			commit(t, clone, "own")
			return clone, "origin/main", first
		}},
		{"the local copy was left later", func(t *testing.T) (string, string, string) {
			_, clone, _ := cloned(t)
			last := commit(t, clone, "not pushed")
			gitIn(t, clone, "checkout", "-q", "-b", "work")
			return clone, "main", last
		}},
		{"the remote copy was left later", func(t *testing.T) (string, string, string) {
			origin, clone, _ := cloned(t)
			last := commit(t, origin, "second")
			gitIn(t, clone, "fetch", "-q", "origin")
			gitIn(t, clone, "checkout", "-q", "--no-track", "-b", "work", "origin/main")
			return clone, "origin/main", last
		}},
		{"neither was left later", func(t *testing.T) (string, string, string) {
			origin, clone, first := cloned(t)
			commit(t, origin, "theirs")
			gitIn(t, clone, "fetch", "-q", "origin")
			commit(t, clone, "ours")
			gitIn(t, clone, "checkout", "-q", "-b", "work", first)
			return clone, "origin/main", first
		}},
		{"the upstream that the target tracks", func(t *testing.T) (string, string, string) {
			origin, clone, _ := cloned(t)
			upstream := filepath.Join(filepath.Dir(origin), "upstream")
			gitIn(t, filepath.Dir(origin), "clone", "-q", "origin", "upstream")
			last := commit(t, upstream, "ahead")
			gitIn(t, clone, "remote", "add", "upstream", "../upstream")
			gitIn(t, clone, "fetch", "-q", "upstream")
			gitIn(t, clone, "branch", "-q", "-u", "upstream/main", "main")
			gitIn(t, clone, "checkout", "-q", "--no-track", "-b", "work", "upstream/main")
			return clone, "upstream/main", last
		}},
		{"HEAD on the target branch", func(t *testing.T) (string, string, string) {
			_, clone, first := cloned(t)
			commit(t, clone, "not pushed")
			return clone, "origin/main", first
		}},
		{"a detached HEAD", func(t *testing.T) (string, string, string) {
			_, clone, _ := cloned(t)
			last := commit(t, clone, "not pushed")
			gitIn(t, clone, "checkout", "-q", "--detach")
			return clone, "main", last
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, ref, want := c.make(t)
			got, env := FindBase(dir, "", "main", false)
			if env != nil {
				t.Fatalf("%s: %s", env.Message, env.Hint)
			}
			if got != (Base{Ref: ref, Commit: want}) {
				t.Errorf("got %s at %s, want %s at %s", got.Ref, got.Commit, ref, want)
			}
		})
	}
}

// A revision that starts with a dash names no commit; git never takes it as an option.
func TestFindBaseRefusesARevisionThatIsAnOption(t *testing.T) {
	dir := newRepo(t, t.TempDir())
	commit(t, dir, "first")
	for _, rev := range []string{"--all", "-x", ""} {
		if _, env := FindBase(dir, rev, "main", true); env == nil || !strings.HasSuffix(env.Message, "names no commit of this repository") {
			t.Errorf("%q: got %v", rev, env)
		}
	}
}

// A commit is one of the target branch when its local copy or its remote copy reaches it.
func TestCommitOfIsAncestorAndOnTarget(t *testing.T) {
	origin, clone, first := cloned(t)
	remote := commit(t, origin, "on origin")
	gitIn(t, clone, "fetch", "-q")
	local := commit(t, clone, "on the local main")
	gitIn(t, clone, "checkout", "-q", "-b", "side", first)
	side := commit(t, clone, "side")

	if id, ok := CommitOf(clone, "main"); !ok || id != local {
		t.Errorf("main: %s %v", id, ok)
	}
	if _, ok := CommitOf(clone, "nosuch"); ok {
		t.Error("nosuch names a commit")
	}
	if !IsAncestor(clone, first, local) || IsAncestor(clone, local, first) || !IsAncestor(clone, first, first) {
		t.Error("IsAncestor")
	}
	for name, c := range map[string]struct {
		commit string
		on     bool
	}{"both": {first, true}, "the local branch only": {local, true}, "origin only": {remote, true}, "neither": {side, false}} {
		if got := OnTarget(clone, "main", c.commit); got != c.on {
			t.Errorf("%s: %v, want %v", name, got, c.on)
		}
	}
	gitIn(t, clone, "branch", "-q", "-D", "main")
	if !OnTarget(clone, "main", remote) || OnTarget(clone, "main", local) {
		t.Error("without a local copy, origin counts")
	}
}

// The target branch that init writes: the branch that origin/HEAD names, else the current
// branch, else none.
func TestTargetBranch(t *testing.T) {
	cases := []struct {
		name         string
		make         func(t *testing.T) string
		branch, from string
	}{
		{"origin/HEAD names one", func(t *testing.T) string {
			dir := newRepo(t, t.TempDir())
			commit(t, dir, "first")
			gitIn(t, dir, "update-ref", "refs/remotes/origin/trunk", "HEAD")
			gitIn(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk")
			gitIn(t, dir, "checkout", "-q", "-b", "adopt")
			return dir
		}, "trunk", "origin"},
		{"a branch with a slash", func(t *testing.T) string {
			dir := newRepo(t, t.TempDir())
			commit(t, dir, "first")
			gitIn(t, dir, "update-ref", "refs/remotes/origin/release/v1", "HEAD")
			gitIn(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/release/v1")
			return dir
		}, "release/v1", "origin"},
		{"no remote", func(t *testing.T) string {
			dir := newRepo(t, t.TempDir())
			commit(t, dir, "first")
			gitIn(t, dir, "checkout", "-q", "-b", "work")
			return dir
		}, "work", "current"},
		{"no commit yet", func(t *testing.T) string { return newRepo(t, t.TempDir()) }, "main", "current"},
		{"a detached HEAD", func(t *testing.T) string {
			dir := newRepo(t, t.TempDir())
			commit(t, dir, "first")
			gitIn(t, dir, "checkout", "-q", "--detach")
			return dir
		}, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if branch, from := TargetBranch(c.make(t)); branch != c.branch || from != c.from {
				t.Errorf("got %q from %q, want %q from %q", branch, from, c.branch, c.from)
			}
		})
	}
}
