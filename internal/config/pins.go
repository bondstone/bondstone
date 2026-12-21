package config

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/sources"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// PinsPath is the path of the file of pins.
var PinsPath = configPath("pins.yaml")

var fingerprintRe = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

var pinKeys = []string{"kind", "name", "version", "source", "fingerprint"}
var gitPinKeys = []string{"kind", "name", "version", "source", "git", "ref", "path", "fingerprint"}
var sourcePinKeys = []string{"git", "ref", "path", "commit"}

// readPins reads .bondstone/pins.yaml as it reads the rest of the configuration: only pins, a
// list of the pins of components, and sources, a list of the pins of git sources, or both. A
// file that does not parse is reported with a hint of its own. Without the file there are no
// pins.
// bondstone: REQ-CMP-005
func (l *loader) readPins() {
	src, st := l.source(PinsPath)
	if st != fileRead {
		return
	}
	scratch := &diag.Sink{}
	doc, ok := yamlx.Parse(src, scratch)
	if !ok {
		for _, d := range scratch.Diagnostics() {
			d.Hint = diag.HintFor(diag.ProblemPinsUnreadable)
			l.sink.Add(d)
		}
		return
	}
	l.sink.Merge(scratch)
	before := l.sink.Errors()
	at := text.FileOnly(PinsPath)
	if doc.Root != nil && doc.Root.Place.HasLine() {
		at = doc.Root.Place
	}
	if doc.Root == nil || doc.Root.Kind != yamlx.Mapping {
		l.sink.Invalid(at, diag.ProblemPinsUnreadable, "the file of pins cannot be read as pins; expected a map with pins")
		return
	}
	m, _ := l.r.Map(doc.Root, "the file of pins", []string{"pins", "sources"}, nil)
	if !m.Has("pins") && !m.Has("sources") {
		l.sink.Invalid(at, diag.ProblemMissingKey, "the file of pins has neither pins nor sources; expected one of them or both")
	}
	// The sources are read first, since each pin of a component from git names one of them.
	// A source whose entry has a problem is reported there, and nothing that follows from it.
	pinned, broken := map[string]bool{}, map[string]bool{}
	if n := m.Get("sources"); n != nil {
		items, ok := l.r.List(n, yamlx.In("sources", "the file of pins"), "entries of sources")
		if ok {
			for i, it := range items {
				p, ok := l.readSourcePin(it, doc, i+1)
				switch {
				case !ok:
					broken[p.ID()] = true
				case pinned[p.ID()]:
					l.sink.Invalid(p.Place, diag.ProblemPinsUnreadable, "the file of pins holds the source %s twice; expected each source once", p.Name())
				default:
					pinned[p.ID()] = true
					l.m.SourcePins = append(l.m.SourcePins, p)
				}
			}
		}
	}
	if n := m.Get("pins"); n != nil {
		items, ok := l.r.List(n, yamlx.In("pins", "the file of pins"), "entries of pins")
		if ok {
			seen := map[string]bool{}
			for i, it := range items {
				p, ok := l.readPin(it, doc, i+1)
				if !ok {
					continue
				}
				k := p.Kind + " " + p.Name
				id := p.URL + "\x00" + p.Ref + "\x00" + p.Path
				switch {
				case seen[k]:
					l.sink.Invalid(p.Place, diag.ProblemPinEntry, "the file of pins holds the %s %s twice; expected each pin once", p.Kind, p.Name)
				case p.Source == pins.Git && !pinned[id] && !broken[id]:
					l.sink.Invalid(p.Place, diag.ProblemPinsUnreadable, "the %s %s is pinned from %s, which no entry of sources pins", p.Kind, p.Name, p.From())
				default:
					seen[k] = true
					l.m.Pins = append(l.m.Pins, p)
				}
			}
		}
	}
	l.m.PinsRead = l.sink.Errors() == before
}

// pinValue reads a value of an entry of the file of pins that is text and not empty.
func (l *loader) pinValue(m *yamlx.Map, key, where string) (string, *yamlx.Node, bool) {
	n := m.Get(key)
	if n == nil {
		return "", nil, false
	}
	s, ok := l.r.NonEmptyText(n, yamlx.In(key, where))
	return s, n, ok
}

