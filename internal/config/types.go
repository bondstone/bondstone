package config

import (
	"regexp"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// TypeKind says whether a type is a document type or an item type.
type TypeKind int

const (
	DocumentType TypeKind = iota
	ItemType
	UnknownType // neither path nor item-of: reported, and never the cause of another report
)

// Type is a type of a pack.
type Type struct {
	Pack        *Component
	Name        string
	Place       text.Place // the place of its name: its declaration
	Kind        TypeKind
	Description string
	IDNode      *yamlx.Node
	ID          *IDPattern
	Path        *PathPattern // document types
	ItemOf      *NameRef     // item types
	Section     string       // item types
	Heading     *HeadingPattern
	Fields      map[string]*Field
	FieldOrder  []string
	Sections    []string
	Traits      Traits
	// Reading says where the title, status and links of a tool's file are, for a type of an
	// adapter; it is nil for a type of a pack.
	Reading *Reading

	// Statuses are the statuses the type has, from its lifecycle or derived status.
	Statuses []string
	// statusesKnown is false when the type has statuses that could not be read, so that a
	// status it names is never reported as unknown.
	statusesKnown bool
	hasStatuses   bool
}

// Reading says where the files of a tool hold what bondstone reads of them. All empty means
// the type reads no title, status or links.
type Reading struct {
	TitleKey     string         // the top-level key of the frontmatter that holds the title
	TitleLevel   int            // the level of the heading that holds the title
	TitlePattern *regexp.Regexp // whose first group is the title
	TitleText    string         // the pattern as written
	StatusKey    string         // the top-level key that holds the status
	LinksInFront bool           // links are top-level keys of the frontmatter
	LinksKey     string         // links are the keys of the map under this key
}

// Adapted tells whether a type is a type of an adapter: it reads the files of another tool.
func (t *Type) Adapted() bool { return t.Reading != nil }

// describe names a type for messages.
func (t *Type) describe() string { return "the type " + t.Name }

// QualifiedName gives pack/type.
func (t *Type) QualifiedName() string { return t.Pack.Name + "/" + t.Name }

var documentTypeKeys = []string{"description", "id", "path", "fields", "sections", "traits"}
var itemTypeKeys = []string{"description", "id", "item-of", "section", "heading", "fields", "traits"}
var allTypeKeys = []string{"description", "id", "path", "item-of", "section", "heading", "fields", "sections", "traits"}

// readTypes reads the types of a pack. Item types and id patterns are read once every type
// of the pack is, since they name other types and their fields.
func (l *loader) readTypes(c *Component, n *yamlx.Node) {
	m, _ := l.r.Map(n, yamlx.In("types", c.describe()), nil, nil)
	if m == nil {
		c.typesBroken = true
		return
	}
	for _, k := range m.Keys() {
		name, _ := l.name(m.Key(k), "type")
		if name == "" {
			continue
		}
		t := l.readType(c, name, m.Key(k).Place, m.Get(k))
		c.Types[name] = t
		c.TypeOrder = append(c.TypeOrder, name)
	}
	for _, name := range c.TypeOrder {
		t := c.Types[name]
		if t.Kind == ItemType {
			l.itemOf(c, t)
		}
		l.idPattern(t)
	}
}

// readType reads one type: a description and an id pattern, and either a path, which makes
// it a document type, or item-of, section and heading, which make it an item type.
// bondstone: REQ-CFG-012
func (l *loader) readType(c *Component, name string, at text.Place, n *yamlx.Node) *Type {
	t := &Type{Pack: c, Name: name, Place: at, Fields: map[string]*Field{}, statusesKnown: true}
	where := t.describe()
	hasPath, hasItemOf := hasKey(n, "path"), hasKey(n, "item-of")
	keys, required := allTypeKeys, []string{"description", "id"}
	switch {
	case hasPath && hasItemOf:
		t.Kind = DocumentType
	case hasPath:
		t.Kind, keys = DocumentType, documentTypeKeys
	case hasItemOf:
		t.Kind, keys = ItemType, itemTypeKeys
		required = append(required, "section", "heading")
	default:
		t.Kind = UnknownType
	}
	m, _ := l.r.Map(n, where, keys, required)
	if m == nil {
		t.Kind = UnknownType
		t.statusesKnown = false
		return t
	}
	switch {
	case hasPath && hasItemOf:
		l.sink.Invalid(m.Key("item-of").Place, diag.ProblemOneOfTwo,
			"the type %s has both path and item-of; expected one of them only: path for a document type, item-of for an item type", name)
	case t.Kind == UnknownType:
		l.sink.Invalid(n.Place, diag.ProblemMissingKey,
			"the type %s has neither path nor item-of; expected path for a document type, or item-of for an item type", name)
	}
	if v := m.Get("description"); v != nil {
		t.Description, _ = l.r.NonEmptyText(v, yamlx.In("description", where))
	}
	t.IDNode = m.Get("id")
	if v := m.Get("fields"); v != nil {
		l.readFields(t, v)
	}
	if v := m.Get("traits"); v != nil {
		l.readTraits(t, v)
	}
	if v := m.Get("path"); v != nil && t.Kind == DocumentType {
		t.Path = l.pathPattern(v, yamlx.In("path", where))
	}
	if v := m.Get("sections"); v != nil {
		t.Sections = l.sections(v, yamlx.In("sections", where))
	}
	if t.Kind == ItemType {
		if v := m.Get("item-of"); v != nil {
			if s, ok := l.r.NonEmptyText(v, yamlx.In("item-of", where)); ok {
				t.ItemOf = &NameRef{Text: s, Place: v.Place}
			}
		}
		if v := m.Get("section"); v != nil {
			t.Section, _ = l.r.NonEmptyText(v, yamlx.In("section", where))
		}
		if v := m.Get("heading"); v != nil {
			t.Heading = l.heading(v, yamlx.In("heading", where))
		}
	}
	return t
}

// sections reads a list of distinct heading texts.
// bondstone: REQ-CFG-012
func (l *loader) sections(n *yamlx.Node, subject string) []string {
	items, ok := l.r.List(n, subject, "section headings")
	if !ok {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, it := range items {
		s, ok := l.r.NonEmptyText(it, "a section of "+subject)
		if !ok {
			continue
		}
		if seen[s] {
			l.sink.Invalid(it.Place, diag.ProblemDuplicate, "the section %q is listed twice in %s; expected each section once", s, subject)
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// hasKey tells whether a mapping has a key, before it is read.
func hasKey(n *yamlx.Node, key string) bool {
	if n == nil || n.Kind != yamlx.Mapping {
		return false
	}
	for _, p := range n.Pairs {
		if p.Key.Kind == yamlx.Scalar && p.Key.Text == key {
			return true
		}
	}
	return false
}

// docTypesOf lists the names of the document types of a pack, in order.
func docTypesOf(c *Component) []string {
	var out []string
	for _, name := range c.TypeOrder {
		if c.Types[name].Kind == DocumentType {
			out = append(out, name)
		}
	}
	return out
}

// fieldsOf lists the fields a type has, for messages and checks: those it declares, then
// title, status when it has a lifecycle, and owner when it is owned.
func fieldsOf(t *Type) []string {
	out := append([]string(nil), t.FieldOrder...)
	out = append(out, "title")
	if t.Traits.Lifecycle != nil {
		out = append(out, "status")
	}
	if t.Traits.Owned {
		out = append(out, "owner")
	}
	return out
}

// listOr lists names for messages, or says that there are none.
// oneOf says which of some names was expected, or that there is none of what was expected.
func oneOf(names []string, what string) string {
	if len(names) == 0 {
		return what + ", and there is none"
	}
	return "one of " + listOr(names)
}

func listOr(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}
