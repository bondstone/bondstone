package documents

import (
	"path"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/text"
)

// find gives the paths of the files that are documents, sorted: Markdown files of this
// repository in a managed folder, in the place of a document type or in the place of a type of
// an adapter, except those that not-documents names. A generated file among them is left out
// when it is read.
// bondstone: REQ-DOC-002
func (c *checker) find() []string {
	places, managed := c.documentTypes(), c.managed()
	var out []string
	for file, e := range c.repo.Files {
		if !strings.HasSuffix(file, ".md") || e.Gitlink || c.repo.InOther(file) || !c.repo.Present(file) {
			continue
		}
		if c.notDocument(file) {
			continue
		}
		if inFolder(file, managed) || slices.ContainsFunc(places, func(t *config.Type) bool { return t.Path.InPlace(file) }) ||
			len(c.toolTypesAt(file)) > 0 {
			out = append(out, file)
		}
	}
	slices.Sort(out)
	return out
}

// documentTypes lists the document types of packs in use.
func (c *checker) documentTypes() []*config.Type {
	var out []*config.Type
	for _, t := range c.model.Types() {
		if t.Kind == config.DocumentType && t.Path != nil && !t.Adapted() {
			out = append(out, t)
		}
	}
	return out
}

// toolTypes lists the types of adapters in use that have a place.
func (c *checker) toolTypes() []*config.Type {
	var out []*config.Type
	for _, t := range c.model.Types() {
		if t.Adapted() && t.Path != nil {
			out = append(out, t)
		}
	}
	return out
}

// toolTypesAt lists the types of adapters whose place a path fits as a whole: the place of an
// adapter's type is its pattern alone, whether or not the file lies in a managed folder or in
// the place of a pack's type.
// bondstone: REQ-DOC-002, REQ-ADP-003
func (c *checker) toolTypesAt(path string) []*config.Type {
	var out []*config.Type
	for _, t := range c.toolTypes() {
		if _, ok := t.Path.Match(path); ok {
			out = append(out, t)
		}
	}
	return out
}

func (c *checker) notDocument(file string) bool {
	globs := c.model.Profile.NotDocuments
	for i := range globs {
		if globs[i].Match(file) {
			return true
		}
	}
	return false
}

// managed gives the folders that managed names.
func (c *checker) managed() []*config.PathGlob {
	var out []*config.PathGlob
	for _, f := range c.model.Profile.Managed {
		out = append(out, &config.PathGlob{Text: path.Clean(f.Text)})
	}
	return out
}

// inFolder tells whether a path lies in one of some folders, or below one.
// bondstone: REQ-DOC-002
func inFolder(file string, folders []*config.PathGlob) bool {
	for _, folder := range folders {
		if folder.Text == "." {
			return true
		}
		for i := 0; i < len(file); i++ {
			if file[i] == '/' && folder.Match(file[:i]) {
				return true
			}
		}
	}
	return false
}

// generated tells whether the first line of a file says that bondstone generated it.
// bondstone: REQ-DOC-002
func generated(b []byte) bool {
	_, ok := text.GeneratedView(b)
	return ok
}
