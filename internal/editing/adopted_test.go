package editing

import "testing"

// Adopt replaces the value of adopted in place, or appends the line as the first line ends.
func TestAdopt(t *testing.T) {
	const id = "3f9c2d4e7a1b0c5d6e8f9a0b1c2d3e4f5a6b7c8d"
	for _, c := range []struct{ name, in, want string }{
		{"appended", "engine: ^1.0\ntarget: main\n", "engine: ^1.0\ntarget: main\nadopted: " + id + "\n"},
		{"replaced, the comment kept", "engine: ^1.0\nadopted: 0000 # then\ntarget: main\n", "engine: ^1.0\nadopted: " + id + " # then\ntarget: main\n"},
		{"quoted", "adopted: '0000'\n", "adopted: '" + id + "'\n"},
		{"folded over lines", "adopted: >-\n  0000\ntarget: main\n", "adopted: " + id + "\ntarget: main\n"},
		{"CRLF and a mark", "\ufeffengine: ^1.0\r\ntarget: main\r\n", "\ufeffengine: ^1.0\r\ntarget: main\r\nadopted: " + id + "\r\n"},
		{"as the first line ends", "engine: ^1.0\r\ntarget: main\n", "engine: ^1.0\r\ntarget: main\nadopted: " + id + "\r\n"},
		{"without a final LF", "engine: ^1.0\ntarget: main", "engine: ^1.0\ntarget: main\nadopted: " + id},
		{"a flow map", "{engine: ^1.0, target: main}\n", "{engine: ^1.0, target: main, adopted: " + id + "}\n"},
	} {
		if got := string(Adopt([]byte(c.in), id)); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
