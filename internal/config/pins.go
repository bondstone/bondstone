package config

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// PinsPath is the path of the file of pins.
var PinsPath = configPath("pins.yaml")

var fingerprintRe = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

var pinKeys = []string{"kind", "name", "version", "source", "fingerprint"}

// readPins reads .bondstone/pins.yaml as it reads the rest of the configuration: only pins,
// a list of entries with exactly kind, name, version, source and fingerprint. A file that
// does not parse is reported with a hint of its own. Without the file there are no pins.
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
	if doc.Root == nil || doc.Root.Kind != yamlx.Mapping {
		at := text.FileOnly(PinsPath)
		if doc.Root != nil && doc.Root.Place.HasLine() {
			at = doc.Root.Place
		}
		l.sink.Invalid(at, diag.ProblemPinsUnreadable, "the file of pins cannot be read as pins; expected a map with pins")
		return
	}
	m, _ := l.r.Map(doc.Root, "the file of pins", []string{"pins"}, []string{"pins"})
	if n := m.Get("pins"); n != nil {
		items, ok := l.r.List(n, yamlx.In("pins", "the file of pins"), "entries of pins")
		if ok {
			seen := map[string]bool{}
			for i, it := range items {
				if p, ok := l.readPin(it, doc, i+1); ok {
					k := p.Kind + " " + p.Name
					if seen[k] {
						l.sink.Invalid(p.Place, diag.ProblemPinEntry, "the file of pins holds the %s %s twice; expected each pin once", p.Kind, p.Name)
						continue
					}
					seen[k] = true
					l.m.Pins = append(l.m.Pins, p)
				}
			}
		}
	}
	l.m.PinsRead = l.sink.Errors() == before
}

