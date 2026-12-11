package editing

import (
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
)

// editors holds one editor for each file that a command edits, so that several edits of one
// file are made on the bytes that were read.
type editors struct {
	repo   *repo.Repo
	byPath map[string]*text.Editor
	nodes  map[string][]string // the ids changed in each file
}

func newEditors(r *repo.Repo) *editors {
	return &editors{repo: r, byPath: map[string]*text.Editor{}, nodes: map[string][]string{}}
}

// of gives the editor of a file.
func (e *editors) of(path string) (*text.Editor, *Refusal) {
	if ed := e.byPath[path]; ed != nil {
		return ed, nil
	}
	b, err := e.repo.Read(path)
	if err != nil {
		return nil, refuse("Make the file readable, then run the command again.", "%s cannot be read: %v", path, err)
	}
	ed, err := text.NewEditor(path, b)
	if err != nil {
		return nil, refuse("Save the file as UTF-8.", "%s is not UTF-8", path)
	}
	e.byPath[path] = ed
	return ed, nil
}

// changed notes that a node was changed in a file.
func (e *editors) changed(path, id string) {
	if id != "" && !slices.Contains(e.nodes[path], id) {
		e.nodes[path] = append(e.nodes[path], id)
	}
}

// files gives the files that were edited, in the order of their paths, each with the ids
// changed in it, in their order.
func (e *editors) files() []File {
	var out []File
	for path, ed := range e.byPath {
		if !ed.Changed() {
			continue
		}
		nodes := slices.Clone(e.nodes[path])
		slices.Sort(nodes)
		out = append(out, File{Path: path, Bytes: ed.Bytes(), Nodes: nodes})
	}
	slices.SortFunc(out, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return out
}