// pinnedSource reads the git, ref and path of an entry of the file of pins, with the values that
// a source may have, and a URL without user info.
// bondstone: REQ-CMP-005
func (l *loader) pinnedSource(m *yamlx.Map, where string) (url, ref, path string) {
	if s, n, ok := l.pinValue(m, "git", where); ok {
		url = s
		clean, problem := sources.CheckURL(s)
		switch {
		case clean != s:
			// Said without the URL, so that its user info is not repeated.
			url = clean
			l.sink.Invalid(n.Place, diag.ProblemPinsUnreadable, "pins hold no user name or password in a URL")
		case problem != "":
			l.sink.Invalid(n.Place, diag.ProblemPinsUnreadable, "%s", problem)
		}
	}
	if s, n, ok := l.pinValue(m, "ref", where); ok {
		ref = s
		if problem := sources.CheckRef(s); problem != "" {
			l.sink.Invalid(n.Place, diag.ProblemPinsUnreadable, "%s", problem)
		}
	}
	if s, n, ok := l.pinValue(m, "path", where); ok {
		path = s
		if problem := sources.CheckPath(s); problem != "" {
			l.sink.Invalid(n.Place, diag.ProblemPinsUnreadable, "%s", problem)
		}
	}
	return url, ref, path
}

// readSourcePin reads the pin of one git source, each value checked.
// bondstone: REQ-CMP-005
func (l *loader) readSourcePin(it *yamlx.Node, doc *yamlx.Doc, i int) (pins.SourcePin, bool) {
	where := fmt.Sprintf("entry %d of sources", i)
	before := l.sink.Errors()
	m, _ := l.r.Map(it, where, sourcePinKeys, []string{"git", "ref", "commit"})
	if m == nil {
		return pins.SourcePin{}, false
	}
	p := pins.SourcePin{Place: entryPlace(doc, it)}
	p.URL, p.Ref, p.Path = l.pinnedSource(m, where)
	if s, n, ok := l.pinValue(m, "commit", where); ok {
		p.Commit = s
		if !sources.IsCommit(s) {
			l.sink.Invalid(n.Place, diag.ProblemPinsUnreadable, "%s is %q; expected the full id of a commit, 40 or 64 lowercase hexadecimal digits", yamlx.In("commit", where), s)
		}
	}
	return p, l.sink.Errors() == before
}

// readPin reads one pin of a component, each value checked.
func (l *loader) readPin(it *yamlx.Node, doc *yamlx.Doc, i int) (pins.Pin, bool) {
	where := fmt.Sprintf("entry %d of pins", i)
	before := l.sink.Errors()
	allowed, required := pinKeys, pinKeys
	// A pin from a git source names it too.
	for _, pair := range it.Pairs {
		if pair.Key.Text == "source" && pair.Value.Kind == yamlx.Scalar && pair.Value.Text == pins.Git {
			allowed, required = gitPinKeys, append(slices.Clone(pinKeys), "git", "ref")
		}
	}
	m, _ := l.r.Map(it, where, allowed, required)
	if m == nil {
		return pins.Pin{}, false
	}
	p := pins.Pin{Place: entryPlace(doc, it)}
	if s, n, ok := l.pinValue(m, "kind", where); ok {
		if s != "pack" && s != "bridge" && s != "adapter" && s != "preset" {
			l.sink.Invalid(n.Place, diag.ProblemPinEntry, "%s is %q; expected one of pack, bridge, adapter, preset", yamlx.In("kind", where), s)
		}
		p.Kind = s
	}
	if s, _, ok := l.pinValue(m, "name", where); ok {
		p.Name = s
	}
	if n := m.Get("version"); n != nil {
		if v, ok := l.r.Version(n, yamlx.In("version", where)); ok {
			p.Version = v
		}
	}
	if s, n, ok := l.pinValue(m, "source", where); ok {
		if s != pins.Library && s != pins.Git {
			l.sink.Invalid(n.Place, diag.ProblemPinEntry, "%s is %q; expected %s or %s", yamlx.In("source", where), s, pins.Library, pins.Git)
		}
		p.Source = s
	}
	if p.Source == pins.Git {
		p.URL, p.Ref, p.Path = l.pinnedSource(m, where)
	}
	if s, n, ok := l.pinValue(m, "fingerprint", where); ok {
		if !fingerprintRe.MatchString(s) {
			l.sink.Invalid(n.Place, diag.ProblemPinEntry, "%s is %q; expected sha256: and 64 lowercase hexadecimal digits", yamlx.In("fingerprint", where), s)
		}
		p.Fingerprint = s
	}
	return p, l.sink.Errors() == before
}

// PinOf gives the pin of a component, or nil.
func (m *Model) PinOf(kind Kind, name string) *pins.Pin {
	for i := range m.Pins {
		if m.Pins[i].Kind == string(kind) && m.Pins[i].Name == name {
			return &m.Pins[i]
		}
	}
	return nil
}

