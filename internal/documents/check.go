// Package documents reads the documents of a repository into one graph of nodes and links,
// and checks that graph against the model its configuration declares.
package documents

import (
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/markdown"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Graph is the documents of a repository and their items, as nodes with links.
type Graph struct {
	Documents []*Document // the loaded ones, sorted by path
	Nodes     []*Node     // documents and items
	ByID      map[string][]*Node
	Known     map[string]bool      // ids of documents that are not loaded
	Path      map[string]*Document // the loaded documents by path
}

// Document is a loaded document.
type Document struct {
	Path      string
	Source    *text.Source
	Front     *yamlx.Node // the frontmatter, a mapping
	BodyStart int         // the offset of the body in the source
	Type      *config.Type
	Node      *Node
	Items     []*Node

	body   markdown.Doc // offsets into the body
	parsed bool         // body is read
}

// blocks gives the body of a document, read once and only when it is asked for: a tool's
// file has its body read only for its title from a heading, or by a rule that reads a section.
func (d *Document) blocks() markdown.Doc {
	if !d.parsed {
		d.body, d.parsed = markdown.Parse(d.Source.Text[d.BodyStart:]), true
	}
	return d.body
}

// Node is a document or an item.
type Node struct {
	ID          string // empty for a document without an id that its place does not name
	IDPlace     text.Place
	Type        *config.Type
	Document    *Document
	Item        bool
	Heading     text.Place // of an item
	Title       string     // a document's title, an item's title from its heading
	Owner       string
	Status      string
	StatusPlace text.Place
	StatusKnown bool // false when the status is missing or invalid
	Fields      map[string]*yamlx.Node
	Set         map[string]bool // the keys the node writes with a value, whether its type allows it or not
	Links       []*LinkUse

	written []yamlx.Pair // the keys that name links, with their values, as written

	// itemFrom and itemTo are the offsets in the source of the document of the lines below an
	// item's heading, up to the end of the item.
	itemFrom, itemTo int
}

// LinkUse is one key of a node that names a link.
type LinkUse struct {
	Link    *config.Link
	Name    string // the key as written, short or qualified
	Key     text.Place
	Targets []Target
}

// Target is one id under a link.
type Target struct {
	ID    string
	Place text.Place
}

type checker struct {
	repo  *repo.Repo
	model *config.Model
	graph Graph
	diags []diag.Diagnostic
}

// Check reads the documents of a repository against its model, and gives the problems that
// the built-in checks find in them, how much it loaded, and the graph.
func Check(r *repo.Repo, m *config.Model) ([]diag.Diagnostic, diag.Checked, *Graph) {
	c := &checker{repo: r, model: m, graph: Graph{ByID: map[string][]*Node{}, Known: map[string]bool{}, Path: map[string]*Document{}}}
	for _, path := range c.find() {
		c.read(path)
	}
	for _, d := range c.graph.Documents {
		// A tool's file is read as a whole by its own reader: nothing of it is checked against
		// fields, sections, placeholders or items.
		// bondstone: REQ-ADP-008, REQ-DOC-007, REQ-DOC-010
		if !d.Type.Adapted() {
			c.fill(d)
		}
	}
	for _, d := range c.graph.Documents {
		c.graph.Path[d.Path] = d
	}
	c.derive()
	c.ids()
	c.links()
	c.supersession()
	// Only loaded documents are in the graph, so only they and their items count.
	// bondstone: REQ-DOC-001
	checked := diag.Checked{Documents: len(c.graph.Documents), Items: len(c.graph.Nodes) - len(c.graph.Documents)}
	return c.diags, checked, &c.graph
}

// IDs gives the set of the ids of the nodes of the graph.
func (g *Graph) IDs() map[string]bool {
	ids := map[string]bool{}
	for id := range g.ByID {
		ids[id] = true
	}
	return ids
}

// fill reads the content of a loaded document into its node and its items.
func (c *checker) fill(d *Document) {
	c.identify(d)
	c.fields(d)
	d.body, d.parsed = markdown.Parse(d.Source.Text[d.BodyStart:]), true
	c.sections(d)
	c.placeholders(d)
	c.items(d)
	c.names(d)
}

// names keeps the title and the owner of a document and its items as text.
func (c *checker) names(d *Document) {
	for _, n := range append([]*Node{d.Node}, d.Items...) {
		if v := n.Fields["title"]; v != nil {
			n.Title = v.Text
		}
		if v := n.Fields["owner"]; v != nil {
			n.Owner = v.Text
		}
	}
}
