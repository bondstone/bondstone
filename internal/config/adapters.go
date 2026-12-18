package config

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/semver"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// adapterKeys are the keys that an adapter has besides those of every manifest; links and rules
// are read only to say that an adapter has none.
var adapterKeys = []string{"version", "engine", "description", "tool", "types", "roles", "views"}
var adapterForbidden = []string{"links", "rules"}

// adapterTypeKeys are the keys that a type of an adapter may have, which readAdapterType reads.
var adapterTypeKeys = []string{"description", "path", "id", "title", "status", "links", "traits"}

// adapterTraits are the traits that a type of an adapter may have.
var adapterTraits = []string{"lifecycle", "derived-status", "finished", "indexed"}

// readAdapter reads what only an adapter has: the tool and the versions it was tried with, its
// types, and the roles it gives them. Its views are read with those of every component. A key
// that an adapter does not have is reported.
// bondstone: REQ-ADP-001
func (l *loader) readAdapter(c *Component, m *yamlx.Map) {
	where := c.describe()
	for _, k := range adapterForbidden {
		if m.Has(k) {
			l.sink.Invalid(m.Key(k).Place, diag.ProblemAdapterKey,
				"%s in %s is not allowed; expected no links or rules, since an adapter has none: bridges declare them on the role it gives",
				fmt.Sprintf("%q", k), where)
		}
	}
	if n := m.Get("tool"); n != nil {
		c.Tool = l.readTool(n, where)
	}
	if n := m.Get("types"); n != nil {
		l.readAdapterTypes(c, n)
	} else {
		c.typesBroken = true
	}
	if n := m.Get("roles"); n != nil {
		var ok bool
		c.Roles, ok = l.roles(n, where)
		c.rolesBroken = !ok
		l.ownRoles(c)
	}
}

// readTool reads the tool of an adapter: its name, and a list of ranges of the tool's
// versions, which is not empty.
// bondstone: REQ-ADP-001
func (l *loader) readTool(n *yamlx.Node, where string) *Tool {
	tw := yamlx.In("tool", where)
	m, _ := l.r.Map(n, tw, []string{"name", "tested"}, []string{"name", "tested"})
	if m == nil {
		return nil
	}
	t := &Tool{}
	if v := m.Get("name"); v != nil {
		t.Name, _ = l.r.NonEmptyText(v, yamlx.In("name", tw))
	}
	if v := m.Get("tested"); v != nil {
		subject := yamlx.In("tested", where)
		items, ok := l.r.List(v, subject, "ranges of the tool's versions")
		if ok && len(items) == 0 {
			l.sink.Invalid(v.Place, diag.ProblemAdapterTested,
				"%s is an empty list; expected the ranges of the tool's versions that the adapter was tried with", subject)
		}
		for _, it := range items {
			s, ok := l.r.Text(it, subject)
			if !ok {
				continue
			}
			rg, err := semver.ParseRange(s)
			if err != nil {
				l.sink.Invalid(it.Place, diag.ProblemReference,
					"the range %q of %s cannot be read: %v; expected a range such as ^1.0", s, subject, err)
				continue
			}
			t.Tested = append(t.Tested, rg)
		}
	}
	return t
}

// readAdapterTypes reads the types of an adapter, a map that is not empty.
// bondstone: REQ-ADP-001
func (l *loader) readAdapterTypes(c *Component, n *yamlx.Node) {
	subject := yamlx.In("types", c.describe())
	m, _ := l.r.Map(n, subject, nil, nil)
	if m == nil {
		c.typesBroken = true
		return
	}
	if len(n.Pairs) == 0 {
		l.sink.Invalid(n.Place, diag.ProblemAdapterTypes,
			"%s holds no type; expected at least one type of the tool's files", subject)
		return
	}
	for _, k := range m.Keys() {
		name, _ := l.name(m.Key(k), "type")
		if name == "" {
			continue
		}
		t := l.readAdapterType(c, name, m.Key(k).Place, m.Get(k))
		c.Types[name] = t
		c.TypeOrder = append(c.TypeOrder, name)
	}
	for _, name := range c.TypeOrder {
		l.adapterID(c.Types[name])
	}
}

