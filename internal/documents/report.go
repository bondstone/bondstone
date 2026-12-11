package documents

import (
	"fmt"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
)

// finding is a problem of a document before it is reported.
type finding struct {
	rule   string
	at     text.Place // a key, a value, a line, a heading or a placeholder, or the whole file
	node   *Node      // nil for a document that is not loaded
	detail string     // what tells it apart from others of its rule on the node, or empty
	hint   string
	fix    []string // one command that resolves it, or nil
}

// report adds a problem with the severity of its check.
func (c *checker) report(f finding, format string, args ...any) {
	check, _ := diag.LookupCheck(f.rule)
	c.reportAs(check.Default, f, format, args...)
}

// reportAs adds a problem on its node, with its place and its detail.
// bondstone: REQ-DOC-014
func (c *checker) reportAs(severity diag.Severity, f finding, format string, args ...any) {
	d := diag.Diagnostic{
		Rule:     f.rule,
		Severity: severity,
		Place:    f.at,
		Message:  fmt.Sprintf(format, args...),
		Hint:     f.hint,
		Fix:      f.fix,
	}
	if f.node != nil && f.node.ID != "" {
		d.Node = &f.node.ID
	}
	if f.detail != "" {
		d.Detail = &f.detail
	}
	c.diags = append(c.diags, d)
}

// name names a node in messages.
func (n *Node) name() string {
	if n.ID == "" {
		return "the document"
	}
	return n.ID
}

// place gives the place of a whole node: the file of a document, the heading of an item.
func (n *Node) place() text.Place {
	if n.Item {
		return n.Heading
	}
	return text.FileOnly(n.Document.Path)
}

// and lists names as "a, b and c".
func and(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}
