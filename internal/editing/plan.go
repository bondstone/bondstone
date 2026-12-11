// Package editing decides what each editing command changes: from the configuration and the
// graph it gives the bytes of each file to create or edit, or a refusal. It writes nothing.
package editing

import "github.com/bondstone/bondstone/internal/diag"

// Plan is what a command would change.
type Plan struct {
	Created []File // in the order of their paths
	Edited  []File // in the order of their paths
	Part    diag.EditPart
	// Unchanged says that the node was in that status already.
	Unchanged bool
	// Hint is the hint of a refusal because the edit would add an error, when the command has one
	// of its own.
	Hint string
}

// File is a file with the bytes it would hold.
type File struct {
	Path  string // relative to the root, with /
	Bytes []byte
	Nodes []string // the ids created or changed in it
}

// Files gives the bytes of every file of the plan by its path.
func (p *Plan) Files() map[string][]byte {
	out := map[string][]byte{}
	for _, f := range append(append([]File(nil), p.Created...), p.Edited...) {
		out[f.Path] = f.Bytes
	}
	return out
}

// Refusal says why a command changes nothing.
type Refusal struct {
	Message string // ends without a full stop
	Hint    string // ends with a full stop
}

func (r *Refusal) Error() string { return r.Message }
