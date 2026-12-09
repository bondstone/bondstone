package config

import (
	"regexp"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// PathPattern is where the documents of a type live: literal text, {id} and {slug}.
type PathPattern struct {
	Glob  PathGlob
	Parts []string       // literal text, "{id}" or "{slug}"
	whole *regexp.Regexp // the whole path, with {id} as a group; compiled by compile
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

// slugExpr is what {slug} stands for.
const slugExpr = `[a-z0-9]+(?:-[a-z0-9]+)*`

// InPlace tells whether a path lies in the place of the type: a folder that the folder part
// of the pattern allows, where {id} and {slug} each stand for some characters but /.
// bondstone: REQ-DOC-002
func (p *PathPattern) InPlace(path string) bool {
	dir, _ := splitDir(path)
	patternDir, _ := splitDir(p.Glob.Text)
	re := expr(patternDir, func(string) string { return "[^/]+" })
	return regexp.MustCompile(re).MatchString(dir)
}

// compile prepares Match: the whole path against the pattern, where {id} is one or more
// characters but / in a group, and {slug} a slug.
func (p *PathPattern) compile() {
	re := expr(p.Glob.Text, func(name string) string {
		if name == "id" {
			return "([^/]+)"
		}
		return slugExpr
	})
	p.whole = regexp.MustCompile(re)
}

// Match tells whether a whole path fits the pattern, and gives the text that {id} stands for.
// A pattern that holds {id} more than once matches only where each stands for the same text.
// bondstone: REQ-ADP-003, REQ-ADP-004
func (p *PathPattern) Match(path string) (id string, ok bool) {
	if p == nil {
		return "", false
	}
	if p.whole == nil {
		p.compile()
	}
	m := p.whole.FindStringSubmatch(path)
	if m == nil || len(m) < 2 {
		return "", false
	}
	return m[1], true
}

// Fits tells whether a path fits the pattern with an id filled in and any slug.
// bondstone: REQ-DOC-006
func (p *PathPattern) Fits(path, id string) bool {
	re := expr(p.Glob.Text, func(name string) string {
		if name == "id" {
			return regexp.QuoteMeta(id)
		}
		return slugExpr
	})
	return regexp.MustCompile(re).MatchString(path)
}

// IDFrom gives the id that a path names for a type, when it fits the pattern with an id of
// the type's id pattern in the place of {id}.
// bondstone: REQ-DOC-006
func (p *PathPattern) IDFrom(path string, t *Type) (string, bool) {
	if t.ID == nil {
		return "", false
	}
	re := expr(p.Glob.Text, func(name string) string {
		if name == "id" {
			return "(" + t.ID.expr(func(string) (string, bool) { return "", false }, "[^/]*?") + ")"
		}
		return slugExpr
	})
	// Groups inside the id are not capturing, so every group is one {id}.
	m := regexp.MustCompile(re).FindStringSubmatch(path)
	if m == nil || len(m) < 2 || m[1] == "" {
		return "", false
	}
	for _, id := range m[2:] {
		if id != m[1] {
			return "", false
		}
	}
	return m[1], true
}

// splitDir cuts a path at its last /.
func splitDir(path string) (dir, name string) {
	i := strings.LastIndexByte(path, '/')
	if i < 0 {
		return "", path
	}
	return path[:i], path[i+1:]
}

// expr turns a pattern, or a part of one, into a regular expression, with what each
// placeholder stands for.
func expr(pattern string, placeholder func(name string) string) string {
	parts, ph, _ := splitPlaceholders(pattern)
	var b strings.Builder
	b.WriteString("^")
	for i, part := range parts {
		if ph[i] {
			b.WriteString(placeholder(part))
		} else {
			b.WriteString(regexp.QuoteMeta(part))
		}
	}
	b.WriteString("$")
	return b.String()
}
