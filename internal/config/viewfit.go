package config

import (
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// fitViews reports the parts of a view that could never show anything: a file in the folder of
// the configuration, a column of a table that none of the types it selects has, and a name of
// follow or path that leads nowhere from the types before it. A name that did not resolve is
// reported already, and a selector that names neither types nor roles under its own keys is
// not checked.
// bondstone: REQ-CFG-041
func (l *loader) fitViews() {
	var views []*View
	for _, c := range l.components() {
		for _, name := range sortedKeys(c.Views) {
			views = append(views, c.Views[name])
		}
	}
	for _, name := range sortedKeys(l.m.Profile.Views) {
		views = append(views, l.m.Profile.Views[name])
	}
	for _, v := range views {
		if strings.HasPrefix(v.File.Text, ".bondstone/") {
			l.sink.Invalid(v.File.Place, diag.ProblemViewPlace, "%s is %s, which lies in .bondstone/, which holds configuration only; expected a file outside .bondstone/",
				yamlx.In("file", "the view "+v.FullName()), v.File.Text)
		}
		if dir, ok := gitFolder(v.File.Text); ok {
			l.sink.Invalid(v.File.Place, diag.ProblemViewPlace, "%s is %s, which lies in %s, a folder that git never tracks; expected a file outside every folder .git",
				yamlx.In("file", "the view "+v.FullName()), v.File.Text, dir)
		}
		switch v.Layout {
		case "table":
			l.fitColumns(v)
		case "tree":
			if types, ok := l.typesOf(v.Select); ok {
				l.fitPath(v, "follow", v.FollowLinks, types, l.selectorWords(v.Select), "select")
			}
		case "matrix":
			l.fitMatrix(v)
		}
	}
}

// gitFolder gives the first folder of a path that is named .git, in any case, as git refuses
// to track any path below such a folder.
// bondstone: REQ-CFG-041
func gitFolder(path string) (dir string, ok bool) {
	parts := strings.Split(path, "/")
	for i := 0; i < len(parts)-1; i++ {
		if strings.EqualFold(parts[i], ".git") {
			return strings.Join(parts[:i+1], "/"), true
		}
	}
	return "", false
}

func (l *loader) unfit(at text.Place, format string, args ...any) {
	l.sink.Invalid(at, diag.ProblemViewFit, format, args...)
}

// typesOf gives the types that a selector names under its own type and role: ok is false when
// it names neither, or when they cannot all be told.
func (l *loader) typesOf(sel *Selector) (types []*Type, ok bool) {
	if sel == nil || len(sel.TypeRefs) == 0 && len(sel.Role) == 0 {
		return nil, false
	}
	for _, r := range sel.TypeRefs {
		t := r.target()
		if t == nil {
			return nil, false
		}
		types = append(types, t)
	}
	if len(sel.Role) > 0 && l.rolesUncertain() {
		return nil, false
	}
	for _, role := range sel.Role {
		holders := l.m.RoleHolders[role]
		if len(holders) == 0 {
			return nil, false
		}
		for _, t := range holders {
			if !containsType(types, t) {
				types = append(types, t)
			}
		}
	}
	return types, true
}

// typeName names a type short, unless that is ambiguous.
func (l *loader) typeName(t *Type) string {
	if len(l.m.Index["type"][t.Name]) > 1 {
		return t.QualifiedName()
	}
	return t.Name
}

func (l *loader) typeList(types []*Type) string {
	names := make([]string, len(types))
	for i, t := range types {
		names[i] = l.typeName(t)
	}
	return strings.Join(names, ", ")
}

// typeWords names some types in a message.
func (l *loader) typeWords(types []*Type) string {
	if len(types) == 1 {
		return "the type " + l.typeList(types)
	}
	return "the types " + l.typeList(types)
}

// selectorWords names the types of a selector as it chooses them: by their names, or as those
// with a role.
func (l *loader) selectorWords(sel *Selector) string {
	var parts []string
	var named []*Type
	for _, r := range sel.TypeRefs {
		if t := r.target(); t != nil {
			named = append(named, t)
		}
	}
	if len(named) > 0 {
		parts = append(parts, l.typeWords(named))
	}
	for _, role := range sel.Role {
		parts = append(parts, "the types with the role "+role+" ("+l.typeList(l.m.RoleHolders[role])+")")
	}
	return strings.Join(parts, ", ")
}

// fitColumns reports each column of a table that none of the types it selects has.
// bondstone: REQ-CFG-041
func (l *loader) fitColumns(v *View) {
	types, ok := l.typesOf(v.Select)
	if !ok {
		return
	}
	any := func(has func(*Type) bool) bool { return slices.ContainsFunc(types, has) }
	subject := yamlx.In("columns", "the view "+v.FullName())
	for i, name := range v.Columns {
		if i >= len(v.ColumnLinks) {
			return
		}
		at, ref := v.ColumnLinks[i].Place, v.ColumnLinks[i]
		lacks := func(why string) {
			l.unfit(at, "%q in %s is a column that none of %s has%s", name, subject, l.selectorWords(v.Select), why)
		}
		const asMember = " as a field, a link from it or an inverse of a link to it; expected a column that one of them has"
		switch v.ColumnKinds[i] {
		case ColumnField:
			if !any(func(t *Type) bool { return t.Fields[name] != nil }) {
				lacks(asMember)
			}
		case ColumnLink:
			resolved := len(ref.Links)+len(ref.Inverses) > 0
			if resolved && !any(func(t *Type) bool { return len(l.reaches(t, ref)) > 0 }) {
				lacks(asMember)
			}
		case ColumnBuiltin:
			switch {
			case name == "status" && !any(func(t *Type) bool { return t.hasStatuses }):
				lacks(", since none has a lifecycle or a derived status")
			case name == "owner" && !any(func(t *Type) bool { return t.Traits.Owned }):
				lacks(", since none is owned")
			case name == "document" && !any(func(t *Type) bool { return t.Kind != DocumentType }):
				lacks(", since none is an item type")
			}
		}
	}
}

// reaches gives the links that a type has under a name, each as the ends it leads to: a link
// that goes from it leads to the types it goes to, and an inverse of a link that goes to it
// leads to those it goes from.
func (l *loader) reaches(t *Type, ref *LinkRef) [][]*Endpoint {
	var out [][]*Endpoint
	for _, lk := range ref.Links {
		if l.m.Allows(lk.From, t) {
			out = append(out, lk.To)
		}
	}
	for _, lk := range ref.Inverses {
		if l.m.Allows(lk.To, t) {
			out = append(out, lk.From)
		}
	}
	return out
}

// fitPath follows the names of follow or path from some types, and reports the first that none
// of the types reached before it has. It gives the types that the last name reaches, and
// whether the whole path could be followed.
// bondstone: REQ-CFG-041
func (l *loader) fitPath(v *View, key string, names []*LinkRef, types []*Type, words, from string) ([]*Type, bool) {
	for i, ref := range names {
		if len(ref.Links)+len(ref.Inverses) == 0 {
			return nil, false
		}
		var next []*Type
		had := false
		for _, t := range types {
			for _, ends := range l.reaches(t, ref) {
				had = true
				for _, reached := range l.typesAt(ends) {
					if !containsType(next, reached) {
						next = append(next, reached)
					}
				}
			}
		}
		if !had {
			which := "which \"" + from + "\" names"
			if i > 0 {
				words, which = l.typeWords(types), "which \""+names[i-1].Text+"\" reaches"
			}
			l.unfit(ref.Place, "%q in %s is no link or inverse of %s, %s; expected a link or inverse that one of them has",
				ref.Text, yamlx.In(key, "the view "+v.FullName()), words, which)
			return nil, false
		}
		// Ends that could not be resolved are reported already.
		if len(next) == 0 {
			return nil, false
		}
		types = next
	}
	return types, len(names) > 0
}

// fitMatrix checks that the path of a matrix leads from its rows to its columns.
// bondstone: REQ-CFG-041
func (l *loader) fitMatrix(v *View) {
	rows, ok := l.typesOf(v.Rows)
	if !ok {
		return
	}
	reached, ok := l.fitPath(v, "path", v.PathLinks, rows, l.selectorWords(v.Rows), "rows")
	if !ok {
		return
	}
	columns, ok := l.typesOf(v.MatrixColumns)
	if !ok || slices.ContainsFunc(reached, func(t *Type) bool { return containsType(columns, t) }) {
		return
	}
	last := v.PathLinks[len(v.PathLinks)-1]
	l.unfit(last.Place, "%q in %s reaches %s, and \"columns\" names %s; expected a path whose last name reaches one of them",
		last.Text, yamlx.In("path", "the view "+v.FullName()), l.typeWords(reached), l.selectorWords(v.MatrixColumns))
}