// readPin reads one pin, each value checked.
func (l *loader) readPin(it *yamlx.Node, doc *yamlx.Doc, i int) (pins.Pin, bool) {
	where := fmt.Sprintf("entry %d of pins", i)
	m, ok := l.r.Map(it, where, pinKeys, pinKeys)
	if m == nil {
		return pins.Pin{}, false
	}
	p := pins.Pin{Place: entryPlace(doc, it)}
	good := ok
	value := func(k string) (string, *yamlx.Node, bool) {
		n := m.Get(k)
		if n == nil {
			return "", nil, false
		}
		s, ok := l.r.NonEmptyText(n, yamlx.In(k, where))
		return s, n, ok
	}
	if s, n, ok := value("kind"); ok {
		if s != "pack" && s != "bridge" && s != "adapter" && s != "preset" {
			l.sink.Invalid(n.Place, diag.ProblemPinEntry, "%s is %q; expected one of pack, bridge, adapter, preset", yamlx.In("kind", where), s)
			good = false
		}
		p.Kind = s
	} else if m.Has("kind") {
		good = false
	}
	if s, _, ok := value("name"); ok {
		p.Name = s
	} else if m.Has("name") {
		good = false
	}
	if n := m.Get("version"); n != nil {
		if v, ok := l.r.Version(n, yamlx.In("version", where)); ok {
			p.Version = v
		} else {
			good = false
		}
	}
	if s, n, ok := value("source"); ok {
		if s != pins.Source {
			l.sink.Invalid(n.Place, diag.ProblemPinEntry, "%s is %q; expected %s", yamlx.In("source", where), s, pins.Source)
			good = false
		}
		p.Source = s
	} else if m.Has("source") {
		good = false
	}
	if s, n, ok := value("fingerprint"); ok {
		if !fingerprintRe.MatchString(s) {
			l.sink.Invalid(n.Place, diag.ProblemPinEntry, "%s is %q; expected sha256: and 64 lowercase hexadecimal digits", yamlx.In("fingerprint", where), s)
			good = false
		}
		p.Fingerprint = s
	} else if m.Has("fingerprint") {
		good = false
	}
	return p, good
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

// FromLibrary lists the components taken from the installed library: packs, then bridges,
// then adapters, then presets, each by name.
func (m *Model) FromLibrary() []*Component {
	var out []*Component
	pick := func(list []*Component) {
		sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
		for _, c := range list {
			if c.Source == FromLibrary {
				out = append(out, c)
			}
		}
	}
	var packs, bridges, adapters []*Component
	for _, c := range m.Packs {
		packs = append(packs, c)
	}
	for _, c := range m.Bridges {
		bridges = append(bridges, c)
	}
	for _, c := range m.Adapters {
		adapters = append(adapters, c)
	}
	pick(packs)
	pick(bridges)
	pick(adapters)
	pick(append([]*Component(nil), m.Presets...))
	return out
}

// PinState tells how the pin of a component taken from the library stands: pinned, not
// pinned, or differs.
// bondstone: REQ-CMP-013
func (m *Model) PinState(c *Component) string {
	p := m.PinOf(c.Kind, c.Name)
	switch {
	case p == nil:
		return "not pinned"
	case p.Version == c.Version && p.Fingerprint == c.Fingerprint:
		return "pinned"
	}
	return "differs"
}

// VerifyPins compares each component taken from the installed library with its pin. A
// component without a pin, or with a pin at a version that some range does not accept, is a
// configuration error at each entry that names it. A pinned component that the library does
// not hold, holds at another version or with other content, is an environment error that
// names each such component, and that wins over every diagnostic. Components that are not
// taken from the library are not looked at.
func (m *Model) VerifyPins() ([]diag.Diagnostic, *diag.EnvError) {
	var diags []diag.Diagnostic
	var mismatches []string
	report := func(at text.Place, format string, args ...any) {
		diags = append(diags, diag.Diagnostic{
			Rule: diag.ConfigInvalid, Severity: diag.Error, Place: at,
			Message: fmt.Sprintf(format, args...), Hint: diag.HintFor(diag.ProblemNotPinned),
		})
	}
	all := append(append(append([]*Component(nil), sortedComps(m.Packs)...), sortedComps(m.Bridges)...), sortedComps(m.Adapters)...)
	all = append(all, m.Presets...)
	sort.SliceStable(all, func(i, j int) bool {
		return pins.Less(string(all[i].Kind), all[i].Name, string(all[j].Kind), all[j].Name)
	})
	for _, c := range all {
		p := m.PinOf(c.Kind, c.Name)
		if len(c.Copies) == 0 {
			// Named, and held by neither place: a pin makes it an installation problem.
			// bondstone: REQ-CMP-007
			if p != nil {
				mismatches = append(mismatches, fmt.Sprintf("%s %s %s is pinned but not installed", c.Kind, c.Name, p.Version))
			}
			continue
		}
		if c.Source != FromLibrary {
			continue
		}
		// bondstone: REQ-CMP-006
		if p == nil {
			for _, n := range c.NamedBy {
				report(n.Ref.Place, "the %s %s is not pinned; expected a pin in .bondstone/pins.yaml for each component from the installed library, which bondstone update writes", c.Kind, c.Name)
			}
			continue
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
				diags = append(diags, diag.Diagnostic{
					Rule: diag.ConfigInvalid, Severity: diag.Error, Place: n.Ref.Place,
					Message: fmt.Sprintf("the %s %s is pinned at %s, which %s does not accept", c.Kind, c.Name, p.Version, n.Ref.Range.Text),
					Hint:    diag.HintFor(diag.ProblemPinNotAccepted),
				})
			}
			continue
		}
		// bondstone: REQ-CMP-007
		switch {
		case !c.HasVersion:
		case p.Version != c.Version:
			mismatches = append(mismatches, fmt.Sprintf("%s %s is pinned at %s and installed at %s", c.Kind, c.Name, p.Version, c.Version))
		case c.Fingerprint != "" && p.Fingerprint != c.Fingerprint:
			mismatches = append(mismatches, fmt.Sprintf("%s %s %s in the installed library differs from its pin", c.Kind, c.Name, p.Version))
		}
	}
	if len(mismatches) == 0 {
		return diags, nil
	}
	msg := mismatches[0]
	if len(mismatches) > 1 {
		msg = "the installed library does not match the pins: " + strings.Join(mismatches, "; ")
	}
	return diags, &diag.EnvError{
		Message: msg,
		Hint:    "Install the library that holds the pinned versions, or, if the user agrees to move the pins, run bondstone update.",
	}
}

func sortedComps(m map[string]*Component) []*Component {
	out := make([]*Component, 0, len(m))
	for _, name := range sortedKeys(m) {
		out = append(out, m[name])
	}
	return out
}
