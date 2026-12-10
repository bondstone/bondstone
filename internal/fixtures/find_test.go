package fixtures

import "testing"

// A trailer counts only in the last paragraph of a message, as <key>: followed by a space or
// the end of the line, whatever the case of the key.
func TestHasTrailer(t *testing.T) {
	keys := []string{"Other", "Spec-Impact"}
	for _, c := range []struct {
		name, message string
		want          bool
	}{
		{"in the last paragraph", "Rename\n\nSpec-Impact: none\n", true},
		{"among other trailers", "Rename\n\nReviewed-By: kim\nSpec-Impact: none\n", true},
		{"before blank lines at the end", "Rename\n\nSpec-Impact: none\n\n  \n\n", true},
		{"another case", "Rename\n\nspec-impact: none\n", true},
		{"with nothing after the colon", "Rename\n\nSpec-Impact:\n", true},
		{"with CRLF line endings", "Rename\r\n\r\nSpec-Impact:\r\n", true},
		{"the whole message", "Spec-Impact: none", true},
		{"in an earlier paragraph", "Rename\n\nSpec-Impact: none\n\nIt was time.\n", false},
		{"without its colon", "Rename\n\nSpec-Impact none\n", false},
		{"without a space after its colon", "Rename\n\nSpec-Impact:none\n", false},
		{"in the middle of a line", "Rename\n\nThe Spec-Impact: none\n", false},
		{"indented", "Rename\n\n  Spec-Impact: none\n", false},
		{"another key", "Rename\n\nReviewed-By: kim\n", false},
		{"no message", "", false},
	} {
		if got := hasTrailer(c.message, keys); got != c.want {
			t.Errorf("%s: hasTrailer(%q) = %v, want %v", c.name, c.message, got, c.want)
		}
	}
	if hasTrailer("Rename\n\nSpec-Impact: none\n", nil) {
		t.Error("a trailer counted without a key that names it")
	}
}
