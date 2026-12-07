package config

import (
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// PathPattern is where the documents of a type live: literal text, {id} and {slug}.
type PathPattern struct {
	Glob  PathGlob
	Parts []string // literal text, "{id}" or "{slug}"
}

// pathPattern reads the path pattern of a document type: relative to the root, with /
// between folders, ending in .md, and holding no placeholders but {id} and {slug}.
// bondstone: REQ-CFG-014
func (l *loader) pathPattern(n *yamlx.Node, subject string) *PathPattern {
	g, ok := l.path(n, subject)
	if !ok {
		return nil
	}
	if !strings.HasSuffix(g.Text, ".md") {
		l.sink.Invalid(n.Place, diag.ProblemPathPattern, "%s is %q; expected a path that ends in .md", subject, g.Text)
		return nil
	}
	parts, ph, err := splitPlaceholders(g.Text)
	if err != nil {
		l.sink.Invalid(n.Place, diag.ProblemPathPattern, "%s is %q, which holds %v; expected every brace to open or close {id} or {slug}", subject, g.Text, err)
		return nil
	}
	p := &PathPattern{Glob: g}
	for i, part := range parts {
		if ph[i] {
			if part != "id" && part != "slug" {
				l.sink.Invalid(n.Place, diag.ProblemPathPattern, "%s is %q, which holds {%s}; expected no placeholders but {id} and {slug}", subject, g.Text, part)
				return nil
			}
			part = "{" + part + "}"
		}
		p.Parts = append(p.Parts, part)
	}
	return p
}
