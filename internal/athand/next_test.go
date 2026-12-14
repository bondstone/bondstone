package athand

import (
	"reflect"
	"testing"

	"github.com/bondstone/bondstone/internal/documents"
)

// nextPack has item types whose ids come from their document's code, from their title and from
// both, in an order of their own.
const nextPack = `version: 1.0.0
engine: ^1.0
description: Specs.
types:
  spec:
    description: A spec.
    id: SPEC-{n:3}
    path: docs/{id}.md
    fields:
      code: { required: true, description: A code. }
  requirement:
    description: A requirement.
    item-of: spec
    section: Requirements
    heading: "### {id}: {title}"
    id: REQ-{document.code}-{n:3}
  chapter:
    description: A chapter.
    item-of: spec
    section: Chapters
    heading: "### {id} - {title}"
    id: "{document.code}-{slug}"
  note:
    description: A note.
    id: NOTE-{n:3}
    path: notes/{id}.md
`

func nextInput(t *testing.T, requirements ...string) Input {
	t.Helper()
	body := "---\nid: SPEC-001\ntype: spec\ntitle: Spec\ncode: REM\n---\n\n## Requirements\n\n"
	for _, id := range requirements {
		body += "### " + id + ": " + id + "\n\nText.\n\n"
	}
	return input(t, map[string]string{
		".bondstone/profile.yaml":                  "engine: ^1.0\ntarget: main\npacks: [specs@^1.0]\n",
		".bondstone/packs/specs/pack.yaml":         nextPack,
		".bondstone/packs/specs/templates/spec.md": "## Requirements\n",
		".bondstone/packs/specs/templates/note.md": "Text.\n",
		"docs/SPEC-001.md":                         body + "## Chapters\n",
		"notes/NOTE-001.md":                        "---\nid: NOTE-001\ntype: note\ntitle: Note\n---\n\nText.\n",
	})
}

func TestNextIDs(t *testing.T) {
	in := nextInput(t, "REQ-REM-001", "REQ-REM-002")
	spec, note := in.Graph.Path["docs/SPEC-001.md"].Node, in.Graph.Path["notes/NOTE-001.md"].Node
	want := []Next{
		{Type: "specs/requirement", ID: "REQ-REM-003", HasID: true, Pattern: "REQ-REM-{n:3}",
			Section: "Requirements", Heading: "### REQ-REM-003: {title}"},
		{Type: "specs/chapter", Pattern: "REM-{slug}", Section: "Chapters", Heading: "### {id} - {title}"},
	}
	if got := NextIDs(in.Model, spec, in.Graph, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("next:\n%+v\nwant\n%+v", got, want)
	}
	if got := NextIDs(in.Model, note, in.Graph, nil); len(got) != 0 {
		t.Errorf("a document that holds no items: %+v", got)
	}
}

// An id of the base counts, so that none is used again; a number takes more digits when it
// needs them.
func TestNextIDsWithABaseAndMoreDigits(t *testing.T) {
	in := nextInput(t, "REQ-REM-001")
	spec := in.Graph.Path["docs/SPEC-001.md"].Node
	atBase := &documents.Graph{ByID: map[string][]*documents.Node{"REQ-REM-007": nil}, Known: map[string]bool{}}
	if got := NextIDs(in.Model, spec, in.Graph, atBase)[0].ID; got != "REQ-REM-008" {
		t.Errorf("with an id at the base: %s", got)
	}
	atBase = &documents.Graph{ByID: map[string][]*documents.Node{}, Known: map[string]bool{"REQ-REM-999": true}}
	if got := NextIDs(in.Model, spec, in.Graph, atBase)[0].ID; got != "REQ-REM-1000" {
		t.Errorf("after 999: %s", got)
	}
}
