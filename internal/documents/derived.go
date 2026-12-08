package documents

import (
	"errors"
	"path"
	"slices"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/markdown"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
)

// derive gives each document of a type with a derived status the status of the first entry
// whose condition holds, or none. Files are relative to the document's folder.
// bondstone: REQ-DOC-013
func (c *checker) derive() {
	for _, d := range c.graph.Documents {
		entries := d.Type.Traits.DerivedStatus
		if len(entries) == 0 {
			continue
		}
		n := d.Node
		n.Status, n.StatusKnown, n.StatusPlace = "", true, n.place()
		read := map[string]bool{} // the task files read, so that each is reported once
		for _, e := range entries {
			var holds bool
			switch {
			case e.Exists != nil:
				holds = c.repo.Present(path.Join(path.Dir(d.Path), e.Exists.Text))
			case e.TasksDone != nil:
				holds = c.tasksDone(n, path.Join(path.Dir(d.Path), e.TasksDone.Text), read)
			}
			if holds {
				n.Status = e.Status
				break
			}
		}
	}
}

// tasksDone tells whether a file holds at least one task and every task is ticked. A file that
// does not exist holds none. One that exists but cannot be read, such as a symbolic link or a
// file that is not UTF-8, holds none either, and is reported on the node, once.
// bondstone: REQ-DOC-013
func (c *checker) tasksDone(n *Node, file string, read map[string]bool) bool {
	if !c.repo.Present(file) {
		return false
	}
	report := func(hint, format string, args ...any) {
		if !read[file] {
			c.report(finding{rule: diag.DocumentUnreadable, at: text.FileOnly(file), node: n, hint: hint}, format, args...)
		}
	}
	defer func() { read[file] = true }()
	b, err := c.repo.Read(file)
	switch {
	case errors.Is(err, repo.ErrSymlink):
		report("Replace the symbolic link with the file itself.",
			"%s, which the status of %s follows from, is a symbolic link, which bondstone does not follow", file, n.name())
		return false
	case err != nil:
		report("Make the file readable, or remove it from the repository.",
			"%s, which the status of %s follows from, cannot be read: %v", file, n.name(), err)
		return false
	}
	src, err := text.NewSource(file, b)
	if err != nil {
		report("Save the file as UTF-8.", "%s, which the status of %s follows from, is not UTF-8", file, n.name())
		return false
	}
	tasks := markdown.Tasks(src.Text)
	return len(tasks) > 0 && !slices.ContainsFunc(tasks, func(t markdown.Task) bool { return !t.Done })
}
