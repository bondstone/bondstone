package editing

import (
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// newText is what a new document says of itself.
type newText struct {
	id, typeName, title string
	status, owner       string // "" when the type has none
	values              []*given
	date                string // what today stands for
}

// content writes a new document: its frontmatter, id, type, title, status, owner, the fields of
// the type that are given or have a default, in the order of their declaration, and the links
// given, in the order given; then the template of the type, in UTF-8 with LF line endings, no
// byte-order mark and an LF at its end.
// bondstone: REQ-EDT-006, REQ-EDT-010
func content(t *config.Type, d newText, template string) []byte {
	var b strings.Builder
	b.WriteString("---\n")
	line := func(key, value string) { b.WriteString(key + ": " + value + "\n") }
	line("id", yamlx.Write(d.id, false))
	line("type", yamlx.Write(d.typeName, false))
	line("title", yamlx.Write(d.title, false))
	if d.status != "" {
		line("status", yamlx.Write(d.status, false))
	}
	if d.owner != "" {
		line("owner", yamlx.Write(d.owner, false))
	}
	for _, name := range t.FieldOrder {
		f := t.Fields[name]
		values := f.Default
		key := name
		if i := slices.IndexFunc(d.values, func(o *given) bool { return o.field == f }); i >= 0 {
			values, key = d.values[i].values, d.values[i].key
		} else {
			values = slices.Clone(values)
			for j, v := range values {
				if v == "today" && f.Type == "date" {
					values[j] = d.date
				}
			}
		}
		switch {
		case len(values) == 0:
		case f.Many:
			line(key, yamlx.WriteList(values))
		default:
			line(key, yamlx.Write(values[0], false))
		}
	}
	for _, o := range d.values {
		switch {
		case o.link == nil:
		case len(o.values) > 1:
			line(o.key, yamlx.WriteList(o.values))
		default:
			line(o.key, yamlx.Write(o.values[0], false))
		}
	}
	b.WriteString("---\n")
	b.WriteString(template)
	return []byte(strings.TrimRight(b.String(), "\n") + "\n")
}
