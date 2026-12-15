package config

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/semver"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/version"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// ProfilePath is the path of the profile.
var ProfilePath = configPath("profile.yaml")

// Profile is the repository's own configuration.
type Profile struct {
	Doc          *yamlx.Doc
	Engine       semver.Range
	Target       string
	Extends      []semver.Ref
	ExtendsPlace text.Place // the place of the key extends
	Packs        []semver.Ref
	Bridges      []semver.Ref
	Adapters     []semver.Ref
	Sources      []SourceEntry
	PacksPlace   text.Place // the place of the key packs
	Severities   []SeverityEntry
	Waivers      []Waiver
	Managed      []PathGlob
	NotDocuments []PathGlob
	Code         Code
	// Adopted is the full id of the adoption commit, or "", and AdoptedPlace the place of its value.
	Adopted      string
	AdoptedPlace text.Place
	Roles        []RoleAssignment
	Rules        map[string]*Rule // named profile/<name>
	Views        map[string]*View // named profile/<name>
	readable     bool             // the profile could be read as a map
	rolesBroken  bool             // roles could not be read
}

// Code is what the profile says about code.
type Code struct {
	Include, Exclude []PathGlob
	Comments         []CommentEntry
}

// CommentEntry gives the comment marks of some files.
type CommentEntry struct {
	Files PathGlob
	Marks []string
}

// RoleAssignment gives a role to types.
type RoleAssignment struct {
	Role  string
	Place text.Place
	Types []*NameRef
}

// profileKeys are the keys of the profile that this engine reads.
// bondstone: REQ-CFG-006
var profileKeys = []string{"engine", "target", "extends", "packs", "bridges", "adapters", "sources", "managed", "not-documents", "code", "roles", "rules", "views", "severities", "waivers", "adopted"}

// readProfile reads the profile, its engine range first. It gives an environment error when
// that range does not accept this engine, and reads nothing else then.
func (l *loader) readProfile(doc *yamlx.Doc) *diag.EnvError {
	l.m.Profile = &Profile{Doc: doc, Rules: map[string]*Rule{}, Views: map[string]*View{}}
	if env := l.profileEngine(doc.Root); env != nil {
		return env
	}
	l.profileKeys(doc.Root)
	return nil
}

// profileEngine checks the profile's engine range first of all: a range that cannot be read
// is a configuration error, and one that does not accept this engine stops the run.
// bondstone: REQ-CFG-007
func (l *loader) profileEngine(root *yamlx.Node) *diag.EnvError {
	if root == nil || root.Kind != yamlx.Mapping {
		return nil
	}
	for _, pair := range root.Pairs {
		if pair.Key.Kind != yamlx.Scalar || pair.Key.Text != "engine" {
			continue
		}
		rg, ok := l.r.Range(pair.Value, yamlx.In("engine", "the profile"))
		if !ok {
			return nil
		}
		l.m.Profile.Engine = rg
		if !rg.Accepts(semver.MustParseVersion(version.Engine)) {
			return &diag.EnvError{
				Message: fmt.Sprintf("the profile accepts the engine versions %s, and this engine is %s", rg.Text, version.Engine),
				Hint: "Install a version of bondstone that the profile's engine range accepts, or widen engine " +
					"in .bondstone/profile.yaml if this version works for the repository.",
			}
		}
	}
	return nil
}

// profileKeys reads every key of the profile but engine.
// bondstone: REQ-CFG-006
func (l *loader) profileKeys(root *yamlx.Node) {
	p := l.m.Profile
	m, _ := l.r.Map(root, "the profile", profileKeys, []string{"engine", "target"})
	if m == nil {
		return
	}
	p.readable = true
	if n := m.Get("target"); n != nil {
		p.Target, _ = l.r.NonEmptyText(n, yamlx.In("target", "the profile"))
	}
	if n := m.Get("extends"); n != nil {
		p.ExtendsPlace = m.Key("extends").Place
		p.Extends = l.refs(n, yamlx.In("extends", "the profile"), "preset")
	}
	if n := m.Get("packs"); n != nil {
		p.PacksPlace = m.Key("packs").Place
		p.Packs = l.refs(n, yamlx.In("packs", "the profile"), "pack")
	}
	if n := m.Get("bridges"); n != nil {
		p.Bridges = l.refs(n, yamlx.In("bridges", "the profile"), "bridge")
	}
	if n := m.Get("adapters"); n != nil {
		p.Adapters = l.refs(n, yamlx.In("adapters", "the profile"), "adapter")
	}
	if n := m.Get("sources"); n != nil {
		p.Sources = l.sourceEntries(n, "the profile")
	}
	if n := m.Get("managed"); n != nil {
		p.Managed = l.paths(n, yamlx.In("managed", "the profile"))
	}
	if n := m.Get("not-documents"); n != nil {
		p.NotDocuments = l.paths(n, yamlx.In("not-documents", "the profile"))
	}
	if n := m.Get("code"); n != nil {
		l.profileCode(n)
	}
	if n := m.Get("roles"); n != nil {
		var ok bool
		p.Roles, ok = l.roles(n, "the profile")
		p.rolesBroken = !ok
	}
	if n := m.Get("rules"); n != nil {
		p.Rules = l.rules(n, nil, "profile")
	}
	if n := m.Get("views"); n != nil {
		p.Views = l.views(n, nil, "profile")
	}
	if n := m.Get("severities"); n != nil {
		p.Severities = l.severityEntries(n, yamlx.In("severities", "the profile"))
	}
	if n := m.Get("waivers"); n != nil {
		p.Waivers = l.waivers(n, p.Doc)
	}
	if n := m.Get("adopted"); n != nil {
		l.adopted(n)
	}
}

