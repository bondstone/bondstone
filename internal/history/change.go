package history

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
)

// The kinds of change of a file or a node.
const (
	Added    = "added"
	Modified = "modified"
	Deleted  = "deleted"
)

// FileChange is a file that the change added, modified or deleted.
type FileChange struct {
	Path string // in the working tree, or at the base when deleted
	Kind string // Added, Modified or Deleted
}

// NodeChange is a node that the change added, modified or deleted.
type NodeChange struct {
	Node *documents.Node // of the working tree; of the base when deleted
	Kind string          // Added, Modified or Deleted
}

// Change is what differs between the base commit and the working tree.
type Change struct {
	HeadRepo, BaseRepo   *repo.Repo
	HeadGraph, BaseGraph *documents.Graph
	Files                []FileChange // sorted by path; moves left out
	Nodes                []NodeChange // in the order of the graphs' nodes, head first

	base map[*documents.Node]*documents.Node // the readable base version of a node
	head map[*documents.Node]*documents.Node // the node of the working tree that a base node is
	kind map[*documents.Node]string          // how a node changed
	disk *onDisk                             // what its comparisons learned of the working tree
}

// Changes gives what the change from the base to the working tree did.
func Changes(m *config.Model, head, base *repo.Repo, headGraph, baseGraph *documents.Graph) *Change {
	c := &Change{HeadRepo: head, BaseRepo: base, HeadGraph: headGraph, BaseGraph: baseGraph,
		base: map[*documents.Node]*documents.Node{}, head: map[*documents.Node]*documents.Node{},
		kind: map[*documents.Node]string{}, disk: newOnDisk()}
	c.Files = changedFiles(c.disk, head, base)
	c.matchNodes()
	return c
}

// Base gives the version of a node at the base when it can be read, a deleted node itself, and
// nil otherwise.
func (c *Change) Base(n *documents.Node) *documents.Node { return c.base[n] }

// Head gives the node of the working tree that a node of the base is, or nil when the change
// deleted it.
func (c *Change) Head(n *documents.Node) *documents.Node { return c.head[n] }

// KindOf tells how a node changed: Added, Modified, Deleted, or "" when it did not.
func (c *Change) KindOf(n *documents.Node) string { return c.kind[n] }

// changedFiles compares the files of the base commit with those of the working tree: a path
// that only one of them has is added or deleted, and one that both have is modified when its
// content differs, line endings, a byte-order mark and the LF at the end apart. A file whose
// bytes are those of the blob of the base is the same without reading the blob; what disk
// remembers of the working tree is looked at and read only once. A deleted and an added file
// with the same content are one file moved, which changes nothing.
// bondstone: REQ-RUL-025
func changedFiles(disk *onDisk, head, base *repo.Repo) []FileChange {
	now, then := filesOf(disk, head), filesOf(disk, base)
	var out []FileChange
	var added, deleted []string
	for path := range now {
		if !then[path] {
			added = append(added, path)
			continue
		}
		object := base.Files[path].Object
		if id, err := disk.idOf(head, path, len(object)); err == nil && id == object {
			continue
		}
		is, errIs := head.Content(path)
		was, errWas := base.Content(path)
		if errIs != nil || errWas != nil || !bytes.Equal(Normalise(was), Normalise(is)) {
			out = append(out, FileChange{Path: path, Kind: Modified})
		}
	}
	for path := range then {
		if !now[path] {
			deleted = append(deleted, path)
		}
	}
	slices.Sort(added)
	slices.Sort(deleted)
	added, deleted = withoutMoves(added, deleted, head.Content, base.Content)
	for _, path := range added {
		out = append(out, FileChange{Path: path, Kind: Added})
	}
	for _, path := range deleted {
		out = append(out, FileChange{Path: path, Kind: Deleted})
	}
	slices.SortFunc(out, func(a, b FileChange) int { return strings.Compare(a.Path, b.Path) })
	return out
}

// filesOf gives the paths that a change compares: those of the file set that are there, but no
// submodule and nothing of another repository.
// bondstone: REQ-RUL-025
func filesOf(disk *onDisk, r *repo.Repo) map[string]bool {
	out := map[string]bool{}
	for path, e := range r.Files {
		if !e.Gitlink && !r.InOther(path) && disk.there(r, path) {
			out[path] = true
		}
	}
	return out
}

