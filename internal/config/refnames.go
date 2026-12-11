package config

import (
	"fmt"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// useKind says what a name in a rule or a view must be.
type useKind int

const (
	useType     useKind = iota // a type
	useDocType                 // a document type
	useItemType                // an item type
	useRole                    // a role that some type has
	useTrait                   // a trait
	useStatus                  // a status of the types named beside it
	useField                   // a field of the types named beside it
	useLink                    // a link or an inverse
	useColumn                  // a column of a table
)

// nameUse is a name that a rule or a view refers to, kept until every component is loaded.
type nameUse struct {
	kind    useKind
	ref     *NameRef
	subject string     // where the name is, such as "status" in "select" in the rule adr/x
	owner   *Component // nil for the profile
	types   []*NameRef // for a status or a field: the types named beside it
	link    *LinkRef   // for a link of a requirement or a view: what the name resolves to
	view    *View      // for a column: its view, and its place among the columns
	column  int
}

// builtinFields are the keys that every node may have.
var builtinFields = []string{"id", "type", "title", "status", "owner"}

// builtinColumns are the columns that are neither fields nor links.
var builtinColumns = []string{"id", "type", "title", "status", "owner", "document"}

// use records a name that a rule or a view refers to.
func (l *loader) use(kind useKind, n *yamlx.Node, name, subject string, types []*NameRef) *NameRef {
	ref := &NameRef{Text: name, Place: n.Place}
	owner := l.cur
	if owner != nil && owner.Kind == PresetKind {
		// A preset names what the profile may name.
		owner = nil
	}
	l.uses = append(l.uses, nameUse{kind: kind, ref: ref, subject: subject, owner: owner, types: types})
	return ref
}

// resolveUses checks every name that a rule or a view refers to, once every component is
// loaded and the roles and links are resolved.
// bondstone: REQ-CFG-029
func (l *loader) resolveUses() {
	for _, u := range l.uses {
		switch u.kind {
		case useType:
			l.resolveType(u.ref, u.owner)
		case useDocType:
			l.resolveTypeOfKind(u, DocumentType, "document type")
		case useItemType:
			l.resolveTypeOfKind(u, ItemType, "item type")
		case useRole:
			if !l.rolesUncertain() && !l.roleGiven[u.ref.Text] && (u.owner == nil || !requiresRole(u.owner, u.ref.Text)) {
				l.sink.Invalid(u.ref.Place, diag.ProblemRole,
					"no type has the role %q, which %s names; expected a bridge or the profile to give it to a type under roles",
					u.ref.Text, u.subject)
			}
		case useTrait:
			if !contains(traitNames, u.ref.Text) {
				l.sink.Invalid(u.ref.Place, diag.ProblemUnknownName, "%q in %s is no trait; expected one of %s",
					u.ref.Text, u.subject, listOr(traitNames))
			}
		case useStatus:
			l.resolveStatus(u)
		case useField:
			l.resolveField(u)
		case useLink:
			l.resolveLink(u, false)
		case useColumn:
			l.resolveColumn(u)
		}
	}
}

// resolveTypeOfKind resolves a type that must be a document type or an item type.
// bondstone: REQ-CFG-029
func (l *loader) resolveTypeOfKind(u nameUse, want TypeKind, word string) {
	scope := l.scopeOf(u.owner)
	if !strings.Contains(u.ref.Text, "/") && !l.anyPackMayHold(u.ref.Text) {
		if u.owner != nil && u.owner.Kind == AdapterKind {
			l.adapterNamesOwnTypes(u.ref, u.ref.Text, u.owner)
			return
		}
		var of []string
		for _, name := range scope {
			c := l.m.declarer(name)
			if c == nil {
				continue
			}
			for _, tn := range c.TypeOrder {
				if c.Types[tn].Kind == want {
					if len(scope) > 1 {
						tn = name + "/" + tn
					}
					of = append(of, tn)
				}
			}
		}
		l.sink.Invalid(u.ref.Place, diag.ProblemUnknownName, "%q in %s names no %s of %s; expected %s",
			u.ref.Text, u.subject, word, scopeWords(u.owner), oneOf(of, article(word)+" "+word))
		return
	}
	l.resolveType(u.ref, u.owner)
	if t := u.ref.target(); t != nil && t.Kind != want && t.Kind != UnknownType {
		l.sink.Invalid(u.ref.Place, diag.ProblemUnknownName, "%q in %s names a type that is no %s; expected %s %s of %s",
			u.ref.Text, u.subject, word, article(word), word, scopeWords(u.owner))
	}
}

// anyPackMayHold tells whether some pack or adapter in use declares a type, or might without
// the engine knowing.
func (l *loader) anyPackMayHold(name string) bool {
	for _, c := range append(sortedComps(l.m.Packs), sortedComps(l.m.Adapters)...) {
		if uncertain(c) || c.Types[name] != nil {
			return true
		}
	}
	return false
}

// candidateTypes gives the types that a status or a field may belong to: those named beside
// it, or every type in use when none is. ok is false when a type could not be resolved or a
// pack could not be read, so that nothing is reported that follows from that.
func (l *loader) candidateTypes(refs []*NameRef) (types []*Type, named, ok bool) {
	if len(refs) > 0 {
		for _, r := range refs {
			t := r.target()
			if t == nil {
				return nil, true, false
			}
			types = append(types, t)
		}
		return types, true, true
	}
	for _, name := range l.m.declarerNames() {
		c := l.m.declarer(name)
		if uncertain(c) {
			return nil, false, false
		}
		for _, tn := range c.TypeOrder {
			types = append(types, c.Types[tn])
		}
	}
	return types, false, true
}

func typesWords(types []*Type, named bool) string {
	if !named {
		return "any type in use"
	}
	var names []string
	for _, t := range types {
		names = append(names, t.Name)
	}
	if len(names) == 1 {
		return "the type " + names[0]
	}
	return "the types " + strings.Join(names, ", ")
}

// resolveStatus checks a status in a selector.
// bondstone: REQ-CFG-029
func (l *loader) resolveStatus(u nameUse) {
	types, named, ok := l.candidateTypes(u.types)
	if !ok {
		return
	}
	var all []string
	for _, t := range types {
		if t.hasStatuses && !t.statusesKnown {
			return
		}
		if contains(t.Statuses, u.ref.Text) {
			return
		}
		for _, s := range t.Statuses {
			if !contains(all, s) {
				all = append(all, s)
			}
		}
	}
	if len(all) == 0 {
		has := "which has none"
		if !named || len(types) > 1 {
			has = "none of which has statuses"
		}
		l.sink.Invalid(u.ref.Place, diag.ProblemUnknownName, "%q in %s is no status of %s, %s; expected a type with a lifecycle or a derived status",
			u.ref.Text, u.subject, typesWords(types, named), has)
		return
	}
	l.sink.Invalid(u.ref.Place, diag.ProblemUnknownName, "%q in %s is no status of %s; expected one of %s",
		u.ref.Text, u.subject, typesWords(types, named), listOr(all))
}

// resolveField checks a field in a selector or a field requirement.
// bondstone: REQ-CFG-029
func (l *loader) resolveField(u nameUse) {
	if contains(builtinFields, u.ref.Text) {
		return
	}
	types, named, ok := l.candidateTypes(u.types)
	if !ok {
		return
	}
	var all []string
	for _, t := range types {
		if t.Fields[u.ref.Text] != nil {
			return
		}
		for _, f := range t.FieldOrder {
			if !contains(all, f) {
				all = append(all, f)
			}
		}
	}
	l.sink.Invalid(u.ref.Place, diag.ProblemUnknownName, "%q in %s is no field of %s; expected one of %s",
		u.ref.Text, u.subject, typesWords(types, named), listOr(append(all, builtinFields...)))
}

// resolveColumn checks a column of a table: a built-in column, a field of a type in use, or a
// link or an inverse that the view's component may name.
// bondstone: REQ-CFG-029
func (l *loader) resolveColumn(u nameUse) {
	if contains(builtinColumns, u.ref.Text) {
		return
	}
	for _, c := range append(sortedComps(l.m.Packs), sortedComps(l.m.Adapters)...) {
		if uncertain(c) {
			return
		}
		for _, t := range c.Types {
			if t.Fields[u.ref.Text] != nil {
				u.columnIs(ColumnField)
				return
			}
		}
	}
	u.columnIs(ColumnLink)
	l.resolveLink(u, true)
}

// columnIs notes on a view what one of its columns is.
func (u nameUse) columnIs(kind ColumnKind) {
	if u.view != nil {
		u.view.ColumnKinds[u.column] = kind
	}
}

// linkScope gives the components whose links and inverses an owner may name: a pack its own,
// a bridge its own and those of the packs and bridges it requires, and the profile those of
// every component in use. A component that is required but not in use is nil.
func (l *loader) linkScope(owner *Component) []*Component {
	switch {
	case owner == nil:
		return l.components()
	case owner.Kind == PackKind:
		return []*Component{owner}
	case owner.Kind == AdapterKind:
		return nil
	}
	out := []*Component{owner}
	for _, r := range owner.Requires.Packs {
		out = append(out, l.m.Packs[r.Name])
	}
	for _, r := range owner.Requires.Bridges {
		out = append(out, l.m.Bridges[r.Name])
	}
	return out
}

func linkWords(owner *Component) string {
	switch {
	case owner == nil:
		return "the components in use"
	case owner.Kind == PackKind:
		return owner.describe() + " itself"
	}
	return owner.describe() + " and the packs and bridges it requires"
}

func linksUncertain(c *Component) bool { return c == nil || c.Unreadable || c.linksBroken }

// declaresLink tells whether a component declares a link or an inverse of a name.
func declaresLink(c *Component, name string) bool {
	if c.Links[name] != nil {
		return true
	}
	for _, lk := range c.Links {
		if lk.Inverse == name {
			return true
		}
	}
	return false
}

// linkNames lists the links and inverses of some components, qualified when there are several.
func linkNames(comps []*Component) []string {
	var out []string
	for _, c := range comps {
		if linksUncertain(c) {
			continue
		}
		for _, name := range c.LinkOrder {
			for _, n := range []string{name, c.Links[name].Inverse} {
				if n == "" {
					continue
				}
				if len(comps) > 1 {
					n = c.Name + "/" + n
				}
				if !contains(out, n) {
					out = append(out, n)
				}
			}
		}
	}
	return out
}

// adapterNamesNoLink reports a link, an inverse or a column that is one, in a requirement or a
// view of an adapter: an adapter names no link, since its types have only the links that
// bridges declare.
// bondstone: REQ-CFG-029
func (l *loader) adapterNamesNoLink(u nameUse) {
	l.sink.Invalid(u.ref.Place, diag.ProblemAdapterLink,
		"%q in %s names a link; an adapter names no link, since its types have only the links that bridges declare",
		u.ref.Text, u.subject)
}

// componentNamed finds a component in use by its name, a pack first.
func (l *loader) componentNamed(name string) *Component {
	if c := l.m.Packs[name]; c != nil {
		return c
	}
	return l.m.Bridges[name]
}

// resolveLink checks a link or an inverse that a rule or a view names, short or qualified as
// component/name. A column that is no link either is reported as no column.
// bondstone: REQ-CFG-029
func (l *loader) resolveLink(u nameUse, column bool) {
	if u.owner != nil && u.owner.Kind == AdapterKind {
		l.adapterNamesNoLink(u)
		return
	}
	scope := l.linkScope(u.owner)
	inScope := func(c *Component) bool {
		for _, s := range scope {
			if s == c {
				return true
			}
		}
		return false
	}
	name := u.ref.Text
	if i := strings.IndexByte(name, '/'); i >= 0 {
		comp, short := name[:i], name[i+1:]
		c := l.componentNamed(comp)
		switch {
		case c == nil:
			l.sink.Invalid(u.ref.Place, diag.ProblemNotInUse, "%q in %s names the component %s, which is not in use; expected a component that the profile names",
				name, u.subject, comp)
		case linksUncertain(c):
		case !declaresLink(c, short):
			l.sink.Invalid(u.ref.Place, diag.ProblemUnknownName, "%q in %s names no link or inverse of %s; expected %s",
				name, u.subject, c.describe(), oneOf(linkNames([]*Component{c}), "a link or an inverse"))
		case !inScope(c):
			l.linkOutOfScope(u, c, scope)
		default:
			u.record(c, short)
		}
		return
	}
	var found []string
	doubt := false
	for _, c := range scope {
		if linksUncertain(c) {
			doubt = true
			continue
		}
		if declaresLink(c, name) {
			found = append(found, c.Name+"/"+name)
		}
	}
	switch {
	case len(found) == 1:
		for _, c := range scope {
			if !linksUncertain(c) && declaresLink(c, name) {
				u.record(c, name)
			}
		}
		return
	case len(found) > 1:
		sort.Strings(found)
		l.sink.Invalid(u.ref.Place, diag.ProblemAmbiguous, "%q in %s is ambiguous, since more than one component declares a link or inverse of that name; expected one of %s",
			name, u.subject, strings.Join(found, ", "))
		return
	case doubt:
		return
	}
	for _, c := range l.components() {
		if !inScope(c) && !linksUncertain(c) && declaresLink(c, name) {
			l.linkOutOfScope(u, c, scope)
			return
		}
	}
	if column {
		l.sink.Invalid(u.ref.Place, diag.ProblemUnknownName, "%q in %s is no column; expected %s, a field of a type in use, or a link or inverse of %s%s",
			name, u.subject, strings.Join(builtinColumns, ", "), linkWords(u.owner), declared(linkNames(scope)))
		return
	}
	l.sink.Invalid(u.ref.Place, diag.ProblemUnknownName, "%q in %s is no link or inverse of %s; expected %s",
		name, u.subject, linkWords(u.owner), oneOf(linkNames(scope), "a link or an inverse"))
}

// record notes on the link of a requirement or a view what a name of a component stands for: the link
// of that name, and the links whose inverse has it.
func (u nameUse) record(c *Component, name string) {
	if u.link == nil {
		return
	}
	if lk := c.Links[name]; lk != nil {
		u.link.Links = append(u.link.Links, lk)
	}
	for _, o := range c.LinkOrder {
		if lk := c.Links[o]; lk.Inverse == name {
			u.link.Inverses = append(u.link.Inverses, lk)
		}
	}
}

// linkOutOfScope reports a link of a component that the owner may not name.
// bondstone: REQ-CFG-029
func (l *loader) linkOutOfScope(u nameUse, c *Component, scope []*Component) {
	why := "which " + u.owner.describe() + " may not name"
	if u.owner.Kind == BridgeKind {
		why = "which " + u.owner.describe() + " does not require"
	}
	l.sink.Invalid(u.ref.Place, diag.ProblemScope, "%q in %s is a link of %s, %s; expected a link or inverse of %s%s",
		u.ref.Text, u.subject, c.describe(), why, linkWords(u.owner), declared(linkNames(scope)))
}

// declared ends a message with the names declared, or says that there are none.
func declared(names []string) string {
	if len(names) == 0 {
		return ", and there is none"
	}
	return ": " + listOr(names)
}

// viewFiles reports views that write the same file, and views whose file lies below another
// view's file, also where the two paths differ only in case, at the file of each.
// bondstone: REQ-CFG-030
func (l *loader) viewFiles() {
	var views []*View
	for _, c := range l.components() {
		for _, name := range sortedKeys(c.Views) {
			views = append(views, c.Views[name])
		}
	}
	for _, name := range sortedKeys(l.m.Profile.Views) {
		views = append(views, l.m.Profile.Views[name])
	}
	byFile := map[string][]*View{}
	for _, v := range views {
		if v.File.Text != "" {
			key := strings.ToLower(v.File.Text)
			byFile[key] = append(byFile[key], v)
		}
	}
	for _, v := range views {
		same := byFile[strings.ToLower(v.File.Text)]
		if v.File.Text == "" || len(same) < 2 {
			continue
		}
		var others []string
		caseOnly := false
		for _, o := range same {
			if o == v {
				continue
			}
			if o.File.Text != v.File.Text {
				caseOnly = true
				others = append(others, fmt.Sprintf("%s as %s", o.FullName(), o.File.Text))
			} else {
				others = append(others, o.FullName())
			}
		}
		who := "the view " + others[0] + " writes too"
		if len(others) > 1 {
			who = "the views " + strings.Join(others, ", ") + " write too"
		}
		if len(others) == 1 && caseOnly {
			// "the view x writes too as y" reads better than "the view x as y writes too".
			parts := strings.SplitN(others[0], " as ", 2)
			who = "the view " + parts[0] + " writes too as " + parts[1]
		}
		expected := "a file that no other view writes"
		if caseOnly {
			expected += ", also where case is ignored"
		}
		l.sink.Invalid(v.File.Place, diag.ProblemViewFile, "%s is %s, which %s; expected %s",
			yamlx.In("file", "the view "+v.FullName()), v.File.Text, who, expected)
	}
	for _, v := range views {
		if v.File.Text != "" {
			l.nestedViewFiles(v, views)
		}
	}
}

// nestedViewFiles reports, at the file of a view, the views that write below it, as if it were
// a folder, and the views below whose file it lies, also where case differs.
// bondstone: REQ-CFG-030
func (l *loader) nestedViewFiles(v *View, views []*View) {
	file := strings.ToLower(v.File.Text)
	var below, above []string
	belowCase, aboveCase := false, false
	for _, o := range views {
		other := strings.ToLower(o.File.Text)
		switch {
		case o == v || o.File.Text == "":
		case strings.HasPrefix(other, file+"/"):
			below = append(below, fmt.Sprintf("the view %s writes %s", o.FullName(), o.File.Text))
			belowCase = belowCase || !strings.HasPrefix(o.File.Text, v.File.Text+"/")
		case strings.HasPrefix(file, other+"/"):
			above = append(above, fmt.Sprintf("%s, which the view %s writes", o.File.Text, o.FullName()))
			aboveCase = aboveCase || !strings.HasPrefix(v.File.Text, o.File.Text+"/")
		}
	}
	subject := yamlx.In("file", "the view "+v.FullName())
	if len(below) > 0 {
		expected := "a file below which no other view writes"
		if belowCase {
			expected += ", also where case is ignored"
		}
		l.sink.Invalid(v.File.Place, diag.ProblemViewFile, "%s is %s, below which %s; expected %s",
			subject, v.File.Text, joinAnd(below), expected)
	}
	if len(above) > 0 {
		expected := "a file below no other view's file"
		if aboveCase {
			expected += ", also where case is ignored"
		}
		l.sink.Invalid(v.File.Place, diag.ProblemViewFile, "%s is %s, which lies below %s; expected %s",
			subject, v.File.Text, joinAnd(above), expected)
	}
}

// joinAnd joins phrases with commas and a last "and".
func joinAnd(parts []string) string {
	if len(parts) == 1 {
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}

// article gives the indefinite article of a word.
func article(word string) string {
	if strings.ContainsAny(word[:1], "aeiou") {
		return "an"
	}
	return "a"
}
