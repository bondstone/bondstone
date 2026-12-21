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

// place of the items of a document: a section and the level of their headings.
type itemPlace struct {
	section string
	level   int
}

// items reads the items of a document: in the section of each item type, each heading at the
// level of its pattern that fits it, with what follows up to the next heading of that level or
// higher. A heading there that fits no pattern is reported.
// bondstone: REQ-DOC-009
func (c *checker) items(d *Document) {
	c.itemHeadings(d.Type, d.body, func(i int, t *config.Type, id string, candidates []*config.Type) {
		b := d.body.Blocks[i]
		at := d.Source.Place(d.BodyStart + b.Start)
		if t != nil {
			n := c.item(d, t, id, at, d.body.Blocks[i+1:])
			n.Title = titleOf(t, b.Text)
			n.itemFrom, n.itemTo = d.BodyStart+b.End, d.BodyStart+itemEnd(d.body.Blocks[i+1:], t.Heading.Level, len(d.Source.Text)-d.BodyStart)
			return
		}
		var patterns []string
		for _, t := range candidates {
			patterns = append(patterns, t.Heading.Text)
		}
		c.report(finding{rule: diag.DocumentItemHeading, at: at, node: d.Node,
			hint: fmt.Sprintf("Write the heading as \"%s\", or move it to another level or section.", strings.Join(patterns, "\" or \""))},
			"the heading %q does not fit the pattern %s", b.Text, strings.Join(patterns, " or "))
	})
}

// itemHeadings visits each heading of a body at the level of an item type of a document type,
// in the section of its items: with the item type it fits and the id it names, or with a nil
// type, and with the item types it could have fitted.
// bondstone: REQ-DOC-009
func (c *checker) itemHeadings(doc *config.Type, body markdown.Doc, visit func(i int, t *config.Type, id string, candidates []*config.Type)) {
	var places []itemPlace
	types := map[itemPlace][]*config.Type{}
	for _, t := range c.model.ItemTypesOf(doc) {
		p := itemPlace{t.Section, t.Heading.Level}
		if types[p] == nil {
			places = append(places, p)
		}
		types[p] = append(types[p], t)
	}
	for _, p := range places {
		for _, i := range sectionOf(body, p.section, p.level) {
			b := body.Blocks[i]
			if b.Kind != markdown.Heading || b.Level != p.level {
				continue
			}
			t, id := fitting(types[p], b.Text)
			visit(i, t, id, types[p])
		}
	}
}

// fitting gives the item type whose heading pattern a heading fits, and the id it names:
// {id} stands for text without spaces, {title} for text that is not empty.
// bondstone: REQ-DOC-009
func fitting(types []*config.Type, heading string) (*config.Type, string) {
	for _, t := range types {
		re := headingRegexp(t)
		if m := re.FindStringSubmatch(heading); m != nil {
			return t, m[re.SubexpIndex("id")]
		}
	}
	return nil, ""
}

// headingRegexp gives the expression that the heading pattern of an item type stands for.
func headingRegexp(t *config.Type) *regexp.Regexp {
	expr := "(?s)^"
	for _, part := range t.Heading.Parts {
		switch part {
		case "{id}":
			expr += `(?P<id>\S+)`
		case "{title}":
			expr += "(?P<title>.+)"
		default:
			expr += regexp.QuoteMeta(part)
		}
	}
	return regexp.MustCompile(expr + "$")
}

// item adds one item, with its field block; rest is the blocks after its heading.
func (c *checker) item(d *Document, t *config.Type, id string, heading text.Place, rest []markdown.Block) *Node {
	n := &Node{ID: id, IDPlace: heading, Type: t, Document: d, Item: true, Heading: heading,
		StatusPlace: heading, Fields: map[string]*yamlx.Node{}, Set: map[string]bool{}}
	d.Items = append(d.Items, n)
	c.graph.Nodes = append(c.graph.Nodes, n)
	// The field block is the paragraph directly after the heading, if that is one.
	// bondstone: REQ-DOC-009
	var written map[string]bool
	if len(rest) > 0 && rest[0].Kind == markdown.Paragraph {
		written = c.fieldBlock(n, rest[0].Lines)
	}
	// An item without a status has the default of its type.
	// bondstone: REQ-DOC-009
	if lc := t.Traits.Lifecycle; lc != nil && !written["status"] {
		if lc.Default != "" {
			n.Status, n.StatusKnown = lc.Default, true
		} else {
			c.missingField(n, "status")
		}
	}
	// bondstone: REQ-DOC-009
	for _, name := range t.FieldOrder {
		if t.Fields[name].Required && !written[name] {
			c.missingField(n, name)
		}
	}
	return n
}

// itemEnd gives the offset in the body where an item ends: at the next heading of its level or
// higher, or at the end of the body.
func itemEnd(rest []markdown.Block, level, end int) int {
	for _, b := range rest {
		if b.Kind == markdown.Heading && b.Level <= level {
			return b.Start
		}
	}
	return end
}

