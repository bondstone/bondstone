package history

import (
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/text"
)

// report makes a diagnostic of a check of history on a node, at the severity of its check.
func report(check string, n *documents.Node, at text.Place, message, hint string) diag.Diagnostic {
	c, _ := diag.LookupCheck(check)
	d := diag.Diagnostic{Rule: check, Severity: c.Default, Place: at, Message: message, Hint: hint}
	if n.ID != "" {
		d.Node = &n.ID
	}
	return d
}

// name names a node in messages.
func name(n *documents.Node) string {
	if n.ID == "" {
		return "the document"
	}
	return n.ID
}

// typeName names a type as a document may state it: short, unless that is ambiguous.
func typeName(m *config.Model, t *config.Type) string {
	if len(m.Index["type"][t.Name]) > 1 {
		return t.QualifiedName()
	}
	return t.Name
}

// statusPlace gives the place of a node's status: its value, or the heading of an item that
// has the default status of its type.
func statusPlace(n *documents.Node) text.Place {
	if n.StatusPlace.HasLine() {
		return n.StatusPlace
	}
	return n.Heading
}

// orList writes names as "a, b or c".
func orList(names []string) string { return list(names, " or ") }

// andList writes names as "a, b and c".
func andList(names []string) string { return list(names, " and ") }

func list(names []string, last string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + last + names[len(names)-1]
}
