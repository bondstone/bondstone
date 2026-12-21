package diag

import "testing"

func TestQuoteFix(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"plain arguments", []string{"bondstone", "explain", "date"}, `bondstone explain date`},
		{"an empty one", []string{"bondstone", "explain", ""}, `bondstone explain ""`},
		{"one with a space", []string{"bondstone", "explain", "Machine output"}, `bondstone explain "Machine output"`},
		{"one with a tab", []string{"bondstone", "explain", "a\tb"}, "bondstone explain \"a\tb\""},
		{"one with a quote", []string{"bondstone", "explain", `say "hi"`}, `bondstone explain "say \"hi\""`},
		{"a quote alone", []string{"bondstone", "explain", `"`}, `bondstone explain "\""`},
		{"one with a backslash and a space", []string{"bondstone", "explain", `a\b c`}, `bondstone explain "a\\b c"`},
		{"a backslash alone stays plain", []string{"bondstone", "explain", `a\b`}, `bondstone explain a\b`},
	} {
		if got := QuoteFix(c.args); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}
