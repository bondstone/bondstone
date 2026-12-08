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
	body := d.Source.Text[d.BodyStart:]
	for _, name := range d.Type.Sections {
		present, filled := false, false
		for i, b := range d.body.Blocks {
			if b.Kind != markdown.Heading || b.Level != 2 || b.Text != name {
				continue
			}
			present = true
			end := len(body)
			for _, next := range d.body.Blocks[i+1:] {
				if next.Kind == markdown.Heading && next.Level <= 2 {
					end = next.Start
					break
				}
			}
			filled = filled || strings.TrimSpace(body[b.End:end]) != ""
		}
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

// placeholders reports each placeholder of the body outside code, from {{ to the next }}: a
// warning while the document is in the first status of its lifecycle, an error otherwise.
// bondstone: REQ-DOC-010
func (c *checker) placeholders(d *Document) {
	// Code is blanked, so that neither end of a placeholder is found in it.
	body := []byte(d.Source.Text[d.BodyStart:])
	for _, r := range d.body.Code {
		for i := r.Start; i < r.End; i++ {
			body[i] = ' '
		}
	}
	n := d.Node
	severity, hint := diag.Error, "Replace the placeholder with the text it asks for."
	if first := d.Type.FirstStatus(); first != "" && n.StatusKnown && n.Status == first {
		severity = diag.Warn
		hint = fmt.Sprintf("Replace the placeholder with the text it asks for; it becomes an error once %s leaves the status %s.", n.name(), first)
	}
	rest := string(body)
	for offset := d.BodyStart; ; {
		open := strings.Index(rest, "{{")
		if open < 0 {
			return
		}
		length := strings.Index(rest[open+2:], "}}")
		if length < 0 {
			return
		}
		c.reportAs(severity, finding{rule: diag.DocumentPlaceholder, at: d.Source.Place(offset + open), node: n, hint: hint},
			"a placeholder is left in %s", n.name())
		next := open + 2 + length + 2
		rest, offset = rest[next:], offset+next
	}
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
