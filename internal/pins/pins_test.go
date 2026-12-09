package pins

import (
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/semver"
)

func pin(kind, name, version, fp string) Pin {
	return Pin{Kind: kind, Name: name, Version: semver.MustParseVersion(version), Source: Source, Fingerprint: fp}
}

// The plan of an update.
func TestPlan(t *testing.T) {
	current := []Pin{pin("pack", "adr", "1.0.0", "sha256:a"), pin("pack", "old", "1.0.0", "sha256:o"), pin("pack", "same", "1.0.0", "sha256:s"), pin("bridge", "b", "1.0.0", "sha256:b")}
	wanted := []Pin{pin("pack", "adr", "1.1.0", "sha256:a2"), pin("pack", "same", "1.0.0", "sha256:s"), pin("pack", "new", "1.0.0", "sha256:n"), pin("bridge", "b", "1.0.0", "sha256:b2")}

	changes, unchanged, unknown, next := Plan(current, wanted, nil)
	var got []string
	for _, c := range changes {
		line := c.Action + " " + c.Kind + " " + c.Name + " " + c.Version.String()
		if c.Previous != nil {
			line += " from " + c.Previous.String()
		}
		if c.ContentOnly {
			line += " content"
		}
		got = append(got, line)
	}
	want := []string{"moved pack adr 1.1.0 from 1.0.0", "pinned pack new 1.0.0", "unpinned pack old 1.0.0", "moved bridge b 1.0.0 from 1.0.0 content"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("changes:\n got %v\nwant %v", got, want)
	}
	if unchanged != 1 || len(unknown) != 0 || len(next) != 4 {
		t.Errorf("unchanged %d, unknown %v, next %d; want 1, none, 4", unchanged, unknown, len(next))
	}

	// With names, only those pins change, and a name that nothing has is returned.
	changes, unchanged, unknown, next = Plan(current, wanted, []string{"adr", "nosuch"})
	if len(changes) != 1 || changes[0].Name != "adr" || unchanged != 3 || len(unknown) != 1 || unknown[0] != "nosuch" {
		t.Errorf("names: changes %v, unchanged %d, unknown %v", changes, unchanged, unknown)
	}
	if len(next) != 4 { // adr, old, same, b stay pins
		t.Errorf("names: next %v", next)
	}
}

// The file of pins.
func TestEncode(t *testing.T) {
	pins := []Pin{pin("preset", "starter", "1.0.0", "sha256:3"), pin("pack", "notes", "1.0.0", "sha256:1"), pin("bridge", "x", "1.0.0", "sha256:2")}
	want := Header + "\npins:\n" +
		"  - kind: pack\n    name: notes\n    version: 1.0.0\n    source: library\n    fingerprint: sha256:1\n" +
		"  - kind: bridge\n    name: x\n    version: 1.0.0\n    source: library\n    fingerprint: sha256:2\n" +
		"  - kind: preset\n    name: starter\n    version: 1.0.0\n    source: library\n    fingerprint: sha256:3\n"
	if got := string(Encode(pins, nil)); got != want {
		t.Errorf("LF:\n got %q\nwant %q", got, want)
	}
	old := []byte("\xEF\xBB\xBF# x\r\npins:\r\n")
	got := string(Encode(pins, old))
	if !strings.HasPrefix(got, "\xEF\xBB\xBF") || strings.ReplaceAll(strings.TrimPrefix(got, "\xEF\xBB\xBF"), "\r\n", "\n") != want {
		t.Errorf("CRLF and a byte-order mark: %q", got)
	}
	if strings.Contains(string(Encode(pins, []byte("a\nb\r\n"))), "\r") {
		t.Error("an old file with LF in its first line gave CRLF")
	}
	if Encode(nil, old) != nil {
		t.Error("no pin left must give nil")
	}
}
