package config

import (
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
)

// templates checks that a pack has templates/<type>.md for each of its document types and no
// other file in templates/, and that no template starts with frontmatter.
// bondstone: REQ-CFG-026
func (l *loader) templates(c *Component) {
	dir := c.Dir + "/templates"
	if link := l.symlinkOn(dir); link != "" {
		l.reportSymlink(link)
		return
	}
	if module := l.submoduleOn(dir); module != "" {
		l.reportSubmodule(module)
		return
	}
	expected := map[string]bool{}
	for _, name := range c.TypeOrder {
		t := c.Types[name]
		if t.Kind == UnknownType {
			// A file named after it belongs to it, whatever kind it turns out to be.
			expected[dir+"/"+name+".md"] = true
			continue
		}
		if t.Kind != DocumentType {
			continue
		}
		path := dir + "/" + name + ".md"
		expected[path] = true
		src, st := l.source(path)
		switch st {
		case fileAbsent:
			l.sink.Invalid(t.Place, diag.ProblemTemplateMissing, "the template %s of the document type %s is missing", path, name)
			continue
		case fileFailed:
			continue
		}
		c.Templates = append(c.Templates, path)
		if strings.TrimRight(src.Line(1), " \t") == "---" {
			l.sink.Invalid(text.Place{File: path, Line: 1, Column: 1}, diag.ProblemFrontmatter,
				"the template starts with frontmatter; expected the body of a new document only, since a template holds no frontmatter")
		}
	}
	if c.typesBroken {
		return
	}
	for _, path := range l.under(dir) {
		if expected[path] {
			continue
		}
		if module := l.submoduleOn(path); module != "" {
			l.reportSubmodule(module)
			continue
		}
		l.sink.Invalid(text.FileOnly(path), diag.ProblemTemplateExtra,
			"%s is a template of no document type of %s; expected templates/<type>.md for each document type: %s",
			path, c.describe(), listOr(docTypesOf(c)))
	}
}

// Template gives the bytes of the template of a document type, from where its component is: the
// repository or the installed library.
func (m *Model) Template(t *Type) ([]byte, error) {
	return m.read(t.Pack.Dir + "/templates/" + t.Name + ".md")
}
