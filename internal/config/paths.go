package config

import (
	"regexp"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// PathGlob is a path or a glob of the configuration, relative to the root of the repository.
type PathGlob struct {
	Text  string
	Place text.Place
	re    *regexp.Regexp // compiled by the first Match
}

// Match tells whether a path, as git records it, fits the glob from its first character to
// its last: * stands for any characters but /, ** for any number of whole folders, ? for one
// character but /, and every other character for itself.
// bondstone: REQ-DOC-002
func (g *PathGlob) Match(path string) bool {
	if g.re == nil {
		parts := strings.Split(g.Text, "/")
		var b strings.Builder
		b.WriteString("^")
		for i, part := range parts {
			last := i == len(parts)-1
			switch {
			case part == "**" && last:
				b.WriteString(".*")
			case part == "**":
				b.WriteString("(?:[^/]*/)*")
			default:
				for _, c := range part {
					switch c {
					case '*':
						b.WriteString("[^/]*")
					case '?':
						b.WriteString("[^/]")
					default:
						b.WriteString(regexp.QuoteMeta(string(c)))
					}
				}
				if !last {
					b.WriteString("/")
				}
			}
		}
		b.WriteString("$")
		g.re = regexp.MustCompile(b.String())
	}
	return g.re.MatchString(path)
}

var driveRe = regexp.MustCompile(`^[A-Za-z]:`)

// path reads a path or glob that must stay inside the repository: relative, with / between
// folders, and without a .. part, a backslash or a drive letter.
// bondstone: REQ-CFG-025
func (l *loader) path(n *yamlx.Node, subject string) (PathGlob, bool) {
	s, ok := l.r.NonEmptyText(n, subject)
	if !ok {
		return PathGlob{}, false
	}
	leaves := strings.HasPrefix(s, "/") || driveRe.MatchString(s)
	for _, part := range strings.Split(s, "/") {
		if part == ".." {
			leaves = true
		}
	}
	switch {
	case leaves:
		l.sink.Invalid(n.Place, diag.ProblemPath,
			"%s is %q, a path that leaves the repository; expected a path relative to the root of the repository", subject, s)
		return PathGlob{}, false
	case strings.Contains(s, `\`):
		l.sink.Invalid(n.Place, diag.ProblemPath,
			"%s is %q, which separates folders by a backslash; expected folders separated by /", subject, s)
		return PathGlob{}, false
	}
	return PathGlob{Text: s, Place: n.Place}, true
}

// paths reads a list of paths or globs.
func (l *loader) paths(n *yamlx.Node, subject string) []PathGlob {
	items, ok := l.r.List(n, subject, "paths")
	if !ok {
		return nil
	}
	var out []PathGlob
	for _, it := range items {
		if p, ok := l.path(it, subject); ok {
			out = append(out, p)
		}
	}
	return out
}

// pathOrPaths reads one path or glob, or a list of them.
func (l *loader) pathOrPaths(n *yamlx.Node, subject string) []PathGlob {
	items, ok := l.r.OneOrList(n, subject, "a path")
	if !ok {
		return nil
	}
	var out []PathGlob
	for _, it := range items {
		if p, ok := l.path(it, subject); ok {
			out = append(out, p)
		}
	}
	return out
}
