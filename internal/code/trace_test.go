package code

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/rogpeppe/go-internal/txtar"
)

// traceFixture gives the files of one fixture of testdata/trace.
func traceFixture(t *testing.T, name string) map[string][]byte {
	t.Helper()
	ar, err := txtar.ParseFile(filepath.Join("testdata", "trace", name+".txtar"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, f := range ar.Files {
		files[f.Name] = f.Data
	}
	return files
}

// lineEach writes ids one to a line, as a fixture does.
func lineEach(ids []string) string {
	var b strings.Builder
	for _, id := range ids {
		b.WriteString(id + "\n")
	}
	return b.String()
}

// Each fixture holds a file before and after a change, and the ids that the change touches.
func TestTouched(t *testing.T) {
	for _, name := range []string{"a-removed-line", "an-added-line", "a-line-outside-every-region", "a-tag-added",
		"a-tag-removed", "nested-regions", "ids-once"} {
		t.Run(name, func(t *testing.T) {
			f := traceFixture(t, name)
			got := lineEach(Touched(Parse(f["before"], BuiltinMarks), Parse(f["after"], BuiltinMarks)))
			if got != string(f["touched"]) {
				t.Errorf("touched:\n%s\nwant:\n%s", got, f["touched"])
			}
		})
	}
}

func TestAllCovering(t *testing.T) {
	f := traceFixture(t, "all-covering")
	if got := lineEach(AllCovering(Parse(f["code"], BuiltinMarks))); got != string(f["covering"]) {
		t.Errorf("covering:\n%s\nwant:\n%s", got, f["covering"])
	}
}
