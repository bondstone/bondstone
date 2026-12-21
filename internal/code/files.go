package code

import (
	"sort"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/repo"
)

// Files gives the sorted paths of the code of the repository: the files of its file set that
// are no gitlink and no symbolic link, lie below no other repository, are still in the working
// tree, and match a glob of code.include and none of code.exclude. Without code.include no
// file is code.
// bondstone: REQ-TAG-001
func Files(r *repo.Repo, m *config.Model) []string {
	c := &m.Profile.Code
	if len(c.Include) == 0 {
		return nil
	}
	var paths []string
	for path, e := range r.Files {
		if e.Gitlink || e.Symlink || r.InOther(path) || !r.Present(path) {
			continue
		}
		if matchesAny(c.Include, path) && !matchesAny(c.Exclude, path) {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	return paths
}

func matchesAny(globs []config.PathGlob, path string) bool {
	for i := range globs {
		if globs[i].Match(path) {
			return true
		}
	}
	return false
}
