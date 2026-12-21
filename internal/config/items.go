package config

import (
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// HeadingPattern is the heading of an item: its level and its parts.
type HeadingPattern struct {
	Text  string
	Level int
	Parts []string // literal text, "{id}" or "{title}"
}

// itemTraits are the traits an item type may have.
var itemTraits = []string{"lifecycle", "finished", "code-traceable", "indexed"}

// itemOf checks that an item type names under item-of a document type of its own pack.
// bondstone: REQ-CFG-016
func (l *loader) itemOf(c *Component, t *Type) {
	ref := t.ItemOf
	if ref == nil {
		return
	}
	name := strings.TrimPrefix(ref.Text, c.Name+"/")
	target := c.Types[name]
	subject := yamlx.In("item-of", t.describe())
	switch {
	case target == nil:
		l.sink.Invalid(ref.Place, diag.ProblemItemOf, "%s is %q, which is no type of %s; expected one of its document types: %s",
			subject, ref.Text, c.describe(), listOr(docTypesOf(c)))
	case target.Kind == ItemType:
		l.sink.Invalid(ref.Place, diag.ProblemItemOf, "%s names the item type %s; expected one of the document types of %s: %s",
			subject, target.Name, c.describe(), listOr(docTypesOf(c)))
	case target.Kind == DocumentType:
		ref.resolve(target)
	}
}

// heading reads the heading pattern of an item type: 2 to 6 # and a space, then text that
// holds {id} and {title} once each and no other placeholder.
// bondstone: REQ-CFG-016
func (l *loader) heading(n *yamlx.Node, subject string) *HeadingPattern {
	s, ok := l.r.NonEmptyText(n, subject)
	if !ok {
		return nil
	}
	level := len(s) - len(strings.TrimLeft(s, "#"))
	if level < 2 || level > 6 || !strings.HasPrefix(s[level:], " ") {
		l.sink.Invalid(n.Place, diag.ProblemHeading, "%s is %q; expected 2 to 6 # and a space at its start", subject, s)
		return nil
	}
	parts, ph, err := splitPlaceholders(s[level+1:])
	if err != nil {
		l.sink.Invalid(n.Place, diag.ProblemHeading, "%s is %q, which holds %v; expected {id} and {title} once each", subject, s, err)
		return nil
	}
	h := &HeadingPattern{Text: s, Level: level}
	seen := map[string]int{}
	for i, part := range parts {
		if ph[i] {
			if part != "id" && part != "title" {
				l.sink.Invalid(n.Place, diag.ProblemHeading, "%s is %q, which holds {%s}; expected no placeholders but {id} and {title}", subject, s, part)
				return nil
			}
			seen[part]++
			part = "{" + part + "}"
		}
		h.Parts = append(h.Parts, part)
	}
	if seen["id"] != 1 || seen["title"] != 1 {
		l.sink.Invalid(n.Place, diag.ProblemHeading, "%s is %q; expected {id} and {title} once each", subject, s)
		return nil
	}
	return h
}
