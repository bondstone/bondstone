package documents

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/markdown"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// readToolFile reads a file in the place of an adapter's type, and says whether it was one. A
// file whose path fits the places of more than one type is reported and not loaded; a file
// that fits one goes to the reader of a tool's files and never to load, so that nothing of a
// pack's documents is checked of it. The checks that every file has, a symbolic link, a read
// error, a generated file and the encoding, were made before.
// bondstone: REQ-ADP-003, REQ-DOC-004, REQ-DOC-005
func (c *checker) readToolFile(path string, src *text.Source) bool {
	types := c.toolTypesAt(path)
	switch len(types) {
	case 0:
		return false
	case 1:
		c.readTool(path, src, types[0])
		return true
	}
	names := c.typeNames(types)
	c.report(finding{rule: diag.DocumentAmbiguousType, at: text.FileOnly(path),
		hint: "Change the path of one of the types, so that no file lies in both places, or use only one of the adapters."},
		"%s lies in the place of %s, of more than one adapter; expected the place of one type", path, and(names))
	c.notLoaded(path, nil, nil, -1)
	return true
}

// readTool reads one file of a tool as a document of an adapter's type: its frontmatter, only
// when the first line is ---, and then its id, title, status and links, as the type says, and
// nothing else. It has no fields, no sections and no items.
// bondstone: REQ-ADP-008, REQ-DOC-004
func (c *checker) readTool(path string, src *text.Source, t *config.Type) {
	d := &Document{Path: path, Source: src}
	if src.Line(1) == "---" {
		front, body, ok := c.frontmatter(src)
		if !ok {
			c.notLoaded(path, nil, nil, -1)
			return
		}
		d.Front, d.BodyStart = front, body
	}
	c.add(d, t)
	n := d.Node
	c.toolID(n, t)
	c.toolTitle(n, t)
	c.toolStatus(n, t)
	c.toolLinks(n, t)
}

// toolID gives a tool's file the id that its place names, whatever its frontmatter says. An id
// that the type's id pattern does not fit is reported, and the file keeps it.
// bondstone: REQ-ADP-004
func (c *checker) toolID(n *Node, t *config.Type) {
	d := n.Document
	n.ID, _ = t.Path.Match(d.Path)
	n.IDPlace = text.FileOnly(d.Path)
	if t.ID == nil || n.ID == "" {
		return
	}
	none := func(string) (string, bool) { return "", false }
	if ok, checked := t.ID.Match(n.ID, none); ok || !checked {
		return
	}
	c.report(finding{rule: diag.IDFormat, at: n.IDPlace, node: n,
		hint: fmt.Sprintf("Rename %s with the tool's own commands so that the part of its path that is its id fits %s, and correct the links to it.",
			d.Path, t.ID.Text)},
		"%s does not fit the id pattern %s", n.ID, t.ID.Text)
}

// toolTitle gives a tool's file its title: the text of a top-level key of its frontmatter, or
// the first group of the type's pattern in the first heading of the type's level whose text the
// pattern matches. A file in which none is found has no title, which is not reported.
// bondstone: REQ-ADP-005
func (c *checker) toolTitle(n *Node, t *config.Type) {
	r, d := t.Reading, n.Document
	switch {
	case r.TitleKey != "":
		if _, v := lookup(d.Front, r.TitleKey); v != nil && v.Kind == yamlx.Scalar && strings.TrimSpace(v.Text) != "" {
			n.Title = v.Text
		}
	case r.TitlePattern != nil:
		n.Title = titleFromHeading(d.blocks(), r.TitleLevel, r.TitlePattern)
	}
}

// titleFromHeading gives the first group of the pattern in the first heading of a level whose
// text the pattern matches, among the top-level blocks of a body, or none.
// bondstone: REQ-ADP-005
func titleFromHeading(body markdown.Doc, level int, re *regexp.Regexp) string {
	for _, b := range body.Blocks {
		if b.Kind != markdown.Heading || b.Level != level {
			continue
		}
		if m := re.FindStringSubmatch(b.Text); len(m) > 1 {
			return m[1]
		}
	}
	return ""
}

// toolStatus gives a tool's file the status that its frontmatter holds under the type's key,
// when it is one of the statuses of the type's lifecycle; any other value is reported, and the
// file has none then, as it has none when the key is missing. A status that follows from files
// is given to every document that has one, as for every type.
// bondstone: REQ-ADP-006, REQ-DOC-007
func (c *checker) toolStatus(n *Node, t *config.Type) {
	key := t.Reading.StatusKey
	if key == "" {
		return
	}
	_, v := lookup(n.Document.Front, key)
	if v == nil || v.Kind == yamlx.Null || (v.Kind == yamlx.Scalar && v.Text == "") {
		return
	}
	statuses := strings.Join(t.Statuses, ", ")
	if v.Kind != yamlx.Scalar || !contains(t.Statuses, v.Text) {
		c.report(finding{rule: diag.FieldInvalid, at: v.Place, node: n, detail: "status",
			hint: fmt.Sprintf("Set the status with the tool, to one of %s, or add the status to the adapter's lifecycle.", statuses)},
			"the field \"status\" of %s is %s; expected one of %s", n.name(), found(v), statuses)
		return
	}
	n.Status, n.StatusKnown, n.StatusPlace = v.Text, true, v.Place
}

// toolLinks reads the links of a tool's file where the type says: the top-level keys of the
// frontmatter that name a link from the type, and no other key; or every key of the map under
// one key, where a key that names no link and a value that is no map are reported. The checks
// of every node's links then run on what it reads.
// bondstone: REQ-ADP-007, REQ-DOC-011
func (c *checker) toolLinks(n *Node, t *config.Type) {
	r, d := t.Reading, n.Document
	switch {
	case r.LinksInFront && d.Front != nil:
		for _, p := range d.Front.Pairs {
			if p.Key.Kind == yamlx.Scalar && c.isLink(t, p.Key.Text) {
				n.written = append(n.written, p)
			}
		}
	case r.LinksKey != "":
		_, v := lookup(d.Front, r.LinksKey)
		switch {
		case v == nil || v.Kind == yamlx.Null:
		case v.Kind != yamlx.Mapping:
			c.report(finding{rule: diag.FieldInvalid, at: v.Place, node: n, detail: r.LinksKey,
				hint: fmt.Sprintf("Write %s as a map, such as %s: {delivers: [REQ-…]}.", r.LinksKey, r.LinksKey)},
				"%s of %s is %s; expected a map from link names to ids", r.LinksKey, n.name(), found(v))
		default:
			for _, p := range v.Pairs {
				switch {
				case p.Key.Kind != yamlx.Scalar:
				case c.isLink(t, p.Key.Text):
					n.written = append(n.written, p)
				default:
					c.unknownToolLink(n, p)
				}
			}
		}
	}
}

// unknownToolLink reports a key under a tool's map of links that names no link from its type,
// listing the links from the type.
// bondstone: REQ-ADP-007, REQ-DOC-007
func (c *checker) unknownToolLink(n *Node, p yamlx.Pair) {
	t, key := n.Type, p.Key.Text
	var names []string
	for _, lk := range c.model.LinksFrom(t) {
		if name := c.linkName(t, lk); !contains(names, name) {
			names = append(names, name)
		}
	}
	has := "no links"
	if len(names) > 0 {
		has = strings.Join(names, ", ")
	}
	c.report(finding{rule: diag.FieldUnknown, at: p.Key.Place, node: n, detail: key,
		hint: fmt.Sprintf("Correct %q to a field or link of %s, or remove it.", key, t.Name)},
		"%q is no link from %s; it has %s", key, t.Name, has)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
