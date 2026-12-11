package views

import (
	"bufio"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
)

// Orphans gives the generated files that no view in use writes, sorted by path: the Markdown
// files of this repository whose first line says that a view generated them, and whose path is
// the file of no view, compared exactly as git records it. Only that line of a file is read.
// bondstone: REQ-VEW-009
func Orphans(r *repo.Repo, made []Made) []Orphan {
	written := map[string]bool{}
	for _, m := range made {
		written[m.File] = true
	}
	var out []Orphan
	for path, e := range r.Files {
		if !strings.HasSuffix(path, ".md") || written[path] || e.Symlink || e.Gitlink || r.InOther(path) || !r.Present(path) {
			continue
		}
		if view, ok := text.GeneratedView(firstLine(abs(r, path))); ok {
			out = append(out, Orphan{File: path, View: view})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].File < out[j].File })
	return out
}

// firstLine reads a file up to its first LF, and no more than a first line of a generated file
// could ever take; nothing when it cannot be read.
func firstLine(file string) []byte {
	if fi, err := os.Lstat(file); err != nil || !fi.Mode().IsRegular() {
		return nil
	}
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()
	line, err := bufio.NewReader(f).ReadSlice('\n')
	if err != nil && err != io.EOF {
		return nil
	}
	return line
}
