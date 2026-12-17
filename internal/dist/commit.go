// Package dist builds the packages of bondstone: the engine's archives for each platform and the
// library's archives, from the git objects of one commit, and what publishing them needs. The
// engine does not import it.
package dist

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/bondstone/bondstone/internal/repo"
)

// source is the commit that the packages are built from.
type source struct {
	files *repo.Repo
	time  time.Time
}

// openCommit opens a commit of the repository at root. Every file is read from git's objects,
// never from the checkout, so that line endings, byte-order marks and files that git does not
// track in the working tree change nothing.
// bondstone: REQ-SET-003
func openCommit(root, commit string) (*source, error) {
	id, ok := repo.CommitOf(root, commit)
	if !ok {
		return nil, fmt.Errorf("%s names no commit of this repository", commit)
	}
	when, err := repo.CommitTime(root, id)
	if err != nil {
		return nil, err
	}
	files, env := repo.AtCommit(root, id)
	if env != nil {
		return nil, env
	}
	return &source{files: files, time: when}, nil
}

// below lists the paths of the commit below a folder, sorted.
func below(r *repo.Repo, folder string) []string {
	var out []string
	for path := range r.Files {
		if strings.HasPrefix(path, folder+"/") {
			out = append(out, path)
		}
	}
	sort.Strings(out)
	return out
}

// fileAt gives the bytes that the commit holds for a path, which must be a file.
func fileAt(r *repo.Repo, path string) ([]byte, error) {
	e, ok := r.Lookup(path)
	switch {
	case !ok:
		return nil, fmt.Errorf("the commit holds no file %s", path)
	case e.Symlink || e.Gitlink:
		return nil, fmt.Errorf("%s is a symbolic link or a submodule, and a package holds files only", path)
	}
	return r.Read(path)
}
