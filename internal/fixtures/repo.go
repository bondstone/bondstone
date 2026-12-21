package fixtures

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
)

// runFixture builds the repository of a fixture, checks it, against its base when it has one,
// and removes it. A check that cannot run, or views that cannot be written, are a problem of
// the fixture, reported at its head profile.
// bondstone: REQ-FXT-003
func runFixture(base string, c Component, f Fixture, lib, source *library.Library, check CheckFunc, gen GenFunc, date string) (diags, problems []diag.Diagnostic, env *diag.EnvError) {
	wrong := func(what string, env *diag.EnvError) []diag.Diagnostic {
		return []diag.Diagnostic{{
			Rule: diag.ConfigInvalid, Severity: diag.Error,
			Place:   text.FileOnly(f.Rel + "/head/.bondstone/profile.yaml"),
			Message: fmt.Sprintf(what, f.Name, env.Message),
			Hint:    env.Hint,
		}}
	}
	var unwritten *diag.EnvError
	views := func(dir string) error {
		if !f.Gen {
			return nil
		}
		if unwritten = gen(dir, lib, source, date); unwritten != nil {
			return unwritten
		}
		return nil
	}
	dir, from, cleanup, env := build(f, views)
	if unwritten != nil {
		return nil, wrong("the views of the fixture %s cannot be written: %s", unwritten), nil
	}
	if env != nil {
		return nil, nil, env
	}
	defer cleanup()
	r, env := repo.Open(dir)
	if env != nil {
		return nil, nil, env
	}
	diags, env = check(r, lib, source, date, from)
	if env != nil {
		return nil, wrong("the check of the fixture %s cannot run: %s", env), nil
	}
	return diags, nil, nil
}

// build makes the repository of a fixture, a new git repository outside the working tree, with
// settings of its own: its head, copied byte for byte and committed, after its base when it has
// one, whose commit it then gives. The folders are made writable and removed by cleanup, since
// git writes its objects read-only and Windows refuses to delete them.
// bondstone: REQ-FXT-006
func build(f Fixture, views func(dir string) error) (dir, base string, cleanup func(), env *diag.EnvError) {
	fail := func(format string, args ...any) (string, string, func(), *diag.EnvError) {
		return "", "", func() {}, &diag.EnvError{
			Message: fmt.Sprintf("the repository of the fixture %s cannot be made: %s", f.Name, fmt.Sprintf(format, args...)),
			Hint:    "Make sure that git is installed and that the temporary folder can be written.",
		}
	}
	tmp, err := os.MkdirTemp("", "bondstone-fixture-")
	if err != nil {
		return fail("%v", err)
	}
	cleanup = func() { removeAll(tmp) }
	dir = filepath.Join(tmp, "repo")
	home, empty := filepath.Join(tmp, "home"), filepath.Join(tmp, "empty")
	for _, d := range []string{home, empty} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			cleanup()
			return fail("%v", err)
		}
	}
	git := func(args ...string) (string, error) {
		full := append([]string{
			"-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false", "-c", "core.autocrlf=false",
			"-c", "core.hooksPath=" + empty,
		}, args...)
		cmd := exec.Command("git", full...)
		cmd.Dir = dir
		cmd.Env = gitEnv(home)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("git %s: %v: %s", args[0], err, strings.TrimSpace(string(out)))
		}
		return strings.TrimSpace(string(out)), nil
	}
	start := func() error {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		_, err := git("init", "--template="+empty, "-q")
		return err
	}
	if err := start(); err != nil {
		cleanup()
		return fail("%v", err)
	}
	if f.HasBase {
		base, err = commitBaseAndHead(f, dir, views, git)
	} else {
		err = commitTree(filepath.Join(f.Dir, "head"), dir, views, git, "-m", "fixture")
	}
	if err != nil {
		cleanup()
		return fail("%v", err)
	}
	return dir, base, cleanup, nil
}

// commitBaseAndHead commits the base of a fixture and then its head, so that the second commit
// holds exactly the files of the head, with the fixture's message or Change. It gives the id of
// the commit of the base, which the check compares with.
// bondstone: REQ-FXT-003
func commitBaseAndHead(f Fixture, dir string, views func(dir string) error, git func(args ...string) (string, error)) (string, error) {
	if err := commitTree(filepath.Join(f.Dir, "base"), dir, views, git, "--allow-empty", "-m", "Base"); err != nil {
		return "", err
	}
	base, err := git("rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if e.Name() != ".git" {
			if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
				return "", err
			}
		}
	}
	message := f.Message
	if strings.TrimSpace(message) == "" {
		message = "Change"
	}
	return base, commitTree(filepath.Join(f.Dir, "head"), dir, views, git, "--allow-empty", "-m", message)
}

// commitTree copies a folder byte for byte into a repository, writes the views of that state
// unless the fixture says not to, and commits what the repository holds then, so that a state
// holds its views before it is committed.
// bondstone: REQ-FXT-003
func commitTree(from, dir string, views func(dir string) error, git func(args ...string) (string, error), commit ...string) error {
	if err := copyTree(from, dir); err != nil {
		return err
	}
	if err := views(dir); err != nil {
		return err
	}
	if _, err := git("add", "-A"); err != nil {
		return err
	}
	_, err := git(append([]string{"commit", "--no-verify", "-q"}, commit...)...)
	return err
}

// gitEnv gives the environment of the git that makes a fixture's repository: none of the
// user's GIT_ variables, a home folder that holds no configuration, no system configuration,
// and an author and a committer of its own, with fixed dates.
func gitEnv(home string) []string {
	env := []string{
		"HOME=" + home, "USERPROFILE=" + home, "XDG_CONFIG_HOME=" + home, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=bondstone", "GIT_AUTHOR_EMAIL=bondstone@example.invalid",
		"GIT_COMMITTER_NAME=bondstone", "GIT_COMMITTER_EMAIL=bondstone@example.invalid",
		"GIT_AUTHOR_DATE=2000-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2000-01-01T00:00:00Z",
	}
	for _, name := range []string{"PATH", "SystemRoot", "SYSTEMROOT", "TMPDIR", "TMP", "TEMP", "LANG", "LC_ALL"} {
		if v, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+v)
		}
	}
	return env
}

// copyTree copies a folder byte for byte, a symbolic link as a link.
func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		r, _ := filepath.Rel(from, p)
		target := filepath.Join(to, r)
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o755)
		case d.Type()&fs.ModeSymlink != 0:
			link, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if fi, err := d.Info(); err == nil && fi.Mode()&0o111 != 0 {
			mode = 0o755
		}
		return os.WriteFile(target, b, mode)
	})
}

// removeAll removes a folder that git wrote, after making everything in it writable.
func removeAll(dir string) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type()&fs.ModeSymlink == 0 {
			mode := os.FileMode(0o600)
			if d.IsDir() {
				mode = 0o700
			}
			os.Chmod(p, mode)
		}
		return nil
	})
	os.RemoveAll(dir)
}
