package code

import (
	"path/filepath"
	"testing"

	"github.com/rogpeppe/go-internal/txtar"
)

// Each fixture holds a file in each parent of a merge, none where the parent lacks it, the file
// in the merge, and the ids that the merge touches.
func TestMergeTouched(t *testing.T) {
	names := []string{"clean-two-tags", "clean-one-tag", "resolved-conflict", "removed-against-both",
		"removed-against-one", "missing-parent-adds", "missing-parent-takes", "ids-once"}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			ar, err := txtar.ParseFile(filepath.Join("testdata", "merge", name+".txtar"))
			if err != nil {
				t.Fatal(err)
			}
			files := map[string][]byte{}
			for _, f := range ar.Files {
				files[f.Name] = f.Data
			}
			parents := []*File{Parse(files["parent-1"], BuiltinMarks), Parse(files["parent-2"], BuiltinMarks)}
			got := lineEach(MergeTouched(parents, Parse(files["merge"], BuiltinMarks)))
			if got != string(files["touched"]) {
				t.Errorf("touched:\n%s\nwant:\n%s", got, files["touched"])
			}
		})
	}
}
