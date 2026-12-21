package documents

import (
	"fmt"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/markdown"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// read reads one document, and adds it to the graph when it can be loaded as a type.
func (c *checker) read(path string) {
	// A symbolic link is never followed.
	// bondstone: REQ-DOC-002
	if c.repo.Files[path].Symlink {
		c.report(finding{rule: diag.DocumentUnreadable, at: text.FileOnly(path),
			hint: "Replace the symbolic link with the document itself, or list it under not-documents in the profile."},
			"%s is a symbolic link, which bondstone does not follow", path)
		c.notLoaded(path, nil, nil, -1)
		return
	}
	b, err := c.repo.Read(path)
	if err != nil {
		c.report(finding{rule: diag.DocumentUnreadable, at: text.FileOnly(path),
			hint: "Make the file readable, or remove it from the repository."}, "the file cannot be read: %v", err)
		c.notLoaded(path, nil, nil, -1)
		return
	}
	if generated(b) {
		return
	}
	src, ok := c.source(path, b)
	if !ok {
		c.notLoaded(path, nil, nil, -1)
		return
	}
	if c.readToolFile(path, src) {
		return
	}
	front, body, ok := c.frontmatter(src)
	if !ok {
		c.notLoaded(path, front, src, body)
		return
	}
	c.load(&Document{Path: path, Source: src, Front: front, BodyStart: body})
}

// source reads the bytes of a document as UTF-8 text, without a byte-order mark and with LF
// as its only line ending, so that places do not depend on either.
// bondstone: REQ-DOC-003
func (c *checker) source(path string, b []byte) (*text.Source, bool) {
	src, err := text.NewSource(path, b)
	if err != nil {
		c.report(finding{rule: diag.DocumentUnreadable, at: text.FileOnly(path), hint: "Save the file as UTF-8."},
			"the file is not UTF-8")
		return nil, false
	}
	return src, true
}

// frontmatter reads the YAML mapping between the first line, ---, and the next line ---, and
// gives the offset of the body after it. When it cannot read the frontmatter it still gives
// the offset of the body: 0 for a document without frontmatter, and -1 when the frontmatter
// is not closed, so that the body cannot be told apart.
// bondstone: REQ-DOC-004
func (c *checker) frontmatter(src *text.Source) (front *yamlx.Node, body int, ok bool) {
	if src.Line(1) != "---" {
		c.report(finding{rule: diag.DocumentNoFrontmatter, at: text.FileOnly(src.Path),
			hint: "Start the file with a line ---, the frontmatter with id, type and title, and a line ---, or list the file under not-documents in the profile."},
			"the document does not start with frontmatter, a line that holds only ---")
		return nil, 0, false
	}
	end := 2
	for end <= len(src.LineStarts) && src.Line(end) != "---" {
		end++
	}
	if end > len(src.LineStarts) {
		c.report(finding{rule: diag.DocumentUnreadable, at: src.Place(0),
			hint: "Add a line that holds only --- after the frontmatter."},
			"the frontmatter that starts on line 1 is not closed")
		return nil, -1, false
	}
	body = len(src.Text)
	if end < len(src.LineStarts) {
		body = src.LineStarts[end]
	}
	// The opening line is left blank, so that every line and column is that of the document.
	yaml, err := text.NewSource(src.Path, []byte(src.Text[len("---"):src.LineStarts[end-1]]))
	if err != nil {
		return nil, body, false
	}
	var sink diag.Sink
	doc, parsed := yamlx.Parse(yaml, &sink)
	hint := "Correct the frontmatter at that place: one YAML mapping, with each key once and without anchors, aliases, merge keys or tags."
	for _, d := range sink.Diagnostics() {
		c.report(finding{rule: diag.DocumentUnreadable, at: d.Place, hint: hint}, "%s", d.Message)
	}
	if !parsed {
		return nil, body, false
	}
	if doc.Root.Kind != yamlx.Mapping {
		c.report(finding{rule: diag.DocumentUnreadable, at: doc.Root.Place,
			hint: "Write the frontmatter as keys with their values, such as id and title."},
			"the frontmatter is %s; expected a mapping", found(doc.Root))
		return nil, body, false
	}
	if sink.Len() > 0 {
		return doc.Root, body, false
	}
	return doc.Root, body, true
}

// load tells the type of a document and adds it to the graph, or reports why it cannot.
// bondstone: REQ-DOC-005
func (c *checker) load(d *Document) {
	var places []*config.Type
	for _, t := range c.documentTypes() {
		if t.Path.InPlace(d.Path) {
			places = append(places, t)
		}
	}
	_, stated := lookup(d.Front, "type")
	var t *config.Type
	switch {
	case stated != nil && stated.Kind != yamlx.Null:
		t = c.statedType(d, stated)
	case len(places) == 1:
		t = places[0]
		c.add(d, t)
		c.report(finding{rule: diag.DocumentNoType, at: text.FileOnly(d.Path), node: c.placeNode(d, t),
			hint: fmt.Sprintf("Add \"type: %s\" to the frontmatter.", c.typeName(t))},
			"the document states no type; its place implies the type %s", c.typeName(t))
		return
	case len(places) > 1:
		names := c.typeNames(places)
		c.report(finding{rule: diag.DocumentNoType, at: text.FileOnly(d.Path),
			hint: fmt.Sprintf("Add \"type:\" with one of %s to the frontmatter.", strings.Join(names, ", "))},
			"the document states no type, and it is in the place of %s", and(names))
	default:
		c.report(finding{rule: diag.DocumentUntyped, at: text.FileOnly(d.Path),
			hint: "Add the type to the frontmatter and move the file to that type's place, or list the file under not-documents in the profile."},
			"the document states no type and is in the place of no type")
	}
	if t == nil {
		c.notLoaded(d.Path, d.Front, d.Source, d.BodyStart)
		return
	}
	c.add(d, t)
}

// statedType gives the document type that a document states and is in the place of, or
// reports why it is none and gives nil.
// bondstone: REQ-DOC-005
func (c *checker) statedType(d *Document, v *yamlx.Node) *config.Type {
	inUse := strings.Join(c.typeNames(c.documentTypes()), ", ")
	unknown := finding{rule: diag.DocumentUnknownType, at: v.Place,
		hint: fmt.Sprintf("Set type to one of %s, or list the file under not-documents in the profile.", inUse)}
	if v.Kind != yamlx.Scalar {
		c.report(unknown, "type is %s; expected one of the document types in use: %s", found(v), inUse)
		return nil
	}
	t, all := c.model.DocumentType(v.Text)
	switch {
	case len(all) == 0:
		c.report(unknown, "no component in use declares the type %s; the document types in use are %s", v.Text, inUse)
	case len(all) > 1:
		var names []string
		for _, a := range all {
			names = append(names, a.QualifiedName())
		}
		c.report(finding{rule: diag.DocumentAmbiguousType, at: v.Place,
			hint: fmt.Sprintf("Write the type with its component, as one of %s.", strings.Join(names, ", "))},
			"the type name %s is ambiguous between %s", v.Text, and(names))
	case t == nil:
		unknown.hint = "Set type to the type of the document itself; items are headings in a section of their document."
		c.report(unknown, "%s is an item type, not a document type", v.Text)
	case t.Adapted() || !t.Path.InPlace(d.Path):
		// A tool's file is found by its place alone, so no file states its way into an adapter's type.
		c.report(finding{rule: diag.DocumentMisplaced, at: text.FileOnly(d.Path),
			hint: fmt.Sprintf("Move the file to %s, or correct its type.", t.Path.Glob.Text)},
			"the document states the type %s, whose documents live at %s", v.Text, t.Path.Glob.Text)
	default:
		return t
	}
	return nil
}

// add adds a document to the graph as a type.
func (c *checker) add(d *Document, t *config.Type) {
	d.Type = t
	d.Node = &Node{Type: t, Document: d, Fields: map[string]*yamlx.Node{}, Set: map[string]bool{}}
	c.graph.Documents = append(c.graph.Documents, d)
	c.graph.Nodes = append(c.graph.Nodes, d.Node)
}

// placeNode gives a node with the id that a document states or its place names, for a
// problem that is reported before the document is filled.
func (c *checker) placeNode(d *Document, t *config.Type) *Node {
	if _, v := lookup(d.Front, "id"); v != nil && v.Kind == yamlx.Scalar {
		return &Node{ID: v.Text}
	}
	id, _ := t.Path.IDFrom(d.Path, t)
	return &Node{ID: id}
}

// notLoaded notes the ids of a document that is not loaded, the one it states, those that its
// place names and those of the items whose headings its body holds, so that no link to them is
// reported as broken. The body is read from offset body of src, unless that is -1.
// bondstone: REQ-DOC-014
func (c *checker) notLoaded(path string, front *yamlx.Node, src *text.Source, body int) {
	if front != nil {
		if _, v := lookup(front, "id"); v != nil && v.Kind == yamlx.Scalar {
			c.graph.Known[v.Text] = true
		}
	}
	for _, t := range c.documentTypes() {
		if id, ok := t.Path.IDFrom(path, t); ok {
			c.graph.Known[id] = true
		}
	}
	for _, t := range c.toolTypesAt(path) {
		id, _ := t.Path.Match(path)
		c.graph.Known[id] = true
	}
	t := c.typeOf(path, front)
	if src == nil || body < 0 || t == nil {
		return
	}
	c.itemHeadings(t, markdown.Parse(src.Text[body:]), func(_ int, it *config.Type, id string, _ []*config.Type) {
		if it != nil {
			c.graph.Known[id] = true
		}
	})
}

// typeOf gives the type of a document that is not loaded, for reading its items: the one it
// states, when that is a document type in use, or else the only type whose place it is in.
// bondstone: REQ-DOC-014
func (c *checker) typeOf(path string, front *yamlx.Node) *config.Type {
	if _, v := lookup(front, "type"); v != nil && v.Kind == yamlx.Scalar {
		if t, _ := c.model.DocumentType(v.Text); t != nil {
			return t
		}
	}
	var places []*config.Type
	for _, t := range c.documentTypes() {
		if t.Path.InPlace(path) {
			places = append(places, t)
		}
	}
	if len(places) == 1 {
		return places[0]
	}
	return nil
}

// typeName names a type as a document may state it: short, unless that is ambiguous.
func (c *checker) typeName(t *config.Type) string {
	if len(c.model.Index["type"][t.Name]) > 1 {
		return t.QualifiedName()
	}
	return t.Name
}

func (c *checker) typeNames(types []*config.Type) []string {
	var out []string
	for _, t := range types {
		out = append(out, c.typeName(t))
	}
	return out
}

// lookup gives a key of a mapping and its value, or nils.
func lookup(m *yamlx.Node, key string) (k, v *yamlx.Node) {
	if m == nil {
		return nil, nil
	}
	for _, p := range m.Pairs {
		if p.Key.Kind == yamlx.Scalar && p.Key.Text == key {
			return p.Key, p.Value
		}
	}
	return nil, nil
}

// found says what a value holds, for messages.
func found(v *yamlx.Node) string {
	switch v.Kind {
	case yamlx.Null:
		return "empty"
	case yamlx.Sequence:
		return "a list"
	case yamlx.Mapping:
		return "a map"
	}
	return fmt.Sprintf("%q", v.Text)
}
