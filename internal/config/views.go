package config

import (
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// View is a view of a pack, a bridge or the profile. Its keys and shape are read, the names in
// it resolved and its file compared with those of the other views; it is not written in this
// build.
type View struct {
	Owner         string
	Name          string
	Place         text.Place
	File          PathGlob
	Layout        string
	Title         string
	Reverse       bool
	Select        *Selector
	Columns       []string
	Follow        []string
	Rows          *Selector
	MatrixColumns *Selector
	Path          []string
}

// FullName gives owner/name.
func (v *View) FullName() string { return v.Owner + "/" + v.Name }

var layouts = []string{"table", "tree", "matrix"}
var commonViewKeys = []string{"file", "layout", "title", "reverse"}

// layoutKeys gives the keys of each layout, each required.
var layoutKeys = map[string][]string{
	"table":  {"select", "columns"},
	"tree":   {"select", "follow"},
	"matrix": {"rows", "columns", "path"},
}

// views reads the views of a component, or of the profile when c is nil; the profile's views
// are named profile/<name>.
// bondstone: REQ-CFG-006
func (l *loader) views(n *yamlx.Node, c *Component, owner string) map[string]*View {
	out := map[string]*View{}
	l.cur = c
	where := "the profile"
	if c != nil {
		where = c.describe()
	}
	m, _ := l.r.Map(n, yamlx.In("views", where), nil, nil)
	for _, k := range m.Keys() {
		name, _ := l.name(m.Key(k), "view")
		if name == "" {
			continue
		}
		out[name] = l.view(owner, name, m.Key(k).Place, m.Get(k))
	}
	return out
}

// view reads one view: the file it writes, a Markdown file; its layout; and only the keys
// of that layout, each that it requires present.
// bondstone: REQ-CFG-023
func (l *loader) view(owner, name string, at text.Place, n *yamlx.Node) *View {
	v := &View{Owner: owner, Name: name, Place: at}
	where := "the view " + v.FullName()
	m, _ := l.r.Map(n, where, nil, nil)
	if m == nil {
		return v
	}
	if f := m.Get("file"); f != nil {
		if g, ok := l.path(f, yamlx.In("file", where)); ok {
			if strings.HasSuffix(g.Text, ".md") {
				v.File = g
			} else {
				l.r.Expected(f, yamlx.In("file", where), "the path of a Markdown file, ending in .md", true)
			}
		}
	} else {
		l.sink.Invalid(m.Node.Place, diag.ProblemMissingKey, "missing required key \"file\" in %s; expected the path of a Markdown file", where)
	}
	layoutKnown := false
	if f := m.Get("layout"); f != nil {
		v.Layout, layoutKnown = l.oneOf(f, yamlx.In("layout", where), layouts)
	} else {
		l.sink.Invalid(m.Node.Place, diag.ProblemMissingKey, "missing required key \"layout\" in %s; expected one of %s", where, listOr(layouts))
	}
	if f := m.Get("title"); f != nil {
		v.Title, _ = l.r.Text(f, yamlx.In("title", where))
	}
	if f := m.Get("reverse"); f != nil {
		v.Reverse, _ = l.r.Bool(f, yamlx.In("reverse", where))
	}
	if !layoutKnown {
		for _, k := range m.Keys() {
			if !contains(commonViewKeys, k) && !anyLayoutHas(k) {
				l.unknownViewKey(m, k, where, nil)
			}
		}
		return v
	}
	own := layoutKeys[v.Layout]
	for _, k := range m.Keys() {
		if contains(commonViewKeys, k) || contains(own, k) {
			continue
		}
		if other := layoutOf(k); other != "" {
			l.sink.Invalid(m.Key(k).Place, diag.ProblemKeyOfLayout, "%s is a key of %s views, and %s is a %s; expected the keys of a %s: %s",
				yamlx.In(k, where), other, v.FullName(), v.Layout, v.Layout, listOr(own))
			continue
		}
		l.unknownViewKey(m, k, where, own)
	}
	for _, k := range own {
		if !m.Has(k) {
			l.sink.Invalid(m.Node.Place, diag.ProblemMissingKey, "missing required key %q in %s, a %s", k, where, v.Layout)
		}
	}
	names := func(k string, nonEmpty bool, kind useKind) []string {
		items, ok := l.r.List(m.Get(k), yamlx.In(k, where), "names")
		if ok && nonEmpty && len(items) == 0 {
			l.sink.Invalid(m.Get(k).Place, diag.ProblemWrongValue, "%s is an empty list; expected at least one link or inverse name", yamlx.In(k, where))
		}
		var out []string
		for _, it := range items {
			if s, ok := l.r.NonEmptyText(it, yamlx.In(k, where)); ok {
				out = append(out, s)
				l.use(kind, it, s, yamlx.In(k, where), nil)
			}
		}
		return out
	}
	switch v.Layout {
	case "table":
		v.Select = l.selector(m.Get("select"), yamlx.In("select", where), false)
		if m.Has("columns") {
			v.Columns = names("columns", false, useColumn)
		}
	case "tree":
		v.Select = l.selector(m.Get("select"), yamlx.In("select", where), false)
		if m.Has("follow") {
			v.Follow = names("follow", true, useLink)
		}
	case "matrix":
		v.Rows = l.selector(m.Get("rows"), yamlx.In("rows", where), false)
		v.MatrixColumns = l.selector(m.Get("columns"), yamlx.In("columns", where), false)
		if m.Has("path") {
			v.Path = names("path", true, useLink)
		}
	}
	return v
}

func (l *loader) unknownViewKey(m *yamlx.Map, k, where string, own []string) {
	allowed := append([]string(nil), commonViewKeys...)
	if own != nil {
		allowed = append(allowed, own...)
	} else {
		allowed = append(allowed, "select", "columns", "follow", "rows", "path")
	}
	l.sink.Invalid(m.Key(k).Place, diag.ProblemUnknownKey, "unknown key %q in %s; expected one of %s", k, where, listOr(allowed))
}

func anyLayoutHas(k string) bool { return layoutOf(k) != "" || k == "columns" }

// layoutOf gives the first layout that has a key.
func layoutOf(k string) string {
	for _, lay := range layouts {
		if contains(layoutKeys[lay], k) {
			return lay
		}
	}
	return ""
}
