package known

import (
	"maps"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/repo"
)

// baseModel reads the configuration of the base commit as git stores it, taking from the
// installed library only the components whose pin at the base is the pin now; source is that of
// a component under test, or nil. It gives nil,
// with which nothing is in use at the base, when the configuration cannot be loaded.
// bondstone: REQ-ADO-013
func baseModel(now *config.Model, base *repo.Repo, lib, source *library.Library) *config.Model {
	then, _, envErr := config.Load(base, samePins(lib, now.Pins, config.ReadPins(base)), source)
	if envErr != nil {
		return nil
	}
	return then
}

// samePins gives the library with only the components that are pinned alike now and at the
// base, so that one whose pin differs is not read and is not in use there.
// bondstone: REQ-ADO-013
func samePins(lib *library.Library, now, then []pins.Pin) *library.Library {
	if lib == nil {
		return nil
	}
	same := map[string]bool{}
	for _, p := range then {
		if pinnedAlike(now, then, p.Kind, p.Name) {
			same[p.Kind+"s/"+p.Name] = true
		}
	}
	out := *lib
	out.Files = maps.Clone(lib.Files)
	maps.DeleteFunc(out.Files, func(path string, _ repo.Entry) bool { return !same[componentOf(path)] })
	out.Components = map[string][]string{}
	for kind, names := range lib.Components {
		out.Components[kind] = slices.DeleteFunc(slices.Clone(names), func(name string) bool { return !same[kind+"s/"+name] })
	}
	return &out
}

// componentOf gives <kind>s/<name> of a path of the installed library.
func componentOf(path string) string {
	parts := strings.SplitN(strings.TrimPrefix(path, library.Prefix), "/", 3)
	return strings.Join(parts[:min(2, len(parts))], "/")
}

// pinnedAlike tells whether a component has a pin now and at the base, and the two are the same.
// bondstone: REQ-ADO-013
func pinnedAlike(now, then []pins.Pin, kind, name string) bool {
	find := func(in []pins.Pin) *pins.Pin {
		for i := range in {
			if in[i].Kind == kind && in[i].Name == name {
				return &in[i]
			}
		}
		return nil
	}
	a, b := find(now), find(then)
	return a != nil && b != nil && a.From() == b.From() && a.Version.String() == b.Version.String() && a.Fingerprint == b.Fingerprint
}

// adopts tells whether the change newly adopts the rule of an entry: a rule of a component that
// the base does not use, a rule or a check that the base has at info or ignore on the entry's
// node and that is warn or error there now, or the type of the entry's node, declared by a
// component that the base does not use. then is the configuration of the base, or nil, and g the
// nodes of the base.
// bondstone: REQ-ADO-013
func adopts(now, then *config.Model, g *documents.Graph, e config.KnownEntry) bool {
	if rule := now.RuleNamed(e.Rule); rule != nil {
		if then == nil || !then.RuleInUse(e.Rule) {
			return true
		}
		if c := declaring(now, rule); c != nil && !inUse(now, then, c) {
			return true
		}
	}
	var node *documents.Node
	if nodes := g.ByID[e.Node]; e.Node != "" && len(nodes) > 0 {
		node = nodes[0]
	}
	if raised(now, then, node, e.Rule) {
		return true
	}
	return node != nil && !inUse(now, then, node.Type.Pack)
}

// declaring gives the component that declares a rule, or nil for a rule of the profile.
func declaring(m *config.Model, rule *config.Rule) *config.Component {
	all := slices.Clone(m.Presets)
	for _, kind := range []map[string]*config.Component{m.Packs, m.Bridges, m.Adapters} {
		for _, c := range kind {
			all = append(all, c)
		}
	}
	for _, c := range all {
		if c.Rules[rule.Name] == rule {
			return c
		}
	}
	return nil
}

// inUse tells whether a component of the configuration now is in use at the base in the version
// in use now: that of its manifest and, from outside the repository, its pin.
// bondstone: REQ-ADO-013
func inUse(now, then *config.Model, c *config.Component) bool {
	if then == nil {
		return false
	}
	var was *config.Component
	switch c.Kind {
	case config.PackKind:
		was = then.Packs[c.Name]
	case config.BridgeKind:
		was = then.Bridges[c.Name]
	case config.AdapterKind:
		was = then.Adapters[c.Name]
	case config.PresetKind:
		if i := slices.IndexFunc(then.Presets, func(p *config.Component) bool { return p.Name == c.Name }); i >= 0 {
			was = then.Presets[i]
		}
	}
	switch {
	case was == nil || was.Unreadable:
		return false
	case was.Source != config.FromRepository:
		return c.Source == was.Source && pinnedAlike(now.Pins, then.Pins, string(c.Kind), c.Name)
	}
	return was.HasVersion && c.HasVersion && was.Version.String() == c.Version.String()
}

// raised tells whether the effective severity of a rule or a check on the node of an entry, or
// nil, is info or ignore at the base and warn or error now. A check whose default varies by node
// has, where no layer sets it, the default it has on that node.
// bondstone: REQ-ADO-013
func raised(now, then *config.Model, node *documents.Node, name string) bool {
	check, isCheck := diag.LookupCheck(name)
	at := func(m *config.Model) diag.Severity {
		if m != nil {
			if sev, set := m.Severity(name); set || !isCheck {
				return sev
			}
		} else if !isCheck {
			return ""
		}
		if check.Varies {
			return defaultOn(name, node)
		}
		return check.Default
	}
	was, is := at(then), at(now)
	return (was == diag.Info || was == diag.Ignore) && (is == diag.Warn || is == diag.Error)
}

// defaultOn gives the default of a check that varies by node, on a node of the base, or "" when
// it has none there. code.uncovered has the severity that the node's type gives under
// code-traceable, or warn: the same at the base as now, since a type of a component that the base
// does not use in the version in use now adopts the entry anyway. document.placeholder is warn or
// error, by the node's status, and never info or ignore.
// bondstone: REQ-ADO-013
func defaultOn(name string, node *documents.Node) diag.Severity {
	switch {
	case name == diag.DocumentPlaceholder:
		return diag.Warn
	case name != diag.CodeUncovered || node == nil || node.Type == nil || node.Type.Traits.CodeTraceable == nil:
		return ""
	case node.Type.Traits.CodeTraceable.Severity != "":
		return diag.Severity(node.Type.Traits.CodeTraceable.Severity)
	}
	return diag.Warn
}
