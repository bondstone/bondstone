package history

import (
	"errors"
	"slices"
	"testing"
)

// Line endings, a byte-order mark and the LF at the end never make a change.
func TestNormalise(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"LF", "a\nb\n", "a\nb\n"},
		{"CRLF", "a\r\nb\r\n", "a\nb\n"},
		{"a byte-order mark at the start", "\xEF\xBB\xBFa\n", "a\n"},
		{"a byte-order mark further on stays", "a\n\xEF\xBB\xBF\n", "a\n\xEF\xBB\xBF\n"},
		{"no LF at the end", "a\nb", "a\nb\n"},
		{"a CR alone stays", "a\rb\n", "a\rb\n"},
		{"CRLF without the LF at the end", "a\r\nb\r", "a\nb\n"},
		{"only the CR directly before the LF goes", "a\r\r\n", "a\r\n"},
		{"empty", "", ""},
		{"only a byte-order mark", "\xEF\xBB\xBF", ""},
	} {
		in := []byte(c.in)
		if got := string(Normalise(in)); got != c.want {
			t.Errorf("%s: Normalise(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
		if string(in) != c.in {
			t.Errorf("%s: Normalise changed its input", c.name)
		}
	}
}

// A blob id is what git hash-object gives for the same bytes, with SHA-1 and with SHA-256 ids.
func TestBlobID(t *testing.T) {
	for _, c := range []struct{ content, want string }{
		{"hello\n", "ce013625030ba8dba906f756967f9e9ca394464a"},
		{"", "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"},
		{"hello\n", "2cf8d83d9ee29543b34a87727421fdecb7e3f3a183d337639025de576db9ebb4"},
		{"", "473a0f4c3be8a93681a267e3b1e9a7dcda1185436fe141f7749120a303721813"},
	} {
		if got := blobID([]byte(c.content), len(c.want)); got != c.want {
			t.Errorf("blobID(%q) = %s, want %s", c.content, got, c.want)
		}
	}
}

// Each deleted file, in the order of paths, takes the first added file in the order of paths
// with the same content; a file that moved and changed stays deleted and added.
func TestMoves(t *testing.T) {
	head := map[string]string{"b/one": "same\n", "b/two": "same\r\n", "b/three": "same", "c/edited": "new\n", "d/new": "other\n"}
	base := map[string]string{"a/one": "same\n", "a/two": "same\n", "a/edited": "old\n"}
	reader := func(m map[string]string) func(string) ([]byte, error) {
		return func(p string) ([]byte, error) {
			if s, ok := m[p]; ok {
				return []byte(s), nil
			}
			return nil, errors.New("no file")
		}
	}
	added, deleted := withoutMoves(
		[]string{"b/one", "b/three", "b/two", "c/edited", "d/new"},
		[]string{"a/edited", "a/one", "a/two"},
		reader(head), reader(base))
	if want := []string{"b/two", "c/edited", "d/new"}; !slices.Equal(added, want) {
		t.Errorf("added %q, want %q", added, want)
	}
	if want := []string{"a/edited"}; !slices.Equal(deleted, want) {
		t.Errorf("deleted %q, want %q", deleted, want)
	}
}