// FromOutside lists the components taken from the installed library or a git source: packs,
// then bridges, then adapters, then presets, each by name.
func (m *Model) FromOutside() []*Component {
	return slices.DeleteFunc(m.inPinOrder(), func(c *Component) bool {
		return c.Source != FromLibrary && c.Source != FromGit
	})
}

// inPinOrder lists every component in use in the order of the pins: by kind and then by name.
func (m *Model) inPinOrder() []*Component {
	all := m.allComponents()
	sort.SliceStable(all, func(i, j int) bool {
		return pins.Less(string(all[i].Kind), all[i].Name, string(all[j].Kind), all[j].Name)
	})
	return all
}

// From names where a component taken from outside the repository comes from, as a pin names it:
// library, or its git source.
func (c *Component) From() string {
	if c.Git != nil {
		return c.Git.Source.Name()
	}
	return pins.Library
}

// PinState tells how the pin of a component taken from a git source or the library stands:
// pinned, not pinned, or differs.
// bondstone: REQ-CMP-013
func (m *Model) PinState(c *Component) string {
	p := m.PinOf(c.Kind, c.Name)
	switch {
	case p == nil:
		return "not pinned"
	case p.From() == c.From() && p.Version == c.Version && p.Fingerprint == c.Fingerprint:
		return "pinned"
	}
	return "differs"
}

// verification is what comparing the configuration with the pins found.
type verification struct {
	diags []diag.Diagnostic
	// library and git are what the installed library and the git sources do not hold as it is
	// pinned.
	library, git []string
}

func (v *verification) report(at text.Place, kind diag.Problem, format string, args ...any) {
	v.diags = append(v.diags, diag.Diagnostic{
		Rule: diag.ConfigInvalid, Severity: diag.Error, Place: at,
		Message: fmt.Sprintf(format, args...), Hint: diag.HintFor(kind),
	})
}

// VerifyPins compares each git source with its pin, and each component taken from a git source
// or the installed library with its pin. A source without a pin, and a component without one,
// pinned from another place, or pinned at a version that some range does not accept, is a
// configuration error at each entry that names it. A pinned source whose commit is not fetched,
// and a pinned component that is not held as it is pinned, is an environment error that names
// each, and that wins over every diagnostic. Components of the repository are not looked at.
func (m *Model) VerifyPins() ([]diag.Diagnostic, *diag.EnvError) {
	v := &verification{}
	for _, g := range m.Sources {
		m.verifyPinned(v, g)
		m.verifyFetched(v, g)
	}
	for _, c := range m.inPinOrder() {
		m.verifyComponent(v, c)
	}
	return v.diags, v.env()
}

// verifyPinned requires a pin for a listed source.
// bondstone: REQ-CMP-006
func (m *Model) verifyPinned(v *verification, g *GitSource) {
	if g.Pin != nil {
		return
	}
	for _, e := range g.Entries {
		v.report(e.Place, diag.ProblemSourceNotPinned, "the source %s is not pinned; expected a pin in .bondstone/pins.yaml for each git source, which bondstone update writes", g.Source.Name())
	}
}

// verifyFetched requires the commit that pins a source to be fetched.
// bondstone: REQ-CMP-007
func (m *Model) verifyFetched(v *verification, g *GitSource) {
	if g.Pin != nil && g.State == SourceNotFetched {
		v.git = append(v.git, fmt.Sprintf("source %s is pinned at %s but not fetched", g.Source.Name(), g.Pin.Commit[:12]))
	}
}

// listed gives the listed source that a pin of a component names, or nil.
func (m *Model) listed(p *pins.Pin) *GitSource {
	for _, g := range m.Sources {
		if p.Source == pins.Git && g.Source.Name() == p.From() {
			return g
		}
	}
	return nil
}

