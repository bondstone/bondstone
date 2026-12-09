package code

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rogpeppe/go-internal/txtar"
)

// fixture reads one fixture of testdata/regions: the file code, and the file regions, one line
// per tag in line order, "<line of the tag> <first>-<last>" or "<line of the tag> none".
func fixture(t *testing.T, name string) (code []byte, regions string) {
	t.Helper()
	ar, err := txtar.ParseFile(filepath.Join("testdata", "regions", name+".txtar"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range ar.Files {
		switch f.Name {
		case "code":
			code = f.Data
		case "regions":
			regions = string(f.Data)
		}
	}
	return code, regions
}

// regionsOf gives the regions of the tags of a file, as a fixture's file regions writes them.
func regionsOf(b []byte) string {
	var out strings.Builder
	for _, tag := range Parse(b, BuiltinMarks).Tags {
		if tag.Covers() {
			fmt.Fprintf(&out, "%d %d-%d\n", tag.Line, tag.First, tag.Last)
		} else {
			fmt.Fprintf(&out, "%d none\n", tag.Line)
		}
	}
	return out.String()
}

func expectRegions(t *testing.T, name string) {
	t.Helper()
	code, want := fixture(t, name)
	if got := regionsOf(code); got != want {
		t.Errorf("regions:\n%s\nwant:\n%s", got, want)
	}
}

func TestRegions(t *testing.T) {
	// Scenario: A block
	t.Run("a-block", func(t *testing.T) { expectRegions(t, "a-block") })
	// Scenario: Tags directly under each other
	t.Run("tags-directly-under-each-other", func(t *testing.T) { expectRegions(t, "tags-directly-under-each-other") })
	// Scenario: A tag inside a block
	t.Run("a-tag-inside-a-block", func(t *testing.T) { expectRegions(t, "a-tag-inside-a-block") })
	// Scenario: A neighbour
	t.Run("a-neighbour", func(t *testing.T) { expectRegions(t, "a-neighbour") })
	// Scenario: A line at the margin inside a block
	t.Run("a-line-at-the-margin-inside-a-block", func(t *testing.T) { expectRegions(t, "a-line-at-the-margin-inside-a-block") })
	// Scenario: The whole file
	t.Run("the-whole-file", func(t *testing.T) { expectRegions(t, "the-whole-file") })
	// Scenario: No code
	t.Run("no-code", func(t *testing.T) { expectRegions(t, "no-code") })
	// Scenario: Only blank lines below
	t.Run("only-blank-lines-below", func(t *testing.T) { expectRegions(t, "only-blank-lines-below") })
	// Scenario: A tab counts as one
	t.Run("a-tab-counts-as-one", func(t *testing.T) { expectRegions(t, "a-tab-counts-as-one") })
	// Scenario: Line endings do not move a region
	t.Run("line-endings-do-not-move-a-region", func(t *testing.T) {
		code, want := fixture(t, "line-endings-do-not-move-a-region")
		crlf := append([]byte{0xEF, 0xBB, 0xBF}, bytes.ReplaceAll(code, []byte("\n"), []byte("\r\n"))...)
		// Line 5 holds a CR alone between two statements, which ends no line.
		lone := bytes.Replace(code, []byte("import json\n"), []byte("import json\rimport os\n"), 1)
		for name, b := range map[string][]byte{"LF": code, "CRLF and a byte-order mark": crlf, "a CR alone": lone} {
			if got := regionsOf(b); got != want {
				t.Errorf("%s: regions:\n%s\nwant:\n%s", name, got, want)
			}
		}
	})
}
