package gate

import (
	"testing"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/testrepo"
	"github.com/bondstone/bondstone/internal/text"
)

// Judge gives what Apply gives, what waivers in force dropped, in the order found, and how each
// waiver stands.
func TestJudge(t *testing.T) {
	waivers := "waivers:\n" +
		"  - {rule: section.missing, node: NOTE-1, until: 2027-06-30, reason: a}\n" +
		"  - {rule: link.broken, node: NOTE-1, until: 2027-06-30, reason: b}\n" +
		"  - {rule: field.missing, node: NOTE-1, until: 2026-01-01, reason: c}\n" +
		"  - {rule: nothing.here, all: true, until: 2027-06-30, reason: d}\n"
	_, m := testrepo.Load(t, testrepo.New(t, testrepo.NotesRepo(waivers)))
	node, other := "NOTE-1", "NOTE-2"
	found := func(rule string, node *string, detail string) diag.Diagnostic {
		return diag.Diagnostic{Rule: rule, Severity: diag.Error, Node: node, Detail: &detail, Place: text.FileOnly("docs/notes/NOTE-1.md")}
	}
	diags := []diag.Diagnostic{found("section.missing", &node, "B"), found("section.missing", &other, "A"),
		found("section.missing", &node, "A"), found("field.missing", &node, "date")}
	run := Run{Date: "2027-01-01"}
	got := Judge(m, diags, run)
	if kept := Apply(m, diags, run); len(kept) != 2 || len(got.Kept) != 2 || *got.Kept[0].Node != "NOTE-2" || got.Kept[1].Rule != "field.missing" {
		t.Errorf("kept %v, and Apply gives %v", got.Kept, kept)
	}
	if len(got.Dropped) != 2 || *got.Dropped[0].Detail != "B" || *got.Dropped[1].Detail != "A" {
		t.Errorf("dropped %v", got.Dropped)
	}
	want := []struct {
		state   State
		dropped int
	}{{InForce, 2}, {InForce, 0}, {Expired, 0}, {Invalid, 0}}
	if len(got.Waivers) != len(want) {
		t.Fatalf("%d waivers", len(got.Waivers))
	}
	for i, w := range want {
		if j := got.Waivers[i]; j.State != w.state || j.Dropped != w.dropped {
			t.Errorf("waiver %d: state %d with %d dropped, want %d with %d", i, j.State, j.Dropped, w.state, w.dropped)
		}
	}
}
