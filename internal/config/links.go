package config

import (
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Link is a link that a pack or a bridge declares.
type Link struct {
	Owner        *Component
	Name         string
	Place        text.Place // its declaration
	Description  string
	From, To     []*Endpoint
	Inverse      string
	InversePlace text.Place
	Min, Max     *int
}

// Endpoint is one end of a link: a type, or a role.
type Endpoint struct {
	Type  *NameRef
	Role  string
	Place text.Place
}

var linkKeys = []string{"description", "from", "to", "inverse", "min", "max"}

// readLinks reads the links of a component.
func (l *loader) readLinks(c *Component, n *yamlx.Node) {
	m, _ := l.r.Map(n, yamlx.In("links", c.describe()), nil, nil)
	if m == nil {
		c.linksBroken = true
		return
	}
	for _, k := range m.Keys() {
		name, _ := l.name(m.Key(k), "link")
		if name == "" {
			continue
		}
		c.Links[name] = l.readLink(c, name, m.Key(k).Place, m.Get(k))
		c.LinkOrder = append(c.LinkOrder, name)
	}
}

// readLink reads a link: description, from, to and inverse, and min and max, integers of 0 or
// more with min not above max.
// bondstone: REQ-CFG-019
func (l *loader) readLink(c *Component, name string, at text.Place, n *yamlx.Node) *Link {
	lk := &Link{Owner: c, Name: name, Place: at}
	where := "the link " + name + " of " + c.describe()
	m, _ := l.r.Map(n, where, linkKeys, []string{"description", "from", "to", "inverse"})
	if m == nil {
		return lk
	}
	if v := m.Get("description"); v != nil {
		lk.Description, _ = l.r.NonEmptyText(v, yamlx.In("description", where))
	}
	if v := m.Get("inverse"); v != nil {
		if s, ok := l.name(v, "inverse"); ok {
			lk.Inverse, lk.InversePlace = s, v.Place
		}
	}
	if v := m.Get("from"); v != nil {
		lk.From = l.endpoints(v, yamlx.In("from", where))
	}
	if v := m.Get("to"); v != nil {
		lk.To = l.endpoints(v, yamlx.In("to", where))
	}
	for _, k := range []string{"min", "max"} {
		v := m.Get(k)
		if v == nil {
			continue
		}
		i, ok := l.r.Int(v, yamlx.In(k, where))
		if ok && i < 0 {
			l.r.Expected(v, yamlx.In(k, where), "a decimal integer of 0 or more", true)
			ok = false
		}
		if ok {
			if k == "min" {
				lk.Min = &i
			} else {
				lk.Max = &i
			}
		}
	}
	if lk.Min != nil && lk.Max != nil && *lk.Min > *lk.Max {
		l.sink.Invalid(m.Get("min").Place, diag.ProblemMinMax, "%s is %d, above max, %d; expected min at most max",
			yamlx.In("min", where), *lk.Min, *lk.Max)
	}
	return lk
}

// endpoints reads the ends of a link: a type, {role: <role>}, or a list of these.
// bondstone: REQ-CFG-019
func (l *loader) endpoints(n *yamlx.Node, subject string) []*Endpoint {
	items := []*yamlx.Node{n}
	if n.Kind == yamlx.Sequence {
		items = n.Items
	}
	var out []*Endpoint
	for _, it := range items {
		switch it.Kind {
		case yamlx.Scalar:
			if s, ok := l.r.NonEmptyText(it, subject); ok {
				out = append(out, &Endpoint{Type: &NameRef{Text: strings.TrimSpace(s), Place: it.Place}, Place: it.Place})
			}
		case yamlx.Mapping:
			m, _ := l.r.Map(it, "an end of "+subject, []string{"role"}, []string{"role"})
			if v := m.Get("role"); v != nil {
				if role, ok := l.name(v, "role"); ok {
					out = append(out, &Endpoint{Role: role, Place: v.Place})
				}
			}
		default:
			l.r.Expected(it, subject, "a type, {role: <role>}, or a list of these", true)
		}
	}
	return out
}

// supersedableLinks checks the link of each supersedable type of a pack: a link of the same
// pack from the type to the type.
// bondstone: REQ-CFG-018
func (l *loader) supersedableLinks(c *Component) {
	for _, name := range c.TypeOrder {
		t := c.Types[name]
		s := t.Traits.Supersedable
		if s == nil || s.Link == nil || c.linksBroken {
			continue
		}
		subject := yamlx.In("link", "supersedable of "+t.describe())
		lk := c.Links[strings.TrimPrefix(s.Link.Text, c.Name+"/")]
		if lk == nil {
			l.sink.Invalid(s.Link.Place, diag.ProblemUnknownName, "%s names %q, which is no link of %s; expected a link of the pack from %s to %s",
				subject, s.Link.Text, c.describe(), t.Name, t.Name)
			continue
		}
		from, fromOK := endsAt(lk.From, t)
		to, toOK := endsAt(lk.To, t)
		if fromOK && toOK && (!from || !to) {
			l.sink.Invalid(s.Link.Place, diag.ProblemUnknownName, "%s names the link %s, which does not go from %s to %s; expected a link of the pack from %s to %s",
				subject, lk.Name, t.Name, t.Name, t.Name, t.Name)
		}
	}
}

// endsAt tells whether the ends of a link include a type; ok is false when an end could not
// be resolved, so that nothing is reported about it.
func endsAt(ends []*Endpoint, t *Type) (has, ok bool) {
	for _, e := range ends {
		if e.Type == nil {
			continue
		}
		if !e.Type.done {
			return false, false
		}
		for _, r := range e.Type.Resolved {
			if r == t {
				has = true
			}
		}
	}
	return has, true
}
