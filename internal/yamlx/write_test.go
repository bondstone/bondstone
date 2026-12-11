package yamlx

import (
	"testing"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
)

func TestWrite(t *testing.T) {
	plain := []string{"Use SQLite", "no", "yes", "true", "2027-01-01", "ADR-001", "Kim Doe", "1.1.0", "-x", "it's", "a:b", "a#b", "täglich"}
	quoted := map[string]string{
		"list: all":                     `"list: all"`,
		`Lists #1 and "more", in order`: `"Lists #1 and \"more\", in order"`,
		"- x":                           `"- x"`,
		"[a":                            `"[a"`,
		"{a}":                           `"{a}"`,
		"&a":                            `"&a"`,
		"*a":                            `"*a"`,
		"!a":                            `"!a"`,
		"|":                             `"|"`,
		">":                             `">"`,
		"%a":                            `"%a"`,
		"@a":                            `"@a"`,
		"`a":                            "\"`a\"",
		"'a'":                           `"'a'"`,
		`"a"`:                           `"\"a\""`,
		"~":                             `"~"`,
		"null":                          `"null"`,
		"Null":                          `"Null"`,
		"":                              `""`,
		" a":                            `" a"`,
		"a ":                            `"a "`,
		"#a":                            `"#a"`,
		`C:\x: y`:                       `"C:\\x: y"`,
		"a:":                            `"a:"`,
		"...":                           "...",
	}
	for _, s := range plain {
		quoted[s] = s
	}
	for s, want := range quoted {
		if got := Write(s, false); got != want {
			t.Errorf("Write(%q) = %s, want %s", s, got, want)
		}
		readsBack(t, "k: "+Write(s, false), s)
	}
	for _, s := range []string{"a, b", "a]", "[a", "a{", "a}"} {
		if got := Write(s, true); got != `"`+s+`"` {
			t.Errorf("Write(%q) in a list = %s, want it quoted", s, got)
		}
		readsBack(t, "k: "+Write(s, true), s)
	}
	if got := Write("a, b", false); got != "a, b" {
		t.Errorf("a comma outside a list needs no quotes, got %s", got)
	}
	if got := WriteList([]string{"a", "b, c", "d"}); got != `[a, "b, c", d]` {
		t.Errorf("WriteList = %s", got)
	}
}

// readsBack checks that a line of YAML reads as one scalar with a text.
func readsBack(t *testing.T, line, want string) {
	t.Helper()
	src, err := text.NewSource("a.yaml", []byte(line+"\n"))
	if err != nil {
		t.Fatal(err)
	}
	var sink diag.Sink
	d, ok := Parse(src, &sink)
	if !ok || sink.Len() > 0 || len(d.Root.Pairs) != 1 {
		t.Errorf("%s does not parse: %v", line, sink.Diagnostics())
		return
	}
	if v := d.Root.Pairs[0].Value; v.Kind != Scalar || v.Text != want {
		t.Errorf("%s reads as %q (kind %d), want %q", line, v.Text, v.Kind, want)
	}
}
