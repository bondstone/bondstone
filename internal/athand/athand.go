// Package athand lists what the files at hand of an edit concern, from what the check read:
// the files, the nodes with the reasons for which each is listed, which documents may no
// longer be edited, and the id of the next item of every listed document. It writes nothing
// and judges no violation.
package athand

import (
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/history"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/views"
)

// Input is what a listing is made of.
type Input struct {
	Repo  *repo.Repo
	Model *config.Model
	Graph *documents.Graph // of the working tree
	Made  []views.Made
	Paths []string // the files at hand, relative to the root, with /, sorted and unique
	// Change is the change from the base to the working tree, and nil without a base. With a
	// base and no file given, Paths are those of its Files.
	Change *history.Change
}

// File is one file at hand.
type File struct {
	Path     string
	Change   string // history.Added, history.Modified or history.Deleted
	Code     bool
	Document string // its id, or ""
	View     string // the qualified name of the view that generates it, or ""
	Tags     []Tag  // only for a code file
}

// Tag is one tag of a code file at hand.
type Tag struct {
	Line int
	IDs  []string
}

// The kinds of reason for which a node is listed.
const (
	ReasonFile     = "file"
	ReasonTagged   = "tagged"
	ReasonDocument = "document"
	ReasonLink     = "link"
)

// Reason is why a node is listed. Only the fields of its kind are set.
type Reason struct {
	Kind   string
	File   string   // tagged: the file of the tag
	Line   int      // tagged: the line of the tag
	Items  []string // document: the listed items that the document holds
	Source string   // link: the id of the node that writes the link
	Link   string   // link: the key as written
	Target string   // link: the id as written
}

// Node is one listed node.
type Node struct {
	Node      *documents.Node // of the working tree; of the base for a deleted document
	Reasons   []Reason
	Immutable *Immutable
	Changed   *bool // nil without a base
	Next      []Next
}

// Immutable says that a document may no longer be edited.
type Immutable struct {
	Status    string
	Fields    []string // those that may still change
	Supersede bool     // whether bondstone supersede replaces it
}

// Next is the next item of one item type of a listed document.
type Next struct {
	Type    string // the full name of the item type
	ID      string
	HasID   bool // false when the id needs the item's title or fields
	Pattern string
	Section string
	Heading string
}
