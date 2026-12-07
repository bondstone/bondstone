// Package repo sees the files of a git working tree as git does.
package repo

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
)

// ConfigDir is the folder of the configuration, relative to the root.
const ConfigDir = ".bondstone"

// Entry is one path of the file set.
type Entry struct {
	Path    string // relative to the root, with /, exactly as git records it
	Symlink bool
	Tracked bool
}

// Repo is a git working tree and the files of it that bondstone may read.
type Repo struct {
	Root  string // absolute
	Files map[string]Entry
}

// Open finds the git working tree that holds dir and lists the files of its configuration.
func Open(dir string) (*Repo, *diag.EnvError) {
	root, err := toplevel(dir)
	if err != nil {
		return nil, err
	}
	r := &Repo{Root: root, Files: map[string]Entry{}}
	if err := r.list(ConfigDir); err != nil {
		return nil, err
	}
	return r, nil
}

// toplevel gives the root of the working tree that holds dir.
// bondstone: REQ-CFG-001
func toplevel(dir string) (string, *diag.EnvError) {
	if _, err := exec.LookPath("git"); err != nil {
		return "", &diag.EnvError{
			Message: "git was not found on PATH",
			Hint:    "Install git 2.25 or later, and make sure that it is on PATH.",
		}
	}
	out, err := git(dir, "rev-parse", "--show-toplevel")
	root := strings.TrimRight(string(out), "\r\n")
	if err != nil || root == "" {
		return "", &diag.EnvError{
			Message: "bondstone runs outside a git working tree",
			Hint:    "Run bondstone inside a git working tree, or name a folder in one with -C <dir>.",
		}
	}
	return filepath.FromSlash(root), nil
}

// list adds to the file set the files under a folder: those that git tracks, and those it
// does not track that the repository's own .gitignore files do not ignore. The user's
// global excludes and .git/info/exclude never count. Patterns match case exactly, even
// where git sets core.ignorecase, as it does on file systems that ignore case.
// bondstone: REQ-CFG-003
func (r *Repo) list(pathspec string) *diag.EnvError {
	tracked, err := git(r.Root, "-c", "core.ignorecase=false", "ls-files", "-z", "-s", "--", pathspec)
	if err != nil {
		return gitFailed(err)
	}
	for _, rec := range split0(tracked) {
		// <mode> SP <object> SP <stage> TAB <path>
		tab := strings.IndexByte(rec, '\t')
		if tab < 0 {
			continue
		}
		mode, path := rec[:strings.IndexByte(rec, ' ')], rec[tab+1:]
		// A path in conflict is listed once per stage; it is one path.
		r.Files[path] = Entry{Path: path, Symlink: mode == "120000", Tracked: true}
	}
	untracked, err := git(r.Root, "-c", "core.ignorecase=false", "ls-files", "-z", "-o", "--exclude-per-directory=.gitignore", "--", pathspec)
	if err != nil {
		return gitFailed(err)
	}
	for _, path := range split0(untracked) {
		if _, ok := r.Files[path]; ok {
			continue
		}
		e := Entry{Path: path}
		if fi, err := os.Lstat(r.abs(path)); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			e.Symlink = true
		}
		r.Files[path] = e
	}
	return nil
}

// Lookup gives the entry of a path, compared exactly as git records it, case included.
// bondstone: REQ-CFG-003
func (r *Repo) Lookup(path string) (Entry, bool) {
	e, ok := r.Files[path]
	return e, ok
}

// HasDir tells whether any path of the file set lies under a folder.
func (r *Repo) HasDir(dir string) bool {
	prefix := strings.TrimSuffix(dir, "/") + "/"
	for p := range r.Files {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}

// Under lists the paths of the file set under a folder, sorted.
func (r *Repo) Under(dir string) []string {
	prefix := strings.TrimSuffix(dir, "/") + "/"
	var out []string
	for p := range r.Files {
		if strings.HasPrefix(p, prefix) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// ErrSymlink is returned by Read for a path that is a symbolic link.
var ErrSymlink = errors.New("a symbolic link")

// ErrAbsent is returned by Read for a path that is not in the file set.
var ErrAbsent = errors.New("not in the repository")

// Read gives the bytes of a path of the file set. It never opens a symbolic link.
func (r *Repo) Read(path string) ([]byte, error) {
	e, ok := r.Files[path]
	if !ok {
		return nil, ErrAbsent
	}
	if e.Symlink {
		return nil, ErrSymlink
	}
	return os.ReadFile(r.abs(path))
}

func (r *Repo) abs(path string) string { return filepath.Join(r.Root, filepath.FromSlash(path)) }

func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return out, errors.New(msg)
		}
	}
	return out, err
}

func gitFailed(err error) *diag.EnvError {
	return &diag.EnvError{
		Message: "git could not list the files of the repository: " + err.Error(),
		Hint:    "Make sure that git 2.25 or later works in this repository, such as with git status.",
	}
}

func split0(b []byte) []string {
	var out []string
	for _, s := range strings.Split(string(b), "\x00") {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
