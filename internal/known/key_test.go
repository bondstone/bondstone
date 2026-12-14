package known

import (
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
)

func str(s string) *string { return &s }

// An entry and a violation alike have one key, whatever the line, the column and the message.
func TestKey(t *testing.T) {
	onNode := diag.Diagnostic{Rule: "r", Node: str("A-1"), Detail: str("x"), Place: text.Place{File: "docs/a.md", Line: 3, Column: 7}, Message: "m"}
	moved := onNode
	moved.Place, moved.Message = text.Place{File: "docs/b.md", Line: 30, Column: 1}, "n"
	entry := config.KnownEntry{Rule: "r", Node: "A-1", Detail: str("x")}
	if DiagnosticKey(onNode) != EntryKey(entry) || DiagnosticKey(moved) != EntryKey(entry) {
		t.Errorf("on a node: %q, %q, %q", DiagnosticKey(onNode), DiagnosticKey(moved), EntryKey(entry))
	}
	inFile := diag.Diagnostic{Rule: "r", Place: text.Place{File: "src/a.go", Line: 2, Column: 1}}
	if DiagnosticKey(inFile) != EntryKey(config.KnownEntry{Rule: "r", File: "src/a.go"}) {
		t.Errorf("in a file: %q", DiagnosticKey(inFile))
	}
	empty := config.KnownEntry{Rule: "r", File: "src/a.go", Detail: str("")}
	if DiagnosticKey(inFile) == EntryKey(empty) {
		t.Error("an empty detail equals none")
	}
	if EntryKey(config.KnownEntry{Rule: "r", Node: "x"}) == EntryKey(config.KnownEntry{Rule: "r", File: "x"}) {
		t.Error("a node equals a file")
	}
}
