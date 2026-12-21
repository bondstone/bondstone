package repo

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
)

// Commit is a commit as its object stores it.
type Commit struct {
	ID      string   // its full id
	Parents []string // their full ids, in the order of the object
	Message string   // without a byte-order mark at its start, and with CRLF read as LF
}

// ChangeCommits gives the id of HEAD, and the commits of a change: those that HEAD reaches and
// the commit base does not, each before those that descend from it and otherwise in the order of
// their ids. Parents and messages are read from the objects, so that no setting of git and no
// replace ref changes what is read.
// bondstone: REQ-EXM-001
func ChangeCommits(root, base string) (head string, commits []Commit, env *diag.EnvError) {
	failed := func(err error) *diag.EnvError {
		return &diag.EnvError{
			Message: "git could not read the commits of the change: " + err.Error(),
			Hint:    "Make sure that this clone holds the whole change, such as with git fetch --unshallow, and run again.",
		}
	}
	head, ok := commitOf(root, "HEAD")
	if !ok {
		return "", nil, failed(fmt.Errorf("HEAD names no commit"))
	}
	out, err := git(root, "rev-list", head, "^"+base)
	if err != nil {
		return "", nil, failed(err)
	}
	objects := &catFile{root: root}
	defer objects.close()
	found := map[string]Commit{}
	for _, id := range strings.Fields(string(out)) {
		b, err := objects.read(id)
		if err != nil {
			return "", nil, failed(err)
		}
		found[id] = parseCommit(id, string(b))
	}
	return head, byAncestry(found), nil
}

// parseCommit reads a commit object: its headers, one to a line, then an empty line and the
// message.
// bondstone: REQ-EXM-001
func parseCommit(id, object string) Commit {
	headers, message, _ := strings.Cut(object, "\n\n")
	c := Commit{ID: id}
	for _, line := range strings.Split(headers, "\n") {
		if parent, ok := strings.CutPrefix(line, "parent "); ok {
			c.Parents = append(c.Parents, parent)
		}
	}
	c.Message = strings.ReplaceAll(strings.TrimPrefix(message, "\xEF\xBB\xBF"), "\r\n", "\n")
	return c
}

// byAncestry orders commits so that each stands before those that descend from it: of those
// whose parents all stand already, the one with the smallest id comes next.
// bondstone: REQ-EXM-001
func byAncestry(commits map[string]Commit) []Commit {
	waiting := map[string]int{} // how many parents of a commit do not stand yet
	children := map[string][]string{}
	var ready []string
	for id, c := range commits {
		for _, p := range c.Parents {
			if _, ok := commits[p]; ok {
				waiting[id]++
				children[p] = append(children[p], id)
			}
		}
		if waiting[id] == 0 {
			ready = append(ready, id)
		}
	}
	slices.Sort(ready)
	var out []Commit
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		out = append(out, commits[id])
		for _, child := range children[id] {
			if waiting[child]--; waiting[child] == 0 {
				at, _ := slices.BinarySearch(ready, child)
				ready = slices.Insert(ready, at, child)
			}
		}
	}
	return out
}
