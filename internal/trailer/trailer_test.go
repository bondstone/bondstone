package trailer

import (
	"reflect"
	"testing"
)

// written gives each trailer as it was written.
func written(trailers []Trailer) []string {
	out := []string{}
	for _, t := range trailers {
		out = append(out, t.Written)
	}
	return out
}

// Only the lines of the last paragraph are trailers, when it is not the first: each starts with
// one of the keys, in any case, then a colon and a space or the end of the line, and a line that
// starts with a space or a tab continues the one above.
func TestRead(t *testing.T) {
	keys := []string{"Other", "Spec-Impact"}
	for _, c := range []struct {
		name, message string
		want          []string
	}{
		{"in the last paragraph", "Rename\n\nSpec-Impact: none\n", []string{"Spec-Impact: none"}},
		{"among other lines", "Rename\n\nReviewed-By: kim\nSpec-Impact: none\nfree text\n", []string{"Spec-Impact: none"}},
		{"two, in their order", "Rename\n\nSpec-Impact: a\nOther: b\n", []string{"Spec-Impact: a", "Other: b"}},
		{"before blank lines at the end", "Rename\n\nSpec-Impact: none\n\n \t\n\n", []string{"Spec-Impact: none"}},
		{"after a line of spaces and tabs", "Rename\n \t\nSpec-Impact: none\n", []string{"Spec-Impact: none"}},
		{"another case", "Rename\n\nspec-impact: none\n", []string{"spec-impact: none"}},
		{"nothing after the colon", "Rename\n\nSpec-Impact:\n", []string{"Spec-Impact:"}},
		{"only a space after the colon", "Rename\n\nSpec-Impact: \n", []string{"Spec-Impact:"}},
		{"the whole message", "Spec-Impact: none", []string{}},
		{"the first paragraph, over two lines", "Rename\nSpec-Impact: none\n", []string{}},
		{"the first paragraph, after blank lines", "\n\nSpec-Impact: none\n", []string{}},
		{"an earlier paragraph", "Rename\n\nSpec-Impact: none\n\nMore text.\n", []string{}},
		{"without its colon", "Rename\n\nSpec-Impact none\n", []string{}},
		{"without a space after its colon", "Rename\n\nSpec-Impact:none\n", []string{}},
		{"in the middle of a line", "Rename\n\nThe Spec-Impact: none\n", []string{}},
		{"indented", "Rename\n\n  Spec-Impact: none\n", []string{}},
		{"a key that no rule names", "Rename\n\nReviewed-By: kim\n", []string{}},
		{"continued after a space", "Rename\n\nSpec-Impact: none, since only a local\n  variable was renamed\n",
			[]string{"Spec-Impact: none, since only a local variable was renamed"}},
		{"continued after a tab, trimmed", "Rename\n\nSpec-Impact: one  \n\ttwo \n three\n", []string{"Spec-Impact: one two three"}},
		{"continued from an empty value", "Rename\n\nSpec-Impact:\n  none\n", []string{"Spec-Impact: none"}},
		{"a continuation of another key's line", "Rename\n\nSpec-Impact: a\nReviewed-By: kim\n  b\n", []string{"Spec-Impact: a"}},
		{"no message", "", []string{}},
	} {
		if got := written(Read(c.message, keys)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: Read(%q) = %q, want %q", c.name, c.message, got, c.want)
		}
	}
	if got := Read("Rename\n\nSpec-Impact: none\n", nil); len(got) != 0 {
		t.Errorf("without keys: %q", written(got))
	}
}