// ownRoles drops from the roles of an adapter, with an error, each type that is not one of its
// own: an adapter gives roles only to its own types.
// bondstone: REQ-ADP-001
func (l *loader) ownRoles(c *Component) {
	if c.typesBroken {
		return
	}
	for i := range c.Roles {
		var keep []*NameRef
		for _, ref := range c.Roles[i].Types {
			name := strings.TrimPrefix(ref.Text, c.Name+"/")
			if c.Types[name] != nil {
				keep = append(keep, ref)
				continue
			}
			l.sink.Invalid(ref.Place, diag.ProblemAdapterRole,
				"%q in \"roles\" of %s is no type of the adapter; an adapter gives roles only to its own types, which are %s",
				ref.Text, c.describe(), listOr(c.TypeOrder))
		}
		c.Roles[i].Types = keep
	}
}

// readAdapterType reads one type of an adapter, with only the keys that it has: a description
// and a path, which holds {id} once, and an id pattern, a title, a status, links and traits. It
// is a document type that has no fields and no sections.
// bondstone: REQ-ADP-002
func (l *loader) readAdapterType(c *Component, name string, at text.Place, n *yamlx.Node) *Type {
	t := &Type{Pack: c, Name: name, Place: at, Fields: map[string]*Field{}, statusesKnown: true,
		Kind: DocumentType, Reading: &Reading{}}
	where := t.describe()
	m, _ := l.r.Map(n, where, nil, []string{"description", "path"})
	if m == nil {
		t.statusesKnown = false
		return t
	}
	var traits *yamlx.Node
	for _, k := range m.Keys() {
		if !slices.Contains(adapterTypeKeys, k) {
			l.sink.Invalid(m.Key(k).Place, diag.ProblemAdapterTypeKey,
				"%q of %s is not allowed; a type of an adapter has only %s", k, where, andList(adapterTypeKeys))
			continue
		}
		v := m.Get(k)
		switch k {
		case "description":
			t.Description, _ = l.r.NonEmptyText(v, yamlx.In("description", where))
		case "path":
			t.Path = l.adapterPath(t, v)
		case "id":
			t.IDNode = v
		case "title":
			l.readTitle(t, v)
		case "status":
			l.readStatusKey(t, v)
		case "links":
			l.readLinksReading(t, v)
		case "traits":
			traits = l.adapterTraitsNode(t, v)
		}
	}
	if traits != nil {
		l.readTraits(t, traits)
	}
	l.statusAndLifecycle(t, m, traits)
	return t
}

// statusAndLifecycle checks that a type of an adapter has a status and a lifecycle both, or
// neither: the lifecycle lists the statuses that the tool writes, and the status says where.
// bondstone: REQ-ADP-002
func (l *loader) statusAndLifecycle(t *Type, m *yamlx.Map, traits *yamlx.Node) {
	where := t.describe()
	at, lifecycle := lifecycleKey(traits)
	switch {
	case m.Has("status") && !lifecycle:
		l.sink.Invalid(m.Key("status").Place, diag.ProblemAdapterStatus,
			"%s has status and no lifecycle; expected traits.lifecycle with the statuses the tool writes", where)
	case lifecycle && !m.Has("status"):
		l.sink.Invalid(at, diag.ProblemAdapterLifecycle,
			"%s has a lifecycle and no status; expected status: {key: <key>}, where the tool writes the status", where)
	}
}

// lifecycleKey gives the place of the key lifecycle among traits, and whether there is one.
func lifecycleKey(traits *yamlx.Node) (text.Place, bool) {
	if traits == nil {
		return text.Place{}, false
	}
	for _, p := range traits.Pairs {
		if p.Key.Kind == yamlx.Scalar && p.Key.Text == "lifecycle" {
			return p.Key.Place, true
		}
	}
	return traits.Place, false
}

