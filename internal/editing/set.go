package editing

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
)

// checkText refuses a value that is not UTF-8, in which every document and the profile are
// written, or that holds a line break or another control character, which cannot be written
// into one line of YAML, naming the option that gave it.
// bondstone: REQ-EDT-002
func checkText(option, value string) *Refusal {
	option = strings.ToValidUTF8(option, "�")
	if !utf8.ValidString(value) {
		return refuse("Give "+option+" in UTF-8; documents and the profile are UTF-8.", "the %s is not UTF-8", option)
	}
	for _, r := range value {
		switch {
		case r == '\n' || r == '\r' || r == ' ' || r == ' ':
			return refuse("Give "+option+" on one line; a value is written into one line of YAML.", "the %s holds a line break", option)
		case unicode.IsControl(r):
			return refuse("Remove it from "+option+".", "the %s holds the control character U+%04X", option, r)
		}
	}
	return nil
}

// given is a field or a link that --set gives, with its values in the order given.
type given struct {
	key    string // as first written
	field  *config.Field
	link   *config.Link
	values []string
}

// reserved are the keys that every document has, which --set does not give.
var reserved = []string{"id", "type", "title", "status", "owner"}

// setValues reads each --set <key>=<value>, split at the first =, as a field of the type or a
// link from it, a key given more than once giving a list in the order given, and refuses what
// cannot be taken. It gives them in the order in which their keys were first given.
// bondstone: REQ-EDT-008
func setValues(m *config.Model, g *documents.Graph, t *config.Type, args []string) ([]*given, *Refusal) {
	var out []*given
	for _, arg := range args {
		key, value, ok := strings.Cut(arg, "=")
		if no := checkText("--set "+key, key+value); no != nil {
			return nil, no
		}
		if !ok || key == "" {
			return nil, refuse("Write it as --set <key>=<value>.", "--set %s is not <key>=<value>", arg)
		}
		if slices.Contains(reserved, key) {
			return nil, refuse("Give the title as an argument, and the status and the owner with --status and --owner; the id and the type are filled in.",
				"%s is not given with --set", key)
		}
		one := &given{key: key, field: t.Fields[key]}
		if one.field == nil {
			one.link = linkNamed(m, t, key)
		}
		if one.field == nil && one.link == nil {
			return nil, unknownKey(m, t, key)
		}
		if i := slices.IndexFunc(out, func(o *given) bool { return o.field == one.field && o.link == one.link }); i >= 0 {
			one = out[i]
		} else {
			out = append(out, one)
		}
		one.values = append(one.values, value)
	}
	for _, o := range out {
		switch {
		case o.field != nil && !o.field.Many && len(o.values) > 1:
			return nil, refuse("Give --set "+o.key+" once.", "the field %s of %s holds one value, and --set %s was given %d times",
				o.key, typeName(m, t), o.key, len(o.values))
		case o.link != nil:
			for _, id := range o.values {
				if len(g.ByID[id]) == 0 {
					return nil, refuse("Give the id of an existing node; bondstone check lists what is there.", "%s, given under %s, names no node", id, o.key)
				}
			}
		}
	}
	return out, needed(m, t, out)
}

// notReplaced refuses a new document that names, under the link of its type's trait
// supersedable, a document that does not have the trait's status yet: bondstone supersede
// replaces it, which also gives it that status and moves the links to it. A document that has
// that status already may be named, by the successor that it lacks.
// bondstone: REQ-EDT-008
func notReplaced(t *config.Type, g *documents.Graph, values []*given) *Refusal {
	link := replacementLink(t)
	if link == nil {
		return nil
	}
	status := t.Traits.Supersedable.Status
	for _, o := range values {
		if o.link != link {
			continue
		}
		for _, id := range o.values {
			if n := g.ByID[id][0]; n.StatusKnown && n.Status == status {
				continue
			}
			return refuse("Run bondstone supersede "+id+" <title> instead: it creates the successor, names "+id+" under "+o.key+
				", gives it the status "+status+" and moves the links to it.",
				"%s is not %s yet, so bondstone supersede replaces it, not bondstone new", id, status)
		}
	}
	return nil
}

// needed refuses a new document that lacks a required field without a default, or a link that
// needs a target.
// bondstone: REQ-EDT-008
func needed(m *config.Model, t *config.Type, values []*given) *Refusal {
	count := func(field *config.Field, link *config.Link) int {
		for _, o := range values {
			if o.field == field && o.link == link {
				return len(o.values)
			}
		}
		return 0
	}
	for _, name := range t.FieldOrder {
		if f := t.Fields[name]; f.Required && len(f.Default) == 0 && count(f, nil) == 0 {
			return refuse("Give it with --set "+name+"=<value>; bondstone explain "+typeName(m, t)+" says what it means.",
				"the type %s needs the field %s, which has no default", typeName(m, t), name)
		}
	}
	for _, lk := range m.LinksFrom(t) {
		if lk.Min != nil && count(nil, lk) < *lk.Min {
			name := linkName(m, t, lk)
			targets := "targets"
			if *lk.Min == 1 {
				targets = "target"
			}
			return refuse("Give it with --set "+name+"=<id>, once per target.",
				"the type %s needs at least %d %s under %s", typeName(m, t), *lk.Min, targets, name)
		}
	}
	return nil
}

// linkNamed gives the one link from a type that a key names, by short or qualified name, or nil.
func linkNamed(m *config.Model, t *config.Type, key string) *config.Link {
	var found []*config.Link
	for _, lk := range m.LinksFrom(t) {
		if lk.Name == key || lk.QualifiedName() == key {
			found = append(found, lk)
		}
	}
	if len(found) != 1 {
		return nil
	}
	return found[0]
}

// linkName names a link as a node of a type may write it: short, unless that is ambiguous.
func linkName(m *config.Model, t *config.Type, lk *config.Link) string {
	if linkNamed(m, t, lk.Name) == nil {
		return lk.QualifiedName()
	}
	return lk.Name
}

// unknownKey says that a key is no field and no link of a type, with those it has.
// bondstone: REQ-EDT-008
func unknownKey(m *config.Model, t *config.Type, key string) *Refusal {
	var links []string
	for _, lk := range m.LinksFrom(t) {
		links = append(links, linkName(m, t, lk))
	}
	fields, linked := and(t.FieldOrder), and(links)
	if fields == "" {
		fields = "none"
	}
	if linked == "" {
		linked = "none"
	}
	return refuse("Give one of them, or bondstone explain "+typeName(m, t)+" says what each means.",
		"%s is no field and no link of %s; its fields are %s and its links %s", key, typeName(m, t), fields, linked)
}