// The value of a trailer is a reason, or the ids it names in brackets and then a reason.
func TestReadValue(t *testing.T) {
	for _, c := range []struct {
		line string
		want Trailer
	}{
		{"Spec-Impact: [A, B] why", Trailer{Key: "Spec-Impact", Value: "[A, B] why", Written: "Spec-Impact: [A, B] why",
			Nodes: []string{"A", "B"}, Reason: "why", UTF8: true}},
		{"spec-impact: none (x)", Trailer{Key: "spec-impact", Value: "none (x)", Written: "spec-impact: none (x)",
			Nodes: []string{}, Reason: "none (x)", UTF8: true}},
		{"Spec-Impact:", Trailer{Key: "Spec-Impact", Written: "Spec-Impact:", Nodes: []string{}, UTF8: true}},
		{"Spec-Impact: caf\xe9", Trailer{Key: "Spec-Impact", Value: "caf\xe9", Written: "Spec-Impact: caf\xe9",
			Nodes: []string{}, Reason: "caf\xe9"}},
	} {
		got := Read("Subject\n\n"+c.line+"\n", []string{"Spec-Impact"})
		if len(got) != 1 || !reflect.DeepEqual(got[0], c.want) {
			t.Errorf("Read(%q) = %#v, want %#v", c.line, got, c.want)
		}
	}
}

// A trailer is malformed when its value is neither a reason nor [<ids>] and a reason.
func TestProblems(t *testing.T) {
	isNode := func(id string) bool { return id == "A" || id == "B" }
	for _, c := range []struct {
		value string
		want  []string
	}{
		{"none (x)", nil},
		{"[A] why", nil},
		{"[A, B] why", nil},
		{"[ A ] why", nil},
		{"[A rename", []string{"has a [ and no ]"}},
		{"[C", []string{"has a [ and no ]"}},
		{"[] rename", []string{"names no node in its brackets"}},
		{"[ \t] rename", []string{"names no node in its brackets"}},
		{"[]", []string{"names no node in its brackets", "has no reason"}},
		{"[A, ] rename", []string{"has an empty id in its brackets"}},
		{"[,A,] rename", []string{"has an empty id in its brackets"}},
		{"[C] rename", []string{"names C in its brackets, which is no node"}},
		{"[C, A, D, C] rename", []string{"names C in its brackets, which is no node", "names D in its brackets, which is no node"}},
		{"[A]", []string{"has no reason"}},
		{"", []string{"has no reason"}},
		{"[, C]", []string{"has an empty id in its brackets", "names C in its brackets, which is no node", "has no reason"}},
		{"caf\xe9", []string{"is not UTF-8"}},
		{"[\xe9", []string{"is not UTF-8"}},
	} {
		line := "Spec-Impact:"
		if c.value != "" {
			line += " " + c.value
		}
		got := Read("Subject\n\n"+line+"\n", []string{"Spec-Impact"})
		if len(got) != 1 {
			t.Errorf("%q: %d trailers", c.value, len(got))
			continue
		}
		if problems := Problems(got[0], isNode); !reflect.DeepEqual(problems, c.want) {
			t.Errorf("Problems(%q) = %q, want %q", c.value, problems, c.want)
		}
	}
}

// A trailer given on the command line is a key, a colon, and a space and a value or nothing.
func TestGiven(t *testing.T) {
	for s, want := range map[string]string{
		"Spec-Impact: none":      "Spec-Impact: none",
		"Spec-Impact:":           "Spec-Impact:",
		"Spec-Impact:  none  ":   "Spec-Impact: none",
		"X-1: y":                 "X-1: y",
		"Spec-Impact: a\n  b\n":  "Spec-Impact: a b",
		"Spec-Impact:\r\n  none": "Spec-Impact: none",
	} {
		got, ok := Given(s)
		if !ok || got.Written != want {
			t.Errorf("Given(%q) = %q, %v; want %q", s, got.Written, ok, want)
		}
	}
	for _, s := range []string{"none", "Spec-Impact:none", "1x: y", ": y", "-x: y", "Spec Impact: y", " Spec-Impact: y", "Spéc: y", ""} {
		if got, ok := Given(s); ok {
			t.Errorf("Given(%q) = %q, want it refused", s, got.Written)
		}
	}
	// A value that is given is judged as that of a commit is.
	got, _ := Given("Spec-Impact: []")
	want := []string{"names no node in its brackets", "has no reason"}
	if problems := Problems(got, func(string) bool { return false }); !reflect.DeepEqual(problems, want) {
		t.Errorf("Problems of a given trailer = %q, want %q", problems, want)
	}
}