// adapterPath reads the place of a type of an adapter: a path pattern that holds {id} once.
// bondstone: REQ-ADP-002
func (l *loader) adapterPath(t *Type, n *yamlx.Node) *PathPattern {
	subject := yamlx.In("path", t.describe())
	p := l.pathPattern(n, subject)
	if p == nil {
		return nil
	}
	count := 0
	for _, part := range p.Parts {
		if part == "{id}" {
			count++
		}
	}
	if count != 1 {
		times := "never"
		if count > 1 {
			times = fmt.Sprintf("%d times", count)
		}
		l.sink.Invalid(n.Place, diag.ProblemAdapterPath,
			"%q of %s is %q, which holds {id} %s; expected the place of an adapter's type to hold {id} once, since the id of a tool's file comes from its place",
			"path", t.describe(), p.Glob.Text, times)
		return nil
	}
	p.compile()
	return p
}

// adapterID reads the id pattern of a type of an adapter, which has no fields: only {n}, {n:K}
// and {slug} are placeholders.
// bondstone: REQ-ADP-002
func (l *loader) adapterID(t *Type) {
	n := t.IDNode
	if n == nil {
		return
	}
	s, ok := l.r.NonEmptyText(n, yamlx.In("id", t.describe()))
	if !ok {
		return
	}
	if parts, ph, err := splitPlaceholders(s); err == nil {
		for i, part := range parts {
			if ph[i] && part != "n" && part != "slug" && !strings.HasPrefix(part, "n:") {
				l.sink.Invalid(n.Place, diag.ProblemAdapterID,
					"%q of %s holds {%s}, which names no required field of the type, and a type of an adapter has no fields; expected {n}, {n:K} or {slug}",
					"id", t.describe(), part)
				return
			}
		}
	}
	l.idPattern(t)
}

// readTitle reads where the title of a tool's file is: {key: <key>}, a top-level key of its
// frontmatter, or {heading: <level>, pattern: <pattern>}, the first group of the pattern in the
// first heading of that level.
// bondstone: REQ-ADP-002, REQ-CFG-024
func (l *loader) readTitle(t *Type, n *yamlx.Node) {
	where := fmt.Sprintf("%q of %s", "title", t.describe())
	m, _ := l.r.Map(n, where, nil, nil)
	if m == nil {
		return
	}
	r := t.Reading
	var bad bool
	for _, k := range m.Keys() {
		if k != "key" && k != "heading" && k != "pattern" {
			l.sink.Invalid(m.Key(k).Place, diag.ProblemAdapterTitle,
				"%q in \"title\" of %s is not allowed; expected key or heading", k, t.describe())
			bad = true
		}
	}
	if bad {
		return
	}
	switch {
	case m.Has("key") && m.Has("heading"):
		l.sink.Invalid(m.Key("heading").Place, diag.ProblemOneOfTwo,
			"%s has both key and heading; expected one of them only", where)
	case m.Has("key"):
		if m.Has("pattern") {
			l.sink.Invalid(m.Key("pattern").Place, diag.ProblemAdapterTitle,
				"%q in \"title\" of %s is not allowed; expected key or heading", "pattern", t.describe())
			return
		}
		r.TitleKey, _ = l.r.NonEmptyText(m.Get("key"), yamlx.In("key", where))
	case m.Has("heading"):
		l.readHeadingTitle(t, m, where)
	default:
		l.sink.Invalid(n.Place, diag.ProblemAdapterTitle,
			"%s is empty; expected key or heading", where)
	}
}

