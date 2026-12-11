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
// the file of no view, compared exactly as git records it. A path that differs from a view's
// file only in case is skipped when the working tree holds the view's file, named as the view
// names it, and nothing named as the path, as where the file system ignores case: git lists the
// old name of a file renamed in case until the rename is staged, and deleting it would delete the
// view. Only the first line of a file is read.
// bondstone: REQ-VEW-009
func Orphans(r *repo.Repo, made []Made) []Orphan {
	written := map[string]bool{}
	folded := map[string][]string{}
	for _, m := range made {
		written[m.File] = true
		folded[strings.ToLower(m.File)] = append(folded[strings.ToLower(m.File)], m.File)
	}
	var out []Orphan
	for path := range r.Files {
		if written[path] || sameFileAs(r, path, folded[strings.ToLower(path)]) {
			continue
		}
		if view, ok := orphanView(r, path); ok {
			out = append(out, Orphan{File: path, View: view})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].File < out[j].File })
	return out
}

// sameFileAs tells whether a path names, in the working tree, the file of a view that differs
// from it only in case, under the name the view gives it: so the path is only another spelling
// of the view's file, which holds no file named as the path.
func sameFileAs(r *repo.Repo, path string, files []string) bool {
	if len(files) == 0 || named(r, path) {
		return false
	}
	fi, err := os.Lstat(abs(r, path))
	if err != nil {
		return false
	}
	for _, f := range files {
		if gi, err := os.Lstat(abs(r, f)); err == nil && os.SameFile(fi, gi) && named(r, f) {
			return true
		}
	}
	return false
}

// named tells whether every folder and the file of a path are named in the working tree exactly
// as the path spells them, case included.
func named(r *repo.Repo, path string) bool {
	dir := ""
	for _, part := range strings.Split(path, "/") {
		entries, err := os.ReadDir(abs(r, dir))
		if err != nil {
			return false
		}
		found := false
		for _, e := range entries {
			if e.Name() == part {
				found = true
				break
			}
		}
		if !found {
			return false
		}
		dir = strings.TrimPrefix(dir+"/"+part, "/")
	}
	return true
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
