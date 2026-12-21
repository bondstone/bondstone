package documents

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// fields checks the frontmatter of a document against its type: the fields it asks for, and
// no key but its fields and the links from it.
// bondstone: REQ-DOC-007
func (c *checker) fields(d *Document) {
	n, t := d.Node, d.Type
	for _, p := range d.Front.Pairs {
		key := p.Key.Text
		if p.Key.Kind == yamlx.Scalar && isSet(p.Value) {
			n.Set[key] = true
		}
		switch {
		case p.Key.Kind != yamlx.Scalar:
			c.report(finding{rule: diag.FieldUnknown, at: p.Key.Place, node: n,
				hint: "Write every key of the frontmatter as the name of a field or a link."},
				"a key of %s is %s; expected the name of a field or a link", n.name(), found(p.Key))
		case key == "id" || key == "type":
		case c.isLink(t, key):
			n.written = append(n.written, p)
		case !isField(t, key):
			c.unknownField(n, p)
		case p.Value.Kind != yamlx.Null:
			c.field(n, key, p.Value)
		}
	}
	var required []string
	required = append(required, "title")
	if t.Traits.Lifecycle != nil {
		required = append(required, "status")
		if n.StatusPlace.File == "" {
			n.StatusPlace = n.place()
		}
	}
	if t.Traits.Owned {
		required = append(required, "owner")
	}
	for _, name := range t.FieldOrder {
		if t.Fields[name].Required {
			required = append(required, name)
		}
	}
	for _, name := range required {
		if _, v := lookup(d.Front, name); v == nil || v.Kind == yamlx.Null {
			c.missingField(n, name)
		}
	}
}

// isSet tells whether a value is one: not null, not empty text and not an empty list.
func isSet(v *yamlx.Node) bool {
	switch v.Kind {
	case yamlx.Null:
		return false
	case yamlx.Scalar:
		return v.Text != ""
	case yamlx.Sequence:
		return len(v.Items) > 0
	}
	return true
}

// missingField reports a field that a node lacks, at the file of a document or the heading of
// an item.
// bondstone: REQ-DOC-007
func (c *checker) missingField(n *Node, name string) {
	where := "the frontmatter of " + n.name()
	if n.Item {
		where = "the field block below the heading of " + n.name()
	}
	c.report(finding{rule: diag.FieldMissing, at: n.place(), node: n, detail: name,
		hint: fmt.Sprintf("Add \"%s:\" to %s, with %s.", name, where, expected(n.Type, name))},
		"%s has no field %q", n.name(), name)
}

// isField tells whether a key is a field that the type has, besides id and type.
func isField(t *config.Type, key string) bool {
	switch key {
	case "title":
		return true
	case "status":
		return t.Traits.Lifecycle != nil
	case "owner":
		return t.Traits.Owned
	}
	return t.Fields[key] != nil
}

// field checks a value against what its field expects, and keeps it on the node when it fits.
// bondstone: REQ-DOC-007
func (c *checker) field(n *Node, name string, v *yamlx.Node) {
	f := n.Type.Fields[name]
	if name == "status" {
		n.StatusPlace = v.Place
	}
	values := []*yamlx.Node{v}
	fits := true
	if f != nil && f.Many {
		if v.Kind != yamlx.Sequence {
			c.invalid(n, name, v, expected(n.Type, name))
			return
		}
		values = v.Items
	}
	for _, one := range values {
		if !fitsValue(n.Type, name, one) {
			want := expected(n.Type, name)
			if f != nil && f.Many {
				want = "values of " + strings.TrimPrefix(want, "a list of ")
			} else if one.Kind == yamlx.Sequence {
				want = "one value, " + want
			}
			c.invalid(n, name, one, want)
			fits = false
		}
	}
	if !fits {
		return
	}
	n.Fields[name] = v
	if name == "status" {
		n.Status, n.StatusKnown = v.Text, true
	}
}

// invalid reports a value of a field that does not fit.
func (c *checker) invalid(n *Node, name string, v *yamlx.Node, want string) {
	c.report(finding{rule: diag.FieldInvalid, at: v.Place, node: n, detail: name,
		hint: fmt.Sprintf("Write %q of %s as %s.", name, n.name(), want)},
		"the field %q of %s is %s; expected %s", name, n.name(), found(v), want)
}