var commitID = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// adopted reads adopted, the full id of the commit at which the repository adopted bondstone.
// bondstone: REQ-CFG-006
func (l *loader) adopted(n *yamlx.Node) {
	where := yamlx.In("adopted", "the profile")
	s, ok := l.r.Text(n, where)
	if !ok {
		return
	}
	if !commitID.MatchString(s) {
		l.sink.Invalid(n.Place, diag.ProblemWrongValue,
			"%s is %q; adopted takes the full id of a commit, 40 or 64 lowercase hexadecimal digits", where, s)
		return
	}
	l.m.Profile.Adopted, l.m.Profile.AdoptedPlace = s, n.Place
}

// profileCode reads code: include, exclude, and comments, whose entries each have files and
// marks that are not empty.
// bondstone: REQ-CFG-006
func (l *loader) profileCode(n *yamlx.Node) {
	where := "code in the profile"
	m, _ := l.r.Map(n, where, []string{"include", "exclude", "comments"}, nil)
	if m == nil {
		return
	}
	c := &l.m.Profile.Code
	if v := m.Get("include"); v != nil {
		c.Include = l.paths(v, yamlx.In("include", where))
	}
	if v := m.Get("exclude"); v != nil {
		c.Exclude = l.paths(v, yamlx.In("exclude", where))
	}
	items, ok := l.r.List(m.Get("comments"), yamlx.In("comments", where), "entries with files and marks")
	if !ok {
		return
	}
	for i, it := range items {
		ew := fmt.Sprintf("entry %d of comments in the profile", i+1)
		em, _ := l.r.Map(it, ew, []string{"files", "marks"}, []string{"files", "marks"})
		if em == nil {
			continue
		}
		var e CommentEntry
		filesOK := false
		if v := em.Get("files"); v != nil {
			e.Files, filesOK = l.path(v, yamlx.In("files", ew))
		}
		marksOK := false
		if v := em.Get("marks"); v != nil {
			e.Marks, marksOK = l.marks(v, yamlx.In("marks", ew))
		}
		if filesOK && marksOK {
			c.Comments = append(c.Comments, e)
		}
	}
}

// marks reads a list of comment marks, which is not empty and holds no empty mark.
// bondstone: REQ-CFG-006
func (l *loader) marks(n *yamlx.Node, subject string) ([]string, bool) {
	items, ok := l.r.List(n, subject, "comment marks")
	if !ok {
		return nil, false
	}
	if len(items) == 0 {
		l.sink.Invalid(n.Place, diag.ProblemWrongValue, "%s is an empty list; expected at least one comment mark", subject)
		return nil, false
	}
	var out []string
	ok = true
	for _, it := range items {
		s, good := l.r.NonEmptyText(it, "a comment mark of "+subject)
		if !good {
			ok = false
			continue
		}
		out = append(out, s)
	}
	return out, ok
}

// roles reads role assignments: a map from a role to a list of types.
func (l *loader) roles(n *yamlx.Node, where string) ([]RoleAssignment, bool) {
	rw := "roles in " + where
	m, _ := l.r.Map(n, rw, nil, nil)
	if m == nil {
		return nil, false
	}
	var out []RoleAssignment
	for _, k := range m.Keys() {
		role, _ := l.name(m.Key(k), "role")
		a := RoleAssignment{Role: role, Place: m.Key(k).Place}
		if role == "" {
			continue
		}
		items, ok := l.r.List(m.Get(k), yamlx.In(k, rw), "types")
		if ok {
			for _, it := range items {
				if s, ok := l.r.NonEmptyText(it, "a type of the role "+role+" in "+where); ok {
					a.Types = append(a.Types, &NameRef{Text: strings.TrimSpace(s), Place: it.Place})
				}
			}
		}
		out = append(out, a)
	}
	return out, true
}