// readHeadingTitle reads a title that comes from a heading: its level, and the pattern whose
// first group is the title.
// bondstone: REQ-ADP-002, REQ-CFG-024
func (l *loader) readHeadingTitle(t *Type, m *yamlx.Map, where string) {
	r := t.Reading
	if !m.Has("pattern") {
		l.sink.Invalid(m.Node.Place, diag.ProblemMissingKey, "missing required key %q in %s", "pattern", where)
	}
	level, levelOK := 0, false
	if v := m.Get("heading"); v != nil {
		subject := yamlx.In("heading", where)
		if n, ok := l.r.Int(v, subject); ok {
			if n < 1 || n > 6 {
				l.sink.Invalid(v.Place, diag.ProblemAdapterLevel,
					"%s is %d; expected a level from 1 to 6", subject, n)
			} else {
				level, levelOK = n, true
			}
		}
	}
	v := m.Get("pattern")
	if v == nil {
		return
	}
	subject := yamlx.In("pattern", where)
	p, ok := l.r.NonEmptyText(v, subject)
	if !ok || !l.regex(v, p, subject) {
		return
	}
	re, err := regexp.Compile(p)
	if err != nil {
		return
	}
	if re.NumSubexp() == 0 {
		l.sink.Invalid(v.Place, diag.ProblemAdapterGroup,
			"%s is %q, which has no group; expected a group around the title, such as (.+)", subject, p)
		return
	}
	if levelOK {
		r.TitleLevel, r.TitlePattern, r.TitleText = level, re, p
	}
}

// readStatusKey reads where the status of a tool's file is: {key: <key>}.
// bondstone: REQ-ADP-002
func (l *loader) readStatusKey(t *Type, n *yamlx.Node) {
	where := yamlx.In("status", t.describe())
	m, _ := l.r.Map(n, where, []string{"key"}, []string{"key"})
	if m == nil {
		return
	}
	t.Reading.StatusKey, _ = l.r.NonEmptyText(m.Get("key"), yamlx.In("key", where))
}

// readLinksReading reads where the links of a tool's file are: frontmatter, or {key: <key>}.
// bondstone: REQ-ADP-002
func (l *loader) readLinksReading(t *Type, n *yamlx.Node) {
	where := yamlx.In("links", t.describe())
	switch {
	case n == nil || n.Kind == yamlx.Bad:
	case n.Kind == yamlx.Scalar && n.Text == "frontmatter":
		t.Reading.LinksInFront = true
	case n.Kind == yamlx.Mapping:
		m, _ := l.r.Map(n, where, []string{"key"}, []string{"key"})
		if m != nil {
			t.Reading.LinksKey, _ = l.r.NonEmptyText(m.Get("key"), yamlx.In("key", where))
		}
	default:
		found := "empty"
		switch n.Kind {
		case yamlx.Scalar:
			found = fmt.Sprintf("%q", n.Text)
		case yamlx.Sequence:
			found = "a list"
		}
		l.sink.Invalid(n.Place, diag.ProblemAdapterLinks,
			"%q of %s is %s; expected frontmatter or {key: <key>}", "links", t.describe(), found)
	}
}

// adapterTraitsNode reports the traits that a type of an adapter does not have, and the keys of
// its lifecycle but statuses, and gives the traits that are left for the reader of traits.
// bondstone: REQ-ADP-002
func (l *loader) adapterTraitsNode(t *Type, n *yamlx.Node) *yamlx.Node {
	if n == nil || n.Kind != yamlx.Mapping {
		return n
	}
	out := *n
	out.Pairs = nil
	for _, p := range n.Pairs {
		if p.Key.Kind != yamlx.Scalar {
			out.Pairs = append(out.Pairs, p)
			continue
		}
		if !contains(adapterTraits, p.Key.Text) {
			l.sink.Invalid(p.Key.Place, diag.ProblemAdapterTrait,
				"%q of %s is not allowed; a type of an adapter has only the traits lifecycle, derived-status, finished and indexed",
				p.Key.Text, t.describe())
			continue
		}
		if p.Key.Text == "lifecycle" && p.Value.Kind == yamlx.Mapping {
			lc := *p.Value
			lc.Pairs = nil
			for _, q := range p.Value.Pairs {
				if q.Key.Kind == yamlx.Scalar && q.Key.Text != "statuses" {
					l.sink.Invalid(q.Key.Place, diag.ProblemAdapterLifecycleKey,
						"%q in the lifecycle of %s is not allowed; expected statuses only, since the tool, not bondstone, moves a status",
						q.Key.Text, t.describe())
					continue
				}
				lc.Pairs = append(lc.Pairs, q)
			}
			p.Value = &lc
		}
		out.Pairs = append(out.Pairs, p)
	}
	return &out
}
