package documents

import (
	"path"
	"slices"

	"github.com/bondstone/bondstone/internal/markdown"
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
		for _, e := range entries {
			var holds bool
			switch {
			case e.Exists != nil:
				holds = c.repo.Present(path.Join(path.Dir(d.Path), e.Exists.Text))
			case e.TasksDone != nil:
				holds = c.tasksDone(path.Join(path.Dir(d.Path), e.TasksDone.Text))
			}
			if holds {
				n.Status = e.Status
				break
			}
		}
	}
}

// tasksDone tells whether a file holds at least one task and every task is ticked. A file
// that cannot be read, or is a symbolic link, holds none.
// bondstone: REQ-DOC-013
func (c *checker) tasksDone(file string) bool {
	b, err := c.repo.Read(file)
	if err != nil {
		return false
	}
	src, err := text.NewSource(file, b)
	if err != nil {
		return false
	}
	tasks := markdown.Tasks(src.Text)
	return len(tasks) > 0 && !slices.ContainsFunc(tasks, func(t markdown.Task) bool { return !t.Done })
}
