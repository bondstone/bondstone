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
	for path := range r.Files {
		if written[path] {
			continue
		}
		if view, ok := orphanView(r, path); ok {
			out = append(out, Orphan{File: path, View: view})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].File < out[j].File })
	return out
}

// orphanView gives the view that the first line of a file names, when the file is a generated
// Markdown file of this repository that Orphans would list, were it the file of no view.
// bondstone: REQ-VEW-009
func orphanView(r *repo.Repo, path string) (view string, ok bool) {
	e, listed := r.Lookup(path)
	if !listed || !strings.HasSuffix(path, ".md") || e.Symlink || e.Gitlink || r.InOther(path) || !r.Present(path) {
		return "", false
	}
	return text.GeneratedView(firstLine(abs(r, path)))
}

// firstLine reads a file up to the end of its first line, at an LF or a CR, as documents are
// read, and no more than a first line of a generated file could ever take; nothing when it
// cannot be read or its first line is longer.
func firstLine(file string) []byte {
	if fi, err := os.Lstat(file); err != nil || !fi.Mode().IsRegular() {
		return nil
	}
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()
	rd := bufio.NewReader(f)
	var line []byte
	for len(line) < firstLineMax {
		c, err := rd.ReadByte()
		if err == io.EOF {
			return line
		}
		if err != nil {
			return nil
		}
		line = append(line, c)
		if c == '\n' || c == '\r' {
			return line
		}
	}
	return nil
}

// firstLineMax is the most bytes that firstLine reads.
const firstLineMax = 4096
