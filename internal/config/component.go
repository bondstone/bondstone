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
	PackKind    Kind = "pack"
	BridgeKind  Kind = "bridge"
	AdapterKind Kind = "adapter"
	PresetKind  Kind = "preset"
)

// folder gives the name of the folder that holds the components of a kind: packs.
func (k Kind) folder() string { return string(k) + "s" }

// The places a component can be taken from.
const (
	FromRepository = "repository"
	FromGit        = "git"
	FromLibrary    = "library"
	FromSource     = "source" // the source of a component under test
)

// Naming is one entry that names a component: in the profile, or in a preset.
type Naming struct {
	By  string // profile, or the name of a preset
	Ref semver.Ref
}

// Copy is a copy of a component that was found, taken or not.
type Copy struct {
	Source      string     // repository, git or library
	Git         *GitSource // of a copy of a git source
	Dir         string
	Manifest    string
	Version     semver.Version
	HasVersion  bool
	Description string
}

// where gives the place of a copy for messages: its folder.
func (c *Copy) where() string { return c.Dir + "/" }

// Tool is the tool whose files an adapter reads, and the versions of it that the adapter was
// tried with.
type Tool struct {
	Name   string
	Tested []semver.Range // each with its text
}

// Component is a pack, a bridge, an adapter or a preset that the profile or a preset names. A
// pack declares types; a bridge requires packs, bridges and roles and gives roles to types; an
// adapter declares types that read the files of another tool and gives them roles; a preset
// combines packs, bridges and adapters and has rules, severities and locks.
type Component struct {
	Kind        Kind
	Name        string
	Dir         string
	Manifest    string
	Source      string     // repository, git or library
	Git         *GitSource // of a component taken from a git source
	NamedBy     []Naming   // every entry that names it, in the order the layers are applied
	Copies      []*Copy    // every copy that was found
	Fingerprint string     // of a copy taken from a git source or the library
	Version     semver.Version
	HasVersion  bool
	Engine      semver.Range
	Description string

	// Unreadable is true when the manifest is missing or cannot be parsed. Such a component
	// takes part in resolution only so that nothing that follows from it is reported.
	Unreadable bool

	Tool      *Tool            // adapters only
	Types     map[string]*Type // packs and adapters
	TypeOrder []string
	Templates []string // packs only: the templates found
	Links     map[string]*Link
	LinkOrder []string
	Rules     map[string]*Rule
	Views     map[string]*View

	Requires Requires         // bridges only
	Roles    []RoleAssignment // bridges and adapters

	Extends    []semver.Ref  // presets only
	Packs      []semver.Ref  // presets only
	Bridges    []semver.Ref  // presets only
	Adapters   []semver.Ref  // presets only
	Sources    []SourceEntry // presets only
	Severities []SeverityEntry
	Locks      []LockEntry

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

var presetKeys = []string{"version", "engine", "description", "extends", "packs", "bridges", "adapters", "sources", "rules", "severities", "locks"}
var presetForbidden = []string{"types", "links", "roles", "views"}
var packKeys = []string{"version", "engine", "description", "types", "links", "rules", "views"}
var bridgeKeys = []string{"version", "engine", "description", "requires", "roles", "links", "rules", "views"}

// loadComponent reads the manifest of the copy of a component that was taken. A component
// whose manifest cannot be read is Unreadable, and reported where it is.
// bondstone: REQ-CFG-009
func (l *loader) loadComponent(kind Kind, name string, cp *Copy) *Component {
	c := &Component{
		Kind: kind, Name: name, Dir: cp.Dir, Manifest: cp.Manifest, Source: cp.Source,
		Types: map[string]*Type{}, Links: map[string]*Link{},
		Rules: map[string]*Rule{}, Views: map[string]*View{},
	}
	switch cp.Source {
	case FromLibrary:
		c.Fingerprint, _ = l.lib.Fingerprint(string(kind), name)
	case FromGit:
		c.Git = cp.Git
		c.Fingerprint, _ = cp.Git.Lib.Fingerprint(string(kind), name)
	}
	doc, st := l.doc(c.Manifest)
	if st != fileRead {
		c.Unreadable = true
		return c
	}
	if !l.manifest(c, doc) {
		c.Unreadable = true
		return c
	}
	return c
}

// presetManifest reads what only a preset has: the presets it extends, the packs and
// bridges it uses, and its severities and locks. A key that a preset does not have is
// reported.
// bondstone: REQ-CFG-031
func (l *loader) presetManifest(c *Component, m *yamlx.Map) {
	for _, k := range presetForbidden {
		if m.Has(k) {
			l.sink.Invalid(m.Key(k).Place, diag.ProblemPresetKey,
				"%s is not allowed; expected no types, links, roles or views, since a preset has none", yamlx.In(k, c.describe()))
		}
	}
	where := c.describe()
	if n := m.Get("extends"); n != nil {
		c.Extends = l.refs(n, yamlx.In("extends", where), "preset")
	}
	if n := m.Get("packs"); n != nil {
		c.Packs = l.refs(n, yamlx.In("packs", where), "pack")
	}
	if n := m.Get("bridges"); n != nil {
		c.Bridges = l.refs(n, yamlx.In("bridges", where), "bridge")
	}
	if n := m.Get("adapters"); n != nil {
		c.Adapters = l.refs(n, yamlx.In("adapters", where), "adapter")
	}
	if n := m.Get("sources"); n != nil {
		c.Sources = l.sourceEntries(n, where)
	}
	if n := m.Get("severities"); n != nil {
		c.Severities = l.severityEntries(n, yamlx.In("severities", where))
	}
	if n := m.Get("locks"); n != nil {
		c.Locks = l.lockEntries(n, yamlx.In("locks", where))
	}
}

// manifest reads the keys of a manifest: version, engine and description, which every
// manifest has, and the keys of its kind. It gives false when the manifest is no map.
// bondstone: REQ-CFG-010
func (l *loader) manifest(c *Component, doc *yamlx.Doc) bool {
	keys := packKeys
	switch c.Kind {
	case BridgeKind:
		keys = bridgeKeys
	case PresetKind:
		keys = append(append([]string(nil), presetKeys...), presetForbidden...)
	case AdapterKind:
		keys = append(append([]string(nil), adapterKeys...), adapterForbidden...)
	}
	required := []string{"version", "engine", "description"}
	if c.Kind == AdapterKind {
		required = append(required, "tool", "types")
	}
	where := c.describe()
	m, _ := l.r.Map(doc.Root, where, keys, required)
	if m == nil {
		return false
	}
	if c.Kind == PresetKind {
		l.presetManifest(c, m)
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
	if c.Kind == AdapterKind {
		l.readAdapter(c, m)
		if n := m.Get("views"); n != nil {
			c.Views = l.views(n, c, c.Name)
		}
		return true
	}
	if c.Kind == PackKind {
		if n := m.Get("types"); n != nil {
			l.readTypes(c, n)
		}
	} else if c.Kind == BridgeKind {
		if n := m.Get("requires"); n != nil {
			l.requires(c, n)
		}
		if n := m.Get("roles"); n != nil {
			var ok bool
			c.Roles, ok = l.roles(n, where)
			c.rolesBroken = !ok
		}
	}
	if n := m.Get("links"); n != nil && c.Kind != PresetKind {
		l.readLinks(c, n)
	}
	if n := m.Get("rules"); n != nil {
		c.Rules = l.rules(n, c, c.Name)
	}
	if n := m.Get("views"); n != nil && c.Kind != PresetKind {
		c.Views = l.views(n, c, c.Name)
	}
	return true
}