// titleOf gives the title that a heading holds, by the pattern of the item type: the text
// that {title} stands for, or nothing when the pattern has no {title}.
func titleOf(t *config.Type, heading string) string {
	re := headingRegexp(t)
	if m := re.FindStringSubmatch(heading); m != nil && re.SubexpIndex("title") >= 0 {
		return m[re.SubexpIndex("title")]
	}
	return ""
}

var (
	fieldBlockRe = regexp.MustCompile(`^[a-z][a-z0-9-]*(/[a-z][a-z0-9-]*)?: `)
	fieldLineRe  = regexp.MustCompile(`^([^:\s]+): (.+)$`)
)

// fieldBlock reads the paragraph directly after the heading of an item as its field block,
// when its first line starts with a key: every line is key: value, each value read as in
// frontmatter. It gives the keys that the block writes with a value.
// bondstone: REQ-DOC-009
func (c *checker) fieldBlock(n *Node, lines []markdown.Line) map[string]bool {
	if len(lines) == 0 || !fieldBlockRe.MatchString(lines[0].Text) {
		return nil
	}
	d := n.Document
	written, seen := map[string]bool{}, map[string]bool{}
	for _, line := range lines {
		start := d.BodyStart + line.Start
		m := fieldLineRe.FindStringSubmatch(line.Text)
		if m == nil {
			c.report(finding{rule: diag.FieldInvalid, at: d.Source.Place(start), node: n, detail: line.Text,
				hint: "Write the line as \"key: value\", or leave a blank line between the field block and the text."},
				"the line %q in the field block of %s is not \"key: value\"", line.Text, n.name())
			continue
		}
		key := &yamlx.Node{Kind: yamlx.Scalar, Text: m[1], Place: d.Source.Place(start)}
		value, ok := c.fieldValue(n, m[1], d.Source.Place(start+len(line.Text)-len(m[2])), m[2])
		if seen[m[1]] {
			c.report(finding{rule: diag.FieldInvalid, at: key.Place, node: n, detail: m[1],
				hint: fmt.Sprintf("Keep one line %q in the field block.", m[1])},
				"the field block of %s writes %q twice", n.name(), m[1])
			continue
		}
		seen[m[1]] = true
		n.Set[m[1]] = !ok || isSet(value)
		written[m[1]] = !ok || value.Kind != yamlx.Null
		if !ok {
			value = &yamlx.Node{Kind: yamlx.Scalar, Text: m[2]}
		}
		switch {
		case c.isLink(n.Type, m[1]):
			if ok {
				n.written = append(n.written, yamlx.Pair{Key: key, Value: value})
			}
		case m[1] == "title" || !isField(n.Type, m[1]):
			c.unknownField(n, yamlx.Pair{Key: key, Value: value})
		case ok && value.Kind != yamlx.Null:
			c.field(n, m[1], value)
		}
	}
	return written
}

// fieldValue reads the value of one line of a field block as YAML, at its own place, so that a
// list reads as in frontmatter.
// bondstone: REQ-DOC-009
func (c *checker) fieldValue(n *Node, key string, at text.Place, value string) (*yamlx.Node, bool) {
	padded := strings.Repeat("\n", at.Line-1) + strings.Repeat(" ", at.Column-1) + value
	var sink diag.Sink
	var root *yamlx.Node
	if src, err := text.NewSource(at.File, []byte(padded)); err == nil {
		if doc, ok := yamlx.Parse(src, &sink); ok {
			root = doc.Root
		}
	}
	for _, d := range sink.Diagnostics() {
		c.report(finding{rule: diag.FieldInvalid, at: at, node: n, detail: key,
			hint: fmt.Sprintf("Write the value of %q as in frontmatter; quote one that holds \": \" or starts with a special character.", key)},
			"the field %q of %s cannot be read: %s", key, n.name(), strings.Replace(d.Message, "the file", "it", 1))
	}
	return root, root != nil && sink.Len() == 0
}

// FieldBlock gives the number of the first line below the heading of an item, and the lines of
// its field block, each with its offset in the source of its document; none when the item has no
// field block.
func (n *Node) FieldBlock() (below int, lines []markdown.Line) {
	d := n.Document
	below, _ = d.Source.Pos(n.itemFrom)
	// A heading at the end of a file without a line ending has no line below it.
	if n.itemFrom == len(d.Source.Text) && !strings.HasSuffix(d.Source.Text, "\n") {
		below++
	}
	for _, b := range d.blocks().Blocks {
		if d.BodyStart+b.Start < n.itemFrom {
			continue
		}
		if d.BodyStart+b.Start < n.itemTo && b.Kind == markdown.Paragraph && len(b.Lines) > 0 && fieldBlockRe.MatchString(b.Lines[0].Text) {
			for _, l := range b.Lines {
				lines = append(lines, markdown.Line{Start: d.BodyStart + l.Start, Text: l.Text})
			}
		}
		break
	}
	return below, lines
}

// FieldLine splits a line of a field block into its key and its value, as written. ok is false
// for a line that is not key: value.
func FieldLine(line string) (key, value string, ok bool) {
	m := fieldLineRe.FindStringSubmatch(line)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}
