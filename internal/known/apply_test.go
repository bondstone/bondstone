package known

import (
	"slices"
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/testrepo"
	"github.com/bondstone/bondstone/internal/text"
)

func violation(rule, node, detail string, severity diag.Severity) diag.Diagnostic {
	return diag.Diagnostic{Rule: rule, Severity: severity, Node: str(node), Detail: str(detail), Place: text.FileOnly("docs/notes/" + node + ".md")}
}

// A matched violation, error or warning, is info, marked with the line of its entry; the entries
// that match nothing say why, in the order of the file.
func TestApply(t *testing.T) {
	files := testrepo.NotesRepo("")
	files[".bondstone/known.yaml"] = "known:\n" +
		"  - {rule: section.missing, node: NOTE-1, detail: A}\n" + // line 2
		"  - {rule: link.broken, node: NOTE-1, detail: B}\n" +
		"  - {rule: no.such, node: NOTE-1}\n" +
		"  - {rule: notes/signed, node: NOTE-1, detail: Signature}\n" +
		"  - {rule: section.missing, node: NOTE-1, detail: A}\n" +
		"  - {rule: field.missing, node: NOTE-1, detail: C}\n" +
		"  - {rule: id.format, node: NOTE-1}\n"
	_, m := testrepo.Load(t, testrepo.New(t, files))
	kept := []diag.Diagnostic{
		violation("section.missing", "NOTE-1", "A", diag.Error),
		violation("section.missing", "NOTE-1", "A", diag.Error),
		violation("link.broken", "NOTE-1", "B", diag.Warn),
		violation("section.missing", "NOTE-1", "Other", diag.Error),
		violation("notes/signed", "NOTE-1", "Signature", diag.Warn),
	}
	got := Apply(m, kept, []diag.Diagnostic{violation("field.missing", "NOTE-1", "C", diag.Error)})
	for i, want := range []struct {
		severity diag.Severity
		line     int
	}{{diag.Info, 2}, {diag.Info, 2}, {diag.Info, 3}, {diag.Error, 0}, {diag.Warn, 0}} {
		d := got.Diags[i]
		if d.Severity != want.severity || d.Known != want.line || (want.line > 0) != (d.Suppressed == "known") {
			t.Errorf("%d: %s, suppressed %q, known %d", i, d.Severity, d.Suppressed, d.Known)
		}
	}
	lines := func(entries []config.KnownEntry) (out []int) {
		for _, e := range entries {
			out = append(out, e.Place.Line)
		}
		return out
	}
	if got := lines(got.Matched); !slices.Equal(got, []int{2, 3}) {
		t.Errorf("matched %v", got)
	}
	var why []string
	for _, u := range got.Unmatched {
		why = append(why, u.Why)
	}
	want := []string{"no.such is no rule in use and no built-in check", "notes/signed may never be known",
		"it repeats the entry on line 2", "a waiver drops the violation", "no such violation is reported any more"}
	if !slices.Equal(why, want) {
		t.Errorf("why:\n%q\nwant\n%q", why, want)
	}
	added := got.Diags[len(kept):]
	if len(added) != len(want) {
		t.Fatalf("%d warnings", len(added))
	}
	first := added[0]
	if first.Rule != diag.KnownUnmatched || first.Severity != diag.Warn || first.Node != nil || *first.Detail != "no.such on NOTE-1" ||
		first.Place.Line != 4 || first.Place.Column != 3 || !slices.Equal(first.Fix, []string{"bondstone", "baseline", "--prune"}) {
		t.Errorf("the first warning: %+v", first)
	}
	if *added[2].Detail != "section.missing on NOTE-1: A" {
		t.Errorf("with a detail: %s", *added[2].Detail)
	}
}
