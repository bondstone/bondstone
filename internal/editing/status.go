package editing

import (
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Status gives the document or the item with an id the status to, one step of its lifecycle.
// bondstone: REQ-EDT-012, REQ-EDT-020
func Status(r *repo.Repo, m *config.Model, g *documents.Graph, id, to string) (*Plan, *Refusal) {
	n, no := nodeNamed(g, id)
	if no != nil {
		return nil, no
	}
	if no := writable(m, n, to); no != nil {
		return nil, no
	}
	step := &diag.StatusStep{Node: id, File: n.Document.Path, From: n.Status, To: to}
	plan := &Plan{Part: diag.EditPart{Status: step, Line: diag.StatusLine(step)}}
	if n.Status == to && n.StatusKnown {
		plan.Unchanged = true
		return plan, nil
	}
	if no := mayStep(m, n, to); no != nil {
		return nil, no
	}
	eds := newEditors(r)
	if no := writeStatus(eds, n, to); no != nil {
		return nil, no
	}
	plan.Edited = eds.files()
	return plan, nil
}

// writable refuses a node whose status bondstone does not write, and a status that its
// lifecycle does not have.
// bondstone: REQ-EDT-012
func writable(m *config.Model, n *documents.Node, to string) *Refusal {
	t := n.Type
	var why []string
	hint := "Change the files that it is derived from."
	if len(t.Traits.DerivedStatus) > 0 {
		why = append(why, "the status of "+n.ID+" is derived from its files")
	}
	if t.Adapted() {
		why = append(why, n.ID+" is a file of "+toolOf(t)+", which bondstone does not write")
		hint = "Change it with that tool."
	}
	if len(why) > 0 {
		return refuse(hint, "%s", strings.Join(why, ", and "))
	}
	lc := t.Traits.Lifecycle
	if lc == nil {
		return refuse("Only nodes of a type with a lifecycle have a status.",
			"%s has no lifecycle, so %s has no status to change", typeName(m, t), n.ID)
	}
	if !slices.Contains(lc.Statuses, to) {
		return refuse("Give one of them.", "%s is no status of %s; its statuses are %s", to, typeName(m, t), and(lc.Statuses))
	}
	return nil
}

// toolOf names the tool whose files a type of an adapter reads.
func toolOf(t *config.Type) string {
	if t.Pack.Tool != nil {
		return t.Pack.Tool.Name
	}
	return "the adapter " + t.Pack.Name
}

// mayStep refuses a step to a status that the node may not take: its document is immutable and
// keeps its status, or its lifecycle has no such step. A node whose status is not written may
// take a status that a new node may start with.
// bondstone: REQ-EDT-012
func mayStep(m *config.Model, n *documents.Node, to string) *Refusal {
	if no := immutable(n); no != nil {
		return no
	}
	lc := n.Type.Traits.Lifecycle
	if !n.StatusKnown || n.Status == "" {
		start := lc.New
		if len(start) == 0 {
			start = []string{n.Type.FirstStatus()}
		}
		if !slices.Contains(start, to) {
			return refuse("Give it one of them first; one run takes one step.", "%s has no status, and it may start only as %s", n.ID, or(start))
		}
		return nil
	}
	from := n.Status
	if lc.Allows(from, to) {
		return nil
	}
	next := lc.Steps[from]
	if len(next) == 0 {
		return refuse("Leave it as it is; "+from+" is final.", "%s is %s, and its lifecycle allows no step from there", n.ID, from)
	}
	hint := "The steps from " + from + " are " + and(next) + "; one run takes one step."
	if len(next) == 1 {
		hint = "The only step from " + from + " is " + next[0] + "; one run takes one step."
	}
	for _, s := range next {
		if reaches(lc, s, to) {
			hint = "Move it with bondstone status " + n.ID + " " + s + " first; " + to + " comes after " + s + "."
			break
		}
	}
	return refuse(hint, "%s is %s, and its lifecycle allows only %s from there", n.ID, from, and(next))
}

// reaches tells whether a chain of steps leads from a status to another.
func reaches(lc *config.Lifecycle, from, to string) bool {
	seen := map[string]bool{}
	for next := []string{from}; len(next) > 0; next = next[1:] {
		for _, s := range lc.Steps[next[0]] {
			if s == to {
				return true
			}
			if !seen[s] {
				seen[s] = true
				next = append(next, s)
			}
		}
	}
	return false
}

// immutable refuses a node whose document is immutable in its status, with a type that does not
// let its status change there.
// bondstone: REQ-EDT-012
func immutable(n *documents.Node) *Refusal {
	doc := n.Document.Node
	im := doc.Type.Traits.Immutable
	if im == nil || !doc.StatusKnown || !slices.Contains(im.Statuses, doc.Status) || slices.Contains(im.Fields, "status") {
		return nil
	}
	hint := "Leave it as it is; its status is history."
	if doc.Type.Traits.Supersedable != nil {
		hint = "Replace it with bondstone supersede " + doc.ID + " <title> if its type allows it."
	}
	if n.Item {
		return refuse(hint, "%s lies in %s, which is immutable while %s, and its status may not change", n.ID, doc.ID, doc.Status)
	}
	return refuse(hint, "%s is immutable while %s, and its status may not change", n.ID, doc.Status)
}

// writeStatus writes a status of a node: in place of the one it writes, or as a new line in its
// frontmatter or its field block.
// bondstone: REQ-EDT-012
func writeStatus(eds *editors, n *documents.Node, to string) *Refusal {
	path := n.Document.Path
	ed, no := eds.of(path)
	if no != nil {
		return no
	}
	eds.changed(path, n.ID)
	line := "status: " + yamlx.Write(to, false)
	if !n.Item {
		return writeFrontStatus(ed, n.Document, to, line)
	}
	below, block := n.FieldBlock()
	for _, l := range block {
		key, value, ok := documents.FieldLine(l.Text)
		if !ok || key != "status" {
			continue
		}
		v := valueAt(ed.Source, l.Start+len(l.Text)-len(value), value)
		return replaceValue(ed, v, to, false, "the status of "+n.ID)
	}
	switch {
	case len(block) > 0:
		first, _ := ed.Source.Pos(block[0].Start)
		ed.Insert(first, []string{line})
	case below < len(ed.Source.LineStarts) && strings.TrimSpace(ed.Source.Line(below)) == "":
		ed.Insert(below+1, []string{line, ""})
	default:
		ed.Insert(below, []string{"", line, ""})
	}
	return nil
}

// writeFrontStatus writes the status of a document into its frontmatter: in place of the value
// it has, or as a line below title, or below the last key.
// bondstone: REQ-EDT-012
func writeFrontStatus(ed *text.Editor, d *documents.Document, to, line string) *Refusal {
	after := -1
	for i, p := range d.Front.Pairs {
		switch p.Key.Text {
		case "status":
			if p.Value.Kind == yamlx.Null {
				// A key without a value takes it after its colon.
				from := ed.Source.Offset(p.Key.Place.Line, p.Key.Place.Column)
				colon := from + strings.IndexByte(ed.Source.Text[from:], ':') + 1
				ed.Replace(colon, colon, " "+yamlx.Write(to, false))
				return nil
			}
			return replaceValue(ed, p.Value, to, false, "the status of "+d.Node.ID)
		case "title":
			after = i
		}
	}
	if len(d.Front.Pairs) == 0 {
		ed.Insert(2, []string{line})
		return nil
	}
	if after < 0 {
		after = len(d.Front.Pairs) - 1
	}
	ed.Insert(yamlx.LastLine(ed.Source, d.Front, after)+1, []string{line})
	return nil
}