// verifyComponent compares one component with its pin.
func (m *Model) verifyComponent(v *verification, c *Component) {
	p := m.PinOf(c.Kind, c.Name)
	if p != nil && c.Source != FromRepository && m.verifyHeld(v, c, p) {
		return
	}
	if len(c.Copies) == 0 {
		// Named, and held by neither place: a pin makes it an installation problem.
		// bondstone: REQ-CMP-007
		if p != nil && p.Source == pins.Library {
			v.library = append(v.library, fmt.Sprintf("%s %s %s is pinned but not installed", c.Kind, c.Name, p.Version))
		}
		return
	}
	if c.Source != FromLibrary && c.Source != FromGit {
		return
	}
	// bondstone: REQ-CMP-006
	if p == nil {
		place, problem := "the installed library", diag.ProblemNotPinned
		if c.Git != nil {
			place, problem = "a git source", diag.ProblemSourceNotPinned
		}
		for _, n := range c.NamedBy {
			v.report(n.Ref.Place, problem, "the %s %s is not pinned; expected a pin in .bondstone/pins.yaml for each component from %s, which bondstone update writes", c.Kind, c.Name, place)
		}
		return
	}
	if m.verifyPlace(v, c, p) {
		return
	}
	var rejected []Naming
	for _, n := range c.NamedBy {
		if !n.Ref.Range.Accepts(p.Version) {
			rejected = append(rejected, n)
		}
	}
	// bondstone: REQ-CMP-006
	if len(rejected) > 0 {
		for _, n := range rejected {
			v.report(n.Ref.Place, diag.ProblemPinNotAccepted, "the %s %s is pinned at %s, which %s does not accept", c.Kind, c.Name, p.Version, n.Ref.Range.Text)
		}
		return
	}
	// bondstone: REQ-CMP-007
	switch {
	case !c.HasVersion:
	case c.Git != nil:
		m.verifyContent(v, c, p)
	case p.Version != c.Version:
		v.library = append(v.library, fmt.Sprintf("%s %s is pinned at %s and installed at %s", c.Kind, c.Name, p.Version, c.Version))
	case c.Fingerprint != "" && p.Fingerprint != c.Fingerprint:
		v.library = append(v.library, fmt.Sprintf("%s %s %s in the installed library differs from its pin", c.Kind, c.Name, p.Version))
	}
}

// verifyHeld requires the git source that pins a component to hold it, when that source is read.
// It tells whether it does not.
// bondstone: REQ-CMP-007
func (m *Model) verifyHeld(v *verification, c *Component, p *pins.Pin) bool {
	g := m.listed(p)
	if g == nil || g.Lib == nil || g.Lib.Has(p.Kind, p.Name) {
		return false
	}
	v.git = append(v.git, fmt.Sprintf("the %s %s is pinned at %s from %s, which does not hold it", c.Kind, c.Name, p.Version, p.From()))
	return true
}

// verifyPlace requires a component to be taken from the place that it is pinned from. It tells
// whether it is not.
// bondstone: REQ-CMP-006
func (m *Model) verifyPlace(v *verification, c *Component, p *pins.Pin) bool {
	if p.From() == c.From() {
		return false
	}
	place := func(from string) string {
		if from == pins.Library {
			return "the library"
		}
		return from
	}
	for _, n := range c.NamedBy {
		v.report(n.Ref.Place, diag.ProblemPinnedElsewhere, "the %s %s is pinned from %s and taken from %s", c.Kind, c.Name, place(p.From()), place(c.From()))
	}
	return true
}

// verifyContent compares the version and the fingerprint of a component of a git source with
// those of its pin.
// bondstone: REQ-CMP-007
func (m *Model) verifyContent(v *verification, c *Component, p *pins.Pin) {
	switch {
	case p.Version != c.Version:
		v.git = append(v.git, fmt.Sprintf("the %s %s of %s is pinned at %s and found at %s", c.Kind, c.Name, c.From(), p.Version, c.Version))
	case c.Fingerprint != "" && p.Fingerprint != c.Fingerprint:
		v.git = append(v.git, fmt.Sprintf("the %s %s %s of %s differs from its pin", c.Kind, c.Name, p.Version, c.From()))
	}
}

// env gives the environment error of what is not held as it is pinned, or nil.
func (v *verification) env() *diag.EnvError {
	const restore = "Run bondstone update --restore, which fetches what is pinned and moves no pin, or, if the user agrees to move the pins, bondstone update."
	all, what := v.library, "the installed library does not"
	hint := "Install the library that holds the pinned versions, or, if the user agrees to move the pins, run bondstone update."
	switch {
	case len(v.git) == 0 && len(v.library) == 0:
		return nil
	case len(v.library) == 0:
		all, what, hint = v.git, "the git sources do not", restore
	case len(v.git) > 0:
		all, what = append(append([]string(nil), v.library...), v.git...), "the installed library and the git sources do not"
		hint = "Install the library that holds the pinned versions and run bondstone update --restore, or, if the user agrees to move the pins, run bondstone update."
	}
	msg := all[0]
	if len(all) > 1 {
		msg = what + " match the pins: " + strings.Join(all, "; ")
	}
	return &diag.EnvError{Message: msg, Hint: hint}
}

func sortedComps(m map[string]*Component) []*Component {
	out := make([]*Component, 0, len(m))
	for _, name := range sortedKeys(m) {
		out = append(out, m[name])
	}
	return out
}
