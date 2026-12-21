package sources

import (
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
)

// Open gives a source at a commit as a library, read from the git objects of the commit and
// never from a checkout: the manifests of its components and the files below their folders
// templates/, below the source's path only, with names that match exactly. A file is named by
// the source's prefix and its path below the path. hasPath is false when the commit has no
// folder of that path.
// bondstone: REQ-CMP-016
func (s *Store) Open(src Source, commit string) (lib *library.Library, hasPath bool, env *diag.EnvError) {
	unreadable := func(err error) *diag.EnvError {
		return &diag.EnvError{
			Message: "the source " + src.Name() + " cannot be read: " + strings.TrimSuffix(err.Error(), "."),
			Hint:    "Delete the folder bondstone/sources of the repository's git folder and run bondstone update --restore.",
		}
	}
	at, err := repo.AtTree(s.bare(src.URL), commit, src.Path)
	if err != nil {
		return nil, false, unreadable(err)
	}
	defer at.Close()
	files, content := map[string]repo.Entry{}, map[string][]byte{}
	for path, e := range at.Files {
		rel := path
		if src.Path != "" {
			rel = strings.TrimPrefix(path, src.Path+"/")
		}
		if !ofComponent(rel, e.Symlink || e.Gitlink) {
			continue
		}
		key := src.Prefix() + rel
		if !e.Symlink && !e.Gitlink {
			b, err := at.Read(path)
			if err != nil {
				return nil, false, unreadable(err)
			}
			content[key] = b
		}
		e.Path = key
		files[key] = e
	}
	read := func(path string) ([]byte, error) { return content[path], nil }
	return library.FromFiles(src.Prefix(), files, read), src.Path == "" || len(at.Files) > 0, nil
}

// ofComponent tells whether a path of a source is a file that a component holds: its manifest or
// a file below its folder templates/, or a link or a submodule that stands for the component or
// that folder.
// bondstone: REQ-CMP-016
func ofComponent(rel string, link bool) bool {
	parts := strings.Split(rel, "/")
	if len(parts) < 2 {
		return false
	}
	kind, ok := strings.CutSuffix(parts[0], "s")
	if !ok || !slices.Contains(library.Kinds, kind) {
		return false
	}
	switch {
	case len(parts) == 2:
		return link
	case parts[2] == "templates":
		return len(parts) > 3 || link
	}
	return len(parts) == 3 && parts[2] == kind+".yaml"
}
