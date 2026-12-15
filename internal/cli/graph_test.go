package cli

import "testing"

func TestDepthOf(t *testing.T) {
	for _, c := range []struct {
		given string
		depth int
		says  string
	}{
		{"0", 0, ""},
		{"2", 2, ""},
		{"12", 12, ""},
		{"far", 0, `--depth takes a number of steps, and was given "far"`},
		{"-1", 0, `--depth takes a number of steps, and was given "-1"`},
		{"+1", 0, `--depth takes a number of steps, and was given "+1"`},
		{"1.5", 0, `--depth takes a number of steps, and was given "1.5"`},
		{"", 0, `--depth takes a number of steps, and was given ""`},
	} {
		if depth, says := depthOf(c.given); depth != c.depth || says != c.says {
			t.Errorf("%q: %d %q, want %d %q", c.given, depth, says, c.depth, c.says)
		}
	}
}

func TestRefusedIDs(t *testing.T) {
	for ids, want := range map[string]string{
		"CAP-x":         "CAP-x names no node",
		"ADR-9,CAP-x":   "ADR-9 and CAP-x name no node",
		"A-1,B-2,CAP-x": "A-1, B-2 and CAP-x name no node",
	} {
		var list []string
		for _, id := range splitComma(ids) {
			list = append(list, id)
		}
		if got := refusedIDs(list).Message; got != want {
			t.Errorf("%v: %q, want %q", list, got, want)
		}
	}
}

func splitComma(s string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return out
}
