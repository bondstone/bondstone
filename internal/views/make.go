package views

import (
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/rules"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// maker holds what the views of one run read: the model, the graph, the ids that code is
// tagged for, the sources of every link by the id they name, and the anchors of the documents
// read so far.
type maker struct {
	m       *config.Model
	g       *documents.Graph
	tagged  map[string]bool
	sources map[string][]source
	anchors map[*documents.Document]map[int]string
}

// source is a node that names an id under a link.
type source struct {
	link *config.Link
	node *documents.Node
}

// Make makes the text of every view in use, of the components and of the profile, sorted by
// the file each writes. It depends on nothing but the configuration, the graph and the ids
// that code is tagged for.
func Make(m *config.Model, g *documents.Graph, tagged map[string]bool) []Made {
	mk := &maker{m: m, g: g, tagged: tagged, sources: map[string][]source{}, anchors: map[*documents.Document]map[int]string{}}
	for _, n := range g.Nodes {
		if n.ID == "" {
			continue
		}
		for _, use := range n.Links {
			for _, t := range use.Targets {
				mk.sources[t.ID] = append(mk.sources[t.ID], source{use.Link, n})
			}
		}
	}
	var out []Made
	for _, v := range inUse(m) {
		var layout []string
		switch v.Layout {
		case "table":
			layout = mk.table(v)
		case "tree":
			layout = mk.tree(v)
		case "matrix":
			layout = mk.matrix(v)
		}
		out = append(out, Made{View: v, Name: v.FullName(), File: v.File.Text, Text: frame(v, layout)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].File < out[j].File })
	return out
}

// inUse lists the views of the components in use and of the profile.
func inUse(m *config.Model) []*config.View {
	var out []*config.View
	for _, kind := range []map[string]*config.Component{m.Packs, m.Bridges, m.Adapters} {
		for _, c := range kind {
			for _, v := range c.Views {
				out = append(out, v)
			}
		}
	}
	if m.Profile != nil {
		for _, v := range m.Profile.Views {
			out = append(out, v)
		}
	}
	return out
}

// frame writes the lines that every view has around those of its layout, each ending in LF:
// the line that says it is generated, a blank line, and its title when it has one.
// bondstone: REQ-VEW-002
func frame(v *config.View, layout []string) string {
	lines := []string{text.GeneratedLine(v.FullName()), ""}
	if v.Title != "" {
		lines = append(lines, "# "+written(v.Title), "")
	}
	return strings.Join(append(lines, layout...), "\n") + "\n"
}

var oneLine = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ", "|", `\|`)

// written writes a value as a view holds it: every line break as one space and every | as \|,
// so that it stays in its cell.
// bondstone: REQ-VEW-002
func written(s string) string { return oneLine.Replace(s) }

// fieldValue writes the value of a field: a list as its values joined by commas in the order
// written, and nothing for a field that the node does not have.
// bondstone: REQ-VEW-002
func fieldValue(v *yamlx.Node) string {
	switch {
	case v == nil:
		return ""
	case v.Kind == yamlx.Scalar:
		return written(v.Text)
	case v.Kind == yamlx.Sequence:
		var out []string
		for _, it := range v.Items {
			if it.Kind == yamlx.Scalar {
				out = append(out, written(it.Text))
			}
		}
		return strings.Join(out, ", ")
	}
	return ""
}

// selected gives the nodes that a selector matches. A node without an id is in no view.
func (mk *maker) selected(sel *config.Selector) []*documents.Node {
	var out []*documents.Node
	for _, n := range mk.g.Nodes {
		if n.ID != "" && rules.Match(mk.m, mk.tagged, sel, n) {
			out = append(out, n)
		}
	}
	return out
}

// node gives the first node that has an id, by path and then by line, or nil.
func (mk *maker) node(id string) *documents.Node {
	var first *documents.Node
	for _, n := range mk.g.ByID[id] {
		if first == nil || n.Document.Path < first.Document.Path ||
			n.Document.Path == first.Document.Path && n.Heading.Line < first.Heading.Line {
			first = n
		}
	}
	return first
}

// reached gives the ids that a node reaches by a name: the targets it names under a link,
// those that name no node included, and the nodes that name it under an inverse, each once
// and in ascending order.
// bondstone: REQ-VEW-003
func (mk *maker) reached(n *documents.Node, ref *config.LinkRef) []string {
	var out []string
	seen := map[string]bool{}
	add := func(id string) {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, use := range n.Links {
		if slices.Contains(ref.Links, use.Link) {
			for _, t := range use.Targets {
				add(t.ID)
			}
		}
	}
	for _, s := range mk.sources[n.ID] {
		if slices.Contains(ref.Inverses, s.link) {
			add(s.node.ID)
		}
	}
	return ascending(out)
}

// table lays out a table: a header, a line below it, and one row for each node that the view
// selects.
// bondstone: REQ-VEW-003
func (mk *maker) table(v *config.View) []string {
	headers := make([]string, len(v.Columns))
	for i, c := range v.Columns {
		headers[i] = columnHeader(c)
	}
	lines := []string{row(headers), "|" + strings.Repeat(" --- |", len(v.Columns))}
	for _, n := range inOrder(mk.selected(v.Select), v.Reverse) {
		cells := make([]string, len(v.Columns))
		for i := range v.Columns {
			cells[i] = mk.cell(v, i, n)
		}
		lines = append(lines, row(cells))
	}
	return lines
}

// row writes the cells of one line of a table.
// bondstone: REQ-VEW-003
func row(cells []string) string { return "| " + strings.Join(cells, " | ") + " |" }

// columnHeader writes the header of a column: its name without the component of a qualified
// link, its first letter in upper case and each - as a space.
// bondstone: REQ-VEW-003
func columnHeader(name string) string {
	name = strings.ReplaceAll(name[strings.LastIndexByte(name, '/')+1:], "-", " ")
	first, size := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(first)) + name[size:]
}

// cell writes the cell of one column of a node.
// bondstone: REQ-VEW-003
func (mk *maker) cell(v *config.View, i int, n *documents.Node) string {
	switch v.ColumnKinds[i] {
	case config.ColumnField:
		return fieldValue(n.Fields[v.Columns[i]])
	case config.ColumnLink:
		var out []string
		for _, id := range mk.reached(n, v.ColumnLinks[i]) {
			out = append(out, mk.ref(v.File.Text, id))
		}
		return strings.Join(out, ", ")
	}
	switch v.Columns[i] {
	case "id":
		return mk.link(v.File.Text, n)
	case "title":
		return written(n.Title)
	case "status":
		return written(n.Status)
	case "owner":
		return written(n.Owner)
	case "type":
		if len(mk.m.Index["type"][n.Type.Name]) > 1 {
			return n.Type.QualifiedName()
		}
		return n.Type.Name
	case "document":
		if d := n.Document.Node; n.Item && d != nil && d.ID != "" {
			return mk.link(v.File.Text, d)
		}
	}
	return ""
}

// tree lays out a tree: each node that the view selects, and below it, level by level, the
// nodes it reaches by the names of follow.
// bondstone: REQ-VEW-004, REQ-VEW-014
func (mk *maker) tree(v *config.View) []string {
	var lines []string
	// way holds the ids from the root to the node whose level below is written.
	way := map[string]bool{}
	var write func(id string, n *documents.Node, depth int)
	write = func(id string, n *documents.Node, depth int) {
		line := strings.Repeat("  ", depth) + "- "
		if n == nil {
			lines = append(lines, line+written(id))
			return
		}
		line += mk.link(v.File.Text, n) + ": " + written(n.Title)
		if n.Status != "" {
			line += " (" + written(n.Status) + ")"
		}
		lines = append(lines, line)
		if depth >= len(v.FollowLinks) {
			return
		}
		way[id] = true
		for _, below := range mk.reached(n, v.FollowLinks[depth]) {
			// A tree never follows a link back to a node above it.
			if !way[below] {
				write(below, mk.node(below), depth+1)
			}
		}
		delete(way, id)
	}
	for _, n := range inOrder(mk.selected(v.Select), v.Reverse) {
		write(n.ID, n, 0)
	}
	return lines
}

// matrix lays out a matrix: a column for each node that columns matches, a row for each that
// rows matches, and an x where the row leads to the column along the path.
// bondstone: REQ-VEW-005
func (mk *maker) matrix(v *config.View) []string {
	columns := inOrder(mk.selected(v.MatrixColumns), false)
	header, rule := "|  |", "| --- |"
	for _, c := range columns {
		header += " " + mk.link(v.File.Text, c) + " |"
		rule += " --- |"
	}
	lines := []string{header, rule}
	for _, n := range inOrder(mk.selected(v.Rows), v.Reverse) {
		reached := mk.along(n, v.PathLinks)
		line := "| " + mk.link(v.File.Text, n) + " |"
		for _, c := range columns {
			if reached[c.ID] {
				line += " x |"
			} else {
				line += "  |"
			}
		}
		lines = append(lines, line)
	}
	return lines
}

// along gives the ids that a node leads to: those reached by the first name of a path, from
// the nodes among them by the second, and so on, through nodes that exist.
// bondstone: REQ-VEW-005
func (mk *maker) along(n *documents.Node, path []*config.LinkRef) map[string]bool {
	at := []*documents.Node{n}
	var ids map[string]bool
	for _, ref := range path {
		ids = map[string]bool{}
		var next []*documents.Node
		for _, from := range at {
			for _, id := range mk.reached(from, ref) {
				if !ids[id] {
					ids[id] = true
					next = append(next, mk.g.ByID[id]...)
				}
			}
		}
		at = next
	}
	return ids
}