// fitsValue tells whether one value is what a field of the type expects.
// bondstone: REQ-DOC-007
func fitsValue(t *config.Type, name string, v *yamlx.Node) bool {
	if v.Kind != yamlx.Scalar {
		return false
	}
	switch name {
	case "title", "owner":
		return strings.TrimSpace(v.Text) != ""
	case "status":
		return slices.Contains(t.Statuses, v.Text)
	}
	f := t.Fields[name]
	r := yamlx.Reader{Sink: &diag.Sink{}}
	canonical, ok := v.Text, true
	switch f.Type {
	case "date":
		ok = yamlx.IsDate(v)
	case "integer":
		var i int
		i, ok = r.Int(v, "")
		canonical = fmt.Sprint(i)
	case "boolean":
		_, ok = r.Bool(v, "")
	case "version":
		_, ok = r.Version(v, "")
	}
	if !ok || (len(f.Values) > 0 && !slices.Contains(f.Values, canonical)) {
		return false
	}
	return f.Pattern == "" || regexp.MustCompile(f.Pattern).MatchString(v.Text)
}

// expected says what a field of a type expects, for messages.
func expected(t *config.Type, name string) string {
	switch name {
	case "title", "owner":
		return "text that is not empty"
	case "status":
		return "one of " + strings.Join(t.Statuses, ", ")
	}
	f := t.Fields[name]
	var one string
	switch {
	case len(f.Values) > 0:
		one = "one of " + strings.Join(f.Values, ", ")
	case f.Pattern != "":
		one = "text that matches " + f.Pattern
	default:
		one = map[string]string{
			"text": "text", "date": "a date YYYY-MM-DD", "integer": "a decimal integer",
			"boolean": "true or false", "version": "a semantic version MAJOR.MINOR.PATCH",
		}[f.Type]
	}
	if f.Many {
		return "a list of " + one
	}
	return one
}

// unknownField reports a key that is no field and no link of a node's type, saying what to
// write instead where it can tell.
// bondstone: REQ-DOC-007
func (c *checker) unknownField(n *Node, p yamlx.Pair) {
	key, t := p.Key.Text, n.Type
	f := finding{rule: diag.FieldUnknown, at: p.Key.Place, node: n, detail: key,
		hint: fmt.Sprintf("Correct %q to a field or link of %s, or remove it.", key, t.Name)}
	if key == "status" && len(t.Traits.DerivedStatus) > 0 {
		f.hint = "Remove status; bondstone derives it from the files of the document's folder."
		c.report(f, "%q is no field of %s, whose status follows from files", key, t.Name)
		return
	}
	for _, lk := range c.model.LinksTo(t) {
		if lk.Inverse != key {
			continue
		}
		sources := []string{"the node that it names"}
		if ids := scalars(p.Value); len(ids) > 0 {
			sources = ids
		}
		write := fmt.Sprintf("write %s: %s in %s instead", lk.Name, n.name(), and(sources))
		f.hint = fmt.Sprintf("Remove %q here, and %s.", key, write)
		c.report(f, "%q is the inverse of the link %s; %s", key, lk.Name, write)
		return
	}
	c.report(f, "%q is no field of %s and no link from it; it has %s", key, t.Name, strings.Join(c.keysOf(n), ", "))
}

// keysOf lists the fields and links that a node may write.
func (c *checker) keysOf(n *Node) []string {
	var out []string
	t := n.Type
	if !n.Item {
		out = append(out, "id", "type", "title")
	}
	if t.Traits.Lifecycle != nil {
		out = append(out, "status")
	}
	if t.Traits.Owned {
		out = append(out, "owner")
	}
	out = append(out, t.FieldOrder...)
	for _, lk := range c.model.LinksFrom(t) {
		if name := c.linkName(t, lk); !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// scalars gives the texts of a value that is one scalar or a list of scalars.
func scalars(v *yamlx.Node) []string {
	switch v.Kind {
	case yamlx.Scalar:
		return []string{v.Text}
	case yamlx.Sequence:
		var out []string
		for _, it := range v.Items {
			if it.Kind == yamlx.Scalar {
				out = append(out, it.Text)
			}
		}
		return out
	}
	return nil
}
