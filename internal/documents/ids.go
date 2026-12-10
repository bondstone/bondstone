package documents

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// identify gives the node of a document its id: the one it states, or, without one, the one
// that its place names.
// bondstone: REQ-DOC-006
func (c *checker) identify(d *Document) {
	n := d.Node
	n.IDPlace = text.FileOnly(d.Path)
	_, v := lookup(d.Front, "id")
	if v != nil && v.Kind == yamlx.Scalar && strings.TrimSpace(v.Text) != "" {
		n.ID, n.IDPlace = v.Text, v.Place
		return
	}
	n.ID, _ = d.Type.Path.IDFrom(d.Path, d.Type)
	if v != nil && v.Kind != yamlx.Null {
		c.report(finding{rule: diag.FieldInvalid, at: v.Place, node: n, detail: "id",
			hint: fmt.Sprintf("Write the id as one value that fits %s.", d.Type.ID.Text)},
			"the field \"id\" of %s is %s; expected an id", n.name(), found(v))
		return
	}
	suggest := "an id that fits " + d.Type.ID.Text
	if n.ID != "" {
		suggest = fmt.Sprintf("\"id: %s\"", n.ID)
	}
	c.report(finding{rule: diag.IDMissing, at: text.FileOnly(d.Path), node: n,
		hint: fmt.Sprintf("Add %s to the frontmatter.", suggest)}, "the document has no id")
}

// ids checks the id of every node: that it fits its type, that a document lives where its id
// says, and that no other node has it.
// bondstone: REQ-DOC-006
func (c *checker) ids() {
	for _, n := range c.graph.Nodes {
		if n.ID == "" {
			continue
		}
		c.graph.ByID[n.ID] = append(c.graph.ByID[n.ID], n)
		if !n.Type.Adapted() {
			c.idFormat(n)
		}
		if p := n.Type.Path; !n.Item && slices.Contains(p.Parts, "{id}") && !p.Fits(n.Document.Path, n.ID) {
			want := strings.ReplaceAll(p.Glob.Text, "{id}", n.ID)
			c.report(finding{rule: diag.IDPlace, at: n.IDPlace, node: n,
				hint: fmt.Sprintf("Rename the file to fit %s, or correct the id.", want)},
				"the path of %s must fit %s", n.ID, want)
		}
	}
	for _, n := range c.graph.Nodes {
		same := c.graph.ByID[n.ID]
		if len(same) < 2 {
			continue
		}
		var others []string
		for _, o := range same {
			if o != n {
				others = append(others, at(o.IDPlace))
			}
		}
		c.report(finding{rule: diag.IDDuplicate, at: n.IDPlace, node: n, detail: n.ID,
			hint: fmt.Sprintf("Give each node an id of its own: keep %s for one, and change the others and the links to them.", n.ID)},
			"the id %s is used more than once, also at %s", n.ID, and(others))
	}
}

// idFormat checks that an id fits the pattern of its type, with the values of the fields it
// uses. It is not checked while one of them has no value that can be read.
// bondstone: REQ-DOC-006
func (c *checker) idFormat(n *Node) {
	pattern := n.Type.ID
	value := func(name string) (string, bool) {
		fields := n.Fields
		if field, ok := strings.CutPrefix(name, "document."); ok {
			name, fields = field, n.Document.Node.Fields
		}
		if v := fields[name]; v != nil && v.Kind == yamlx.Scalar {
			return v.Text, true
		}
		return "", false
	}
	if ok, checked := pattern.Match(n.ID, value); ok || !checked {
		return
	}
	var values []string
	for _, name := range pattern.Fields() {
		v, _ := value(name)
		values = append(values, fmt.Sprintf("{%s} is %s", name, v))
	}
	where := ""
	if len(values) > 0 {
		where = ", where " + and(values)
	}
	c.report(finding{rule: diag.IDFormat, at: n.IDPlace, node: n,
		hint: fmt.Sprintf("Give %s an id that fits %s, and correct the links to it.", n.ID, pattern.Text)},
		"%s does not fit the id pattern %s%s", n.ID, pattern.Text, where)
}

// at writes a place as diagnostics do.
func at(p text.Place) string {
	if !p.HasLine() {
		return p.File
	}
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Column)
}
