package documents

import (
	"fmt"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/markdown"
	"github.com/bondstone/bondstone/internal/text"
)

// sections requires each section of the type: a level-2 heading with exactly its name,
// followed by something other than blank lines before the next heading of level 1 or 2.
// bondstone: REQ-DOC-008
func (c *checker) sections(d *Document) {
	for _, name := range d.Type.Sections {
		got, present := d.Node.Section(name)
		filled := got != ""
		f := finding{rule: diag.SectionMissing, at: text.FileOnly(d.Path), node: d.Node, detail: name,
			hint: fmt.Sprintf("Add a level-2 heading \"## %s\" to %s, followed by its text.", name, d.Node.name())}
		switch {
		case !present:
			c.report(f, "%s has no section %q", d.Node.name(), name)
		case !filled:
			f.hint = fmt.Sprintf("Write the text of the section \"## %s\" of %s below its heading.", name, d.Node.name())
			c.report(f, "the section %q of %s holds only blank lines", name, d.Node.name())
		}
	}
}

// Text gives the text that a rule reads in a node: a document's body below its frontmatter, or
// an item's lines below its heading up to its end, from the normalised source, in which every
// line ends in LF.
// bondstone: REQ-RUL-011
func (n *Node) Text() string {
	d := n.Document
	if !n.Item {
		return d.Source.Text[d.BodyStart:]
	}
	return d.Source.Text[n.itemFrom:n.itemTo]
}

// Section gives the text of a section of a node, and whether it has one. For a document it is a
// level-2 heading of exactly that text, up to the next heading of level 2 or higher; for an
// item it is a heading deeper than its own, inside it, up to the next heading of the same
// level or higher. Only top-level blocks are headings. A section that holds only blank lines
// is found with empty text; of several of one name the first that holds more is given.
// bondstone: REQ-RUL-010
func (n *Node) Section(name string) (string, bool) {
	d := n.Document
	body := d.Source.Text[d.BodyStart:]
	from, to, min, exact := 0, len(body), 0, 2
	if n.Item {
		from, to = n.itemFrom-d.BodyStart, n.itemTo-d.BodyStart
		min, exact = n.Type.Heading.Level+1, 0
	}
	found, first := false, ""
	blocks := d.blocks().Blocks
	for i, b := range blocks {
		if b.Start < from || b.Start >= to || b.Kind != markdown.Heading || b.Text != name {
			continue
		}
		if (exact > 0 && b.Level != exact) || (exact == 0 && b.Level < min) {
			continue
		}
		end := to
		for _, next := range blocks[i+1:] {
			if next.Start >= to {
				break
			}
			if next.Kind == markdown.Heading && next.Level <= b.Level {
				end = next.Start
				break
			}
		}
		if strings.TrimSpace(body[b.End:end]) != "" {
			return body[b.End:end], true
		}
		if !found {
			found, first = true, ""
		}
	}
	return first, found
}

// placeholders reports each placeholder of the body outside code, from {{ to the next }}: a
// warning while the document is in the first status of its lifecycle, an error otherwise.
// bondstone: REQ-DOC-010
func (c *checker) placeholders(d *Document) {
	n := d.Node
	severity, hint := diag.Error, "Replace the placeholder with the text it asks for."
	if first := d.Type.FirstStatus(); first != "" && n.StatusKnown && n.Status == first {
		severity = diag.Warn
		hint = fmt.Sprintf("Replace the placeholder with the text it asks for; it becomes an error once %s leaves the status %s.", n.name(), first)
	}
	for _, offset := range placeholderOffsets(d.Source.Text[d.BodyStart:], d.body.Code) {
		c.reportAs(severity, finding{rule: diag.DocumentPlaceholder, at: d.Source.Place(d.BodyStart + offset), node: n, hint: hint},
			"a placeholder is left in %s", n.name())
	}
}

// placeholderOffsets gives where each placeholder of a body starts outside code, from {{ to
// the next }}.
// bondstone: REQ-DOC-010
func placeholderOffsets(text string, code []markdown.Range) []int {
	// Code is blanked, so that neither end of a placeholder is found in it.
	body := []byte(text)
	for _, r := range code {
		for i := r.Start; i < r.End; i++ {
			body[i] = ' '
		}
	}
	var out []int
	rest := string(body)
	for offset := 0; ; {
		open := strings.Index(rest, "{{")
		if open < 0 {
			return out
		}
		length := strings.Index(rest[open+2:], "}}")
		if length < 0 {
			return out
		}
		out = append(out, offset+open)
		next := open + 2 + length + 2
		rest, offset = rest[next:], offset+next
	}
}

// Placeholders gives how many placeholders a body holds, as the check of placeholders counts
// them.
func Placeholders(body string) int {
	return len(placeholderOffsets(body, markdown.Parse(body).Code))
}

// sectionOf gives the indexes of the blocks in the level-2 sections with a name. A section
// ends at the next heading of level 1 or 2 that is above its items.
func sectionOf(d markdown.Doc, name string, itemLevel int) []int {
	var out []int
	in := false
	for i, b := range d.Blocks {
		switch {
		case b.Kind == markdown.Heading && b.Level == 2 && b.Text == name:
			in = true
		case b.Kind == markdown.Heading && b.Level <= 2 && b.Level < itemLevel:
			in = false
		case in:
			out = append(out, i)
		}
	}
	return out
}
