package config

import (
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/semver"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/version"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Kind is the kind of a component.
type Kind string

const (
	PackKind   Kind = "pack"
	BridgeKind Kind = "bridge"
)

// Component is a pack or a bridge that the profile names. A pack declares types; a bridge
// requires packs, bridges and roles and gives roles to types.
type Component struct {
	Kind        Kind
	Name        string
	Dir         string
	Manifest    string
	Ref         semver.Ref // the entry of the profile that named it
	Version     semver.Version
	HasVersion  bool
	Engine      semver.Range
	Description string

	// Unreadable is true when the manifest is missing or cannot be parsed. Such a component
	// takes part in resolution only so that nothing that follows from it is reported.
	Unreadable bool

	Types     map[string]*Type // packs only
	TypeOrder []string
	Templates []string // packs only: the templates found
	Links     map[string]*Link
	LinkOrder []string
	Rules     map[string]*Rule
	Views     map[string]*View

	Requires Requires         // bridges only
	Roles    []RoleAssignment // bridges only

	// broken marks a part of the manifest that could not be read as a whole, so that a
	// name that could lie in it is never reported as unknown.
	typesBroken, linksBroken, rolesBroken bool
}

// Requires is what a bridge needs in order to be used.
type Requires struct {
	Packs   []semver.Ref
	Bridges []semver.Ref
	Roles   []RoleRef
}

// RoleRef names a role.
type RoleRef struct {
	Role  string
	Place text.Place
}

// describe names a component for messages: "the pack adr".
func (c *Component) describe() string { return "the " + string(c.Kind) + " " + c.Name }

var packKeys = []string{"version", "engine", "description", "types", "links", "rules", "views"}
var bridgeKeys = []string{"version", "engine", "description", "requires", "roles", "links", "rules", "views"}

// loadComponent finds a component that the profile names in the repository's own folders and
// reads its manifest. A component whose manifest is missing is reported at the profile's
// entry, and so is a version that the entry's range does not accept.
// bondstone: REQ-CFG-009
func (l *loader) loadComponent(kind Kind, ref semver.Ref) *Component {
	folder := "packs"
	if kind == BridgeKind {
		folder = "bridges"
	}
	c := &Component{
		Kind: kind, Name: ref.Name, Ref: ref,
		Dir:      configPath(folder, ref.Name),
		Manifest: configPath(folder, ref.Name, string(kind)+".yaml"),
		Types:    map[string]*Type{}, Links: map[string]*Link{},
		Rules: map[string]*Rule{}, Views: map[string]*View{},
	}
	doc, st := l.doc(c.Manifest)
	switch st {
	case fileAbsent:
		l.sink.Invalid(ref.Place, diag.ProblemMissingComponent,
			"the %s %s has no manifest: %s is missing", kind, ref.Name, c.Manifest)
		c.Unreadable = true
		return c
	case fileFailed:
		c.Unreadable = true
		return c
	}
	if !l.manifest(c, doc) {
		c.Unreadable = true
		return c
	}
	if c.HasVersion && !ref.Range.Accepts(c.Version) {
		l.sink.Invalid(ref.Place, diag.ProblemVersionNotAccepted,
			"the %s %s is at version %s, which %s does not accept", kind, ref.Name, c.Version, ref.Range.Text)
	}
	return c
}

// manifest reads the keys of a manifest: version, engine and description, which every
// manifest has, and the keys of its kind. It gives false when the manifest is no map.
// bondstone: REQ-CFG-010
func (l *loader) manifest(c *Component, doc *yamlx.Doc) bool {
	keys := packKeys
	if c.Kind == BridgeKind {
		keys = bridgeKeys
	}
	where := c.describe()
	m, _ := l.r.Map(doc.Root, where, keys, []string{"version", "engine", "description"})
	if m == nil {
		return false
	}
	if n := m.Get("version"); n != nil {
		c.Version, c.HasVersion = l.r.Version(n, yamlx.In("version", where))
	}
	if n := m.Get("engine"); n != nil {
		if rg, ok := l.r.Range(n, yamlx.In("engine", where)); ok {
			c.Engine = rg
			if !rg.Accepts(semver.MustParseVersion(version.Engine)) {
				l.sink.Invalid(n.Place, diag.ProblemEngine,
					"%s is %q, which does not accept this engine, version %s", yamlx.In("engine", where), rg.Text, version.Engine)
			}
		}
	}
	if n := m.Get("description"); n != nil {
		c.Description, _ = l.r.NonEmptyText(n, yamlx.In("description", where))
	}
	if c.Kind == PackKind {
		if n := m.Get("types"); n != nil {
			l.readTypes(c, n)
		}
	} else {
		if n := m.Get("requires"); n != nil {
			l.requires(c, n)
		}
		if n := m.Get("roles"); n != nil {
			var ok bool
			c.Roles, ok = l.roles(n, where)
			c.rolesBroken = !ok
		}
	}
	if n := m.Get("links"); n != nil {
		l.readLinks(c, n)
	}
	if n := m.Get("rules"); n != nil {
		c.Rules = l.rules(n, c, c.Name)
	}
	if n := m.Get("views"); n != nil {
		c.Views = l.views(n, c, c.Name)
	}
	return true
}
