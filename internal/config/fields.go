package config

import (
	"strconv"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/pattern"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Field is a field that a type declares.
type Field struct {
	Name        string
	Place       text.Place
	Type        string // text, date, integer, boolean or version
	Required    bool
	Many        bool
	Values      []string
	Pattern     string
	Default     []string
	Description string
}

var fieldKeys = []string{"type", "required", "many", "values", "pattern", "default", "description"}
var fieldTypes = []string{"text", "date", "integer", "boolean", "version"}

// reservedFields are the fields that every document has, or that traits give.
var reservedFields = []string{"id", "type", "title", "status", "owner"}

// readFields reads the fields of a type.
func (l *loader) readFields(t *Type, n *yamlx.Node) {
	m, _ := l.r.Map(n, yamlx.In("fields", t.describe()), nil, nil)
	if m == nil {
		return
	}
	for _, k := range m.Keys() {
		name, _ := l.name(m.Key(k), "field")
		if name == "" {
			continue
		}
		if f := l.readField(t, name, m.Key(k), m.Get(k)); f != nil {
			t.Fields[name] = f
			t.FieldOrder = append(t.FieldOrder, name)
		}
	}
}

// readField reads one field: its type, whether it is required and holds a list, its values,
// its pattern for text, its default and its description. A reserved name is refused.
// bondstone: REQ-CFG-015
func (l *loader) readField(t *Type, name string, key, n *yamlx.Node) *Field {
	for _, r := range reservedFields {
		if name == r {
			l.sink.Invalid(key.Place, diag.ProblemReserved,
				"%q is a reserved field of %s: every document has id, type and title, a type with a lifecycle has status, and an owned type has owner; expected another name",
				name, t.describe())
			return nil
		}
	}
	f := &Field{Name: name, Place: key.Place, Type: "text"}
	where := "the field " + name + " of " + t.describe()
	m, _ := l.r.Map(n, where, fieldKeys, nil)
	if m == nil {
		return f
	}
	typeKnown := true
	if v := m.Get("type"); v != nil {
		s, ok := l.r.Text(v, yamlx.In("type", where))
		switch {
		case !ok:
			typeKnown = false
		case !contains(fieldTypes, s):
			l.sink.Invalid(v.Place, diag.ProblemNotAllowed, "%s is %q; expected one of %s",
				yamlx.In("type", where), s, listOr(fieldTypes))
			typeKnown = false
		default:
			f.Type = s
		}
	}
	if v := m.Get("required"); v != nil {
		f.Required, _ = l.r.Bool(v, yamlx.In("required", where))
	}
	if v := m.Get("many"); v != nil {
		f.Many, _ = l.r.Bool(v, yamlx.In("many", where))
	}
	if v := m.Get("description"); v != nil {
		f.Description, _ = l.r.Text(v, yamlx.In("description", where))
	}
	valuesKnown := true
	if v := m.Get("values"); v != nil {
		items, ok := l.r.List(v, yamlx.In("values", where), "values of the field")
		valuesKnown = ok && typeKnown
		for _, it := range items {
			if s, ok := l.value(it, f.Type, typeKnown, "a value of "+where); ok {
				f.Values = append(f.Values, s)
			} else {
				valuesKnown = false
			}
		}
	}
	if v := m.Get("pattern"); v != nil {
		if typeKnown && f.Type != "text" {
			l.sink.Invalid(m.Key("pattern").Place, diag.ProblemUnknownKey,
				"%s is for text fields only, and the field is %s; expected no pattern", yamlx.In("pattern", where), f.Type)
		} else if s, ok := l.r.Text(v, yamlx.In("pattern", where)); ok {
			f.Pattern = s
			l.regex(v, s, yamlx.In("pattern", where))
		}
	}
	if v := m.Get("default"); v != nil {
		l.fieldDefault(f, v, where, typeKnown, valuesKnown && m.Has("values"))
	}
	return f
}

// fieldDefault reads a default: a value of the field's type, among its values when it has
// them, or today for a date.
// bondstone: REQ-CFG-015
func (l *loader) fieldDefault(f *Field, v *yamlx.Node, where string, typeKnown, checkValues bool) {
	subject := yamlx.In("default", where)
	items := []*yamlx.Node{v}
	if f.Many && v.Kind == yamlx.Sequence {
		items = v.Items
	}
	for _, it := range items {
		if it.Kind == yamlx.Scalar && it.Style == yamlx.Plain && it.Text == "today" {
			if typeKnown && f.Type != "date" {
				l.sink.Invalid(it.Place, diag.ProblemWrongValue,
					"%s is \"today\", which only a date field may have; expected a value of type %s", subject, f.Type)
				continue
			}
			f.Default = append(f.Default, "today")
			continue
		}
		s, ok := l.value(it, f.Type, typeKnown, subject)
		if !ok {
			continue
		}
		if checkValues && !contains(f.Values, s) {
			l.sink.Invalid(it.Place, diag.ProblemNotAllowed, "%s is %q, which is not one of its values; expected one of %s",
				subject, it.Text, listOr(f.Values))
			continue
		}
		f.Default = append(f.Default, s)
	}
}

// value reads a value of a field's type and gives it in a form that compares alike.
// bondstone: REQ-CFG-005
func (l *loader) value(n *yamlx.Node, typ string, typeKnown bool, subject string) (string, bool) {
	if !typeKnown {
		if n.Kind == yamlx.Scalar {
			return n.Text, true
		}
		return "", false
	}
	switch typ {
	case "date":
		return l.r.Date(n, subject)
	case "integer":
		i, ok := l.r.Int(n, subject)
		return strconv.Itoa(i), ok
	case "boolean":
		b, ok := l.r.Bool(n, subject)
		return strconv.FormatBool(b), ok
	case "version":
		v, ok := l.r.Version(n, subject)
		if !ok {
			return "", false
		}
		return v.String(), true
	default:
		return l.r.Text(n, subject)
	}
}

// regex checks a regular expression, reporting it at its place when not every
// implementation reads it alike.
// bondstone: REQ-CFG-024
func (l *loader) regex(n *yamlx.Node, p, subject string) bool {
	if err := pattern.Check(p); err != nil {
		l.sink.Invalid(n.Place, diag.ProblemRegex, "%s is the pattern %q, which %v; expected the syntax that RE2, Go and Rust share", subject, p, err)
		return false
	}
	return true
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
