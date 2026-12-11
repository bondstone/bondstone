// Package repo sees the files of a git working tree, or of one of its commits, as git does.
package repo

import (
	"bytes"
	"errors"
	"io/fs"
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
	Gitlink bool // a submodule; nothing below it is listed
	Tracked bool
	Object  string // the id of its blob, only at a commit
}

// Repo is a git working tree, or a commit of it, and the files that bondstone may read there.
type Repo struct {
	Root   string // absolute
	Files  map[string]Entry
	Others []string // folders that are another repository, sorted

	objects *catFile          // reads the files of a commit; nil for the working tree
	overlay map[string][]byte // the bytes of With; nil for a repository as it is
}

// With gives a copy of the repository as it would be with files that hold these bytes: Read and
// Present give them, and the file set lists a path that it does not hold as an untracked file.
// The repository itself, and the disk, stay as they are.
func (r *Repo) With(files map[string][]byte) *Repo {
	c := &Repo{Root: r.Root, Others: r.Others, objects: r.objects,
		Files: make(map[string]Entry, len(r.Files)+len(files)), overlay: map[string][]byte{}}
	for path, e := range r.Files {
		c.Files[path] = e
	}
	for path, b := range r.overlay {
		c.overlay[path] = b
	}
	for path, b := range files {
		c.overlay[path] = b
		if _, ok := c.Files[path]; !ok {
			c.Files[path] = Entry{Path: path}
		}
	}
	return c
}

// Open finds the git working tree that holds dir and lists its files.
func Open(dir string) (*Repo, *diag.EnvError) {
	root, err := toplevel(dir)
	if err != nil {
		return nil, err
	}
	r := &Repo{Root: root, Files: map[string]Entry{}}
	if err := r.list(); err != nil {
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

// list adds to the file set the files of the working tree: those that git tracks, and those it
// does not track that the repository's own .gitignore files do not ignore. The user's
// global excludes and .git/info/exclude never count. Patterns match case exactly, even
// where git sets core.ignorecase, as it does on file systems that ignore case.
// bondstone: REQ-CFG-003
func (r *Repo) list() *diag.EnvError {
	tracked, err := git(r.Root, "-c", "core.ignorecase=false", "ls-files", "-z", "-s")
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
		r.Files[path] = Entry{Path: path, Symlink: mode == "120000", Gitlink: mode == "160000", Tracked: true}
	}
	untracked, err := git(r.Root, "-c", "core.ignorecase=false", "ls-files", "-z", "-o", "--exclude-per-directory=.gitignore")
	if err != nil {
		return gitFailed(err)
	}
	var nested []string
	for _, path := range split0(untracked) {
		// git lists a repository that it does not track as its folder only.
		if dir, ok := strings.CutSuffix(path, "/"); ok {
			nested = append(nested, dir)
			continue
		}
		if _, ok := r.Files[path]; ok {
			continue
		}
		e := Entry{Path: path}
		if fi, err := os.Lstat(r.abs(path)); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			e.Symlink = true
		}
		r.Files[path] = e
	}
	r.findOthers(nested)
	return nil
}

// findOthers notes the folders that are another repository: submodules, repositories that
// git does not track, and folders below the root with a profile of their own.
// bondstone: REQ-DOC-002
func (r *Repo) findOthers(nested []string) {
	others := map[string]bool{}
	for _, dir := range nested {
		others[dir] = true
	}
	for path, e := range r.Files {
		if e.Gitlink {
			others[path] = true
		}
		if dir, ok := strings.CutSuffix(path, "/"+ConfigDir+"/profile.yaml"); ok {
			others[dir] = true
		}
	}
	for dir := range others {
		r.Others = append(r.Others, dir)
	}
	sort.Strings(r.Others)
}

// InOther tells whether a path lies below a folder that is another repository.
// bondstone: REQ-DOC-002
func (r *Repo) InOther(path string) bool {
	for _, dir := range r.Others {
		if strings.HasPrefix(path, dir+"/") {
			return true
		}
	}
	return false
}

// Present tells whether a path is in the file set and, in the working tree, still there: git
// lists a tracked file that was deleted there until the deletion is staged.
func (r *Repo) Present(path string) bool {
	if _, ok := r.Files[path]; !ok {
		return false
	}
	if _, ok := r.overlay[path]; ok || r.objects != nil {
		return true
	}
	_, err := os.Lstat(r.abs(path))
	return !errors.Is(err, fs.ErrNotExist)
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
	if b, ok := r.overlay[path]; ok {
		return b, nil
	}
	if r.objects != nil {
		return r.objects.read(e.Object)
	}
	return os.ReadFile(r.abs(path))
}

// InWorkingTree tells whether the files are those of the working tree, rather than of a commit.
func (r *Repo) InWorkingTree() bool { return r.objects == nil }

// Close ends what reading a commit started; for the working tree it does nothing.
func (r *Repo) Close() error {
	if r.objects == nil {
		return nil
	}
	return r.objects.close()
}

func (r *Repo) abs(path string) string { return filepath.Join(r.Root, filepath.FromSlash(path)) }

// git runs a git command in dir. A replace ref of the clone never changes what it reads, so that
// the same commit gives the same result on every machine.
func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"--no-replace-objects", "-C", dir}, args...)...)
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
