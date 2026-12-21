package library

import (
	"fmt"
	"strings"
	"testing"
)

const notesManifest = "version: 1.0.0\nengine: ^1.0\ndescription: Notes.\ntypes:\n  note:\n    description: A note.\n    id: NOTE-{n}\n    path: notes/{id}.md\n"
const notesTemplate = "{{ What the note says. }}\n"

func fingerprintOf(t *testing.T, files map[string]string) string {
	t.Helper()
	var paths []string
	for p := range files {
		paths = append(paths, p)
	}
	got, err := Fingerprint(paths, func(p string) ([]byte, error) { return []byte(files[p]), nil })
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// The scenarios of REQ-CMP-004.
func TestFingerprint(t *testing.T) {
	const want = "sha256:c0df3923d3b9fed0a631299bede99631a102a9f7125b625021f7d05a2611a89c"
	base := map[string]string{"pack.yaml": notesManifest, "templates/note.md": notesTemplate}
	if got := fingerprintOf(t, base); got != want {
		t.Fatalf("the same on every platform: got %s, want %s", got, want)
	}
	with := func(f func(string) string) map[string]string {
		out := map[string]string{}
		for p, c := range base {
			out[p] = f(c)
		}
		return out
	}
	for name, f := range map[string]func(string) string{
		"crlf":  func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") },
		"bom":   func(s string) string { return "\xEF\xBB\xBF" + s },
		"cr":    func(s string) string { return strings.ReplaceAll(s, "\n", "\r") },
		"mixed": func(s string) string { return "\xEF\xBB\xBF" + strings.ReplaceAll(s, "\n", "\r\n") },
	} {
		if got := fingerprintOf(t, with(f)); got != want {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
	changed := map[string]string{"pack.yaml": strings.Replace(notesManifest, "Notes.", "Note.", 1), "templates/note.md": notesTemplate}
	if fingerprintOf(t, changed) == want {
		t.Error("a word changed in the manifest does not change the fingerprint")
	}
	changed = map[string]string{"pack.yaml": notesManifest, "templates/note.md": "{{ What the note said. }}\n"}
	if fingerprintOf(t, changed) == want {
		t.Error("a word changed in the template does not change the fingerprint")
	}
}

// Files are taken in the byte order of their paths, whatever order they are given in.
func TestFingerprintOrder(t *testing.T) {
	files := map[string]string{"pack.yaml": "a\n", "templates/B.md": "b\n", "templates/a.md": "c\n"}
	read := func(p string) ([]byte, error) { return []byte(files[p]), nil }
	first, _ := Fingerprint([]string{"pack.yaml", "templates/B.md", "templates/a.md"}, read)
	for _, order := range [][]string{{"templates/a.md", "pack.yaml", "templates/B.md"}, {"templates/B.md", "templates/a.md", "pack.yaml"}} {
		if got, _ := Fingerprint(order, read); got != first {
			t.Errorf("%v: got %s, want %s", order, got, first)
		}
	}
	if fmt.Sprint(first) == "" {
		t.Fatal("empty")
	}
}
