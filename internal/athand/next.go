package athand

import (
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/editing"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// NextIDs gives the next item of each item type of a document, in the order the model declares
// them: its id, counted as new counts ids, over the ids in use now and at the base, so that none
// is used again; the section that holds it and the heading to write. When the pattern needs the
// item's title or fields, there is no id, and the pattern is filled in as far as the document
// fills it. base is nil without a base.
// bondstone: REQ-AGT-005, REQ-AGT-014
func NextIDs(m *config.Model, doc *documents.Node, g, base *documents.Graph) []Next {
	var out []Next
	var used *documents.Graph
	for _, t := range m.ItemTypesOf(doc.Type) {
		if t.ID == nil || t.Heading == nil {
			continue
		}
		pattern, text, complete := forDocument(t.ID, doc)
		next := Next{Type: t.QualifiedName(), Pattern: text, Section: t.Section, Heading: t.Heading.Text}
		if complete {
			if used == nil {
				used = idsOf(g, base)
			}
			next.ID, next.HasID = editing.NextID(pattern, used, nil), true
			next.Heading = strings.ReplaceAll(t.Heading.Text, "{id}", next.ID)
		}
		out = append(out, next)
	}
	return out
}

// forDocument gives an id pattern with each field of the document filled in, the same pattern
// as written with those fields filled in, and whether what is left needs nothing of the item:
// neither its title nor a field.
// bondstone: REQ-AGT-005
func forDocument(p *config.IDPattern, doc *documents.Node) (filled *config.IDPattern, text string, complete bool) {
	filled, text, complete = &config.IDPattern{Text: p.Text}, p.Text, true
	for _, part := range p.Parts {
		switch part.Kind {
		case config.IDDocField:
			if v := doc.Fields[part.Text]; v != nil && v.Kind == yamlx.Scalar {
				text = strings.ReplaceAll(text, "{document."+part.Text+"}", v.Text)
				part = config.IDPart{Kind: config.IDLiteral, Text: v.Text}
			} else {
				complete = false
			}
		case config.IDSlug, config.IDField:
			complete = false
		}
		filled.Parts = append(filled.Parts, part)
	}
	return filled, text, complete
}

// idsOf gives the ids in use: those of the nodes and of the documents that are not loaded, now
// and at the base, as a graph that holds nothing else.
// bondstone: REQ-AGT-005
func idsOf(g, base *documents.Graph) *documents.Graph {
	out := &documents.Graph{ByID: map[string][]*documents.Node{}, Known: map[string]bool{}}
	for _, from := range []*documents.Graph{g, base} {
		if from == nil {
			continue
		}
		for id := range from.ByID {
			out.ByID[id] = nil
		}
		for id := range from.Known {
			out.Known[id] = true
		}
	}
	return out
}