// withoutMoves takes out of the added and the deleted paths, both sorted, each pair of the same
// content: each deleted path in order takes the first added path in order that has it. A file
// that moved and changed stays deleted and added.
// bondstone: REQ-RUL-025
func withoutMoves(added, deleted []string, now, then func(string) ([]byte, error)) (stillAdded, stillDeleted []string) {
	if len(added) == 0 || len(deleted) == 0 {
		return added, deleted
	}
	byContent := map[string][]string{}
	for _, path := range added {
		if b, err := now(path); err == nil {
			key := string(Normalise(b))
			byContent[key] = append(byContent[key], path)
		}
	}
	moved := map[string]bool{}
	for _, path := range deleted {
		b, err := then(path)
		if err != nil {
			stillDeleted = append(stillDeleted, path)
			continue
		}
		key := string(Normalise(b))
		if to := byContent[key]; len(to) > 0 {
			moved[to[0]], byContent[key] = true, to[1:]
			continue
		}
		stillDeleted = append(stillDeleted, path)
	}
	for _, path := range added {
		if !moved[path] {
			stillAdded = append(stillAdded, path)
		}
	}
	return stillAdded, stillDeleted
}

// Normalise gives content as a change compares it: without a UTF-8 byte-order mark at the
// start, with an LF after the last line, and without the CR directly before an LF. It never
// changes the bytes it is given.
// bondstone: REQ-RUL-025
func Normalise(b []byte) []byte {
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
	if len(b) > 0 && b[len(b)-1] != '\n' {
		b = append(b[:len(b):len(b)], '\n')
	}
	return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
}

// blobID gives the id that git gives a blob of these bytes, in a repository whose ids have size
// hex digits: SHA-1, or SHA-256.
func blobID(content []byte, size int) string {
	var h hash.Hash = sha1.New()
	if size == 2*sha256.Size {
		h = sha256.New()
	}
	fmt.Fprintf(h, "blob %d\x00", len(content))
	h.Write(content)
	return hex.EncodeToString(h.Sum(nil))
}

// matchNodes says which nodes the change added, modified and deleted, matching them with their
// base versions as the checks of history do. A node is modified when the text of its document
// differs, or a file that its derived status reads; an item whenever its document is. A node
// whose base version cannot be read has none: one of a file of the base that was not loaded is
// modified when the file differs.
// bondstone: REQ-RUL-025
func (c *Change) matchNodes() {
	matched := match(c.HeadGraph, c.BaseGraph)
	was := map[*documents.Node]*documents.Node{}
	for _, p := range matched.pairs {
		was[p.head], c.head[p.base] = p.base, p.head
	}
	differs := map[string]bool{} // the paths of the files that changed
	for _, f := range c.Files {
		differs[f.Path] = true
	}
	documentChanged := func(head, base *documents.Document) bool {
		return !bytes.Equal(Normalise([]byte(head.Source.Text)), Normalise([]byte(base.Source.Text))) ||
			companions(head, base, c.HeadRepo, c.BaseRepo) != nil
	}
	// The nodes of a graph list each document before its items.
	for _, n := range c.HeadGraph.Nodes {
		kind := ""
		b := was[n]
		path := n.Document.Path
		switch {
		case b != nil:
			if documentChanged(n.Document, b.Document) || c.kind[n.Document.Node] == Modified {
				kind = Modified
			}
			if b.Type.Traits.Lifecycle == nil || b.StatusKnown {
				c.base[n] = b
			}
		case c.BaseRepo.Present(path) && c.BaseGraph.Path[path] == nil:
			if differs[path] {
				kind = Modified
			}
		default:
			kind = Added
		}
		if kind != "" {
			c.kind[n] = kind
			c.Nodes = append(c.Nodes, NodeChange{Node: n, Kind: kind})
		}
	}
	for _, n := range matched.deleted {
		if n.Type.Traits.Lifecycle == nil || n.StatusKnown {
			c.base[n] = n
		}
		c.kind[n] = Deleted
		c.Nodes = append(c.Nodes, NodeChange{Node: n, Kind: Deleted})
	}
}
