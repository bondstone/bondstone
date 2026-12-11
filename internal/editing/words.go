package editing

import (
	"fmt"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
)

// refuse gives a refusal with its message and hint.
func refuse(hint, format string, args ...any) *Refusal {
	return &Refusal{Message: fmt.Sprintf(format, args...), Hint: hint}
}

// and joins names as a sentence does: a, b and c.
func and(names []string) string { return joined(names, "and") }

// or joins names as a choice: a, b or c.
func or(names []string) string { return joined(names, "or") }

func joined(names []string, word string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " " + word + " " + names[len(names)-1]
}

// typeName names a type as the documents of the repository do: short, unless more than one pack
// declares it.
func typeName(m *config.Model, t *config.Type) string {
	if len(m.Index["type"][t.Name]) > 1 {
		return t.QualifiedName()
	}
	return t.Name
}

// nodeNamed gives the node with an id, or refuses an id that no node, or more than one, has.
func nodeNamed(g *documents.Graph, id string) (*documents.Node, *Refusal) {
	switch nodes := g.ByID[id]; len(nodes) {
	case 0:
		return nil, refuse("Give the id of a document or an item; bondstone check lists what is there.", "%s names no node", id)
	case 1:
		return nodes[0], nil
	}
	return nil, refuse("Give each node an id of its own first; bondstone check says where they are.", "%s is the id of more than one node", id)
}
