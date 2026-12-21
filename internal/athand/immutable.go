package athand

import (
	"slices"

	"github.com/bondstone/bondstone/internal/documents"
)

// immutableOf says whether a listed document may no longer be edited, judged as the check
// judges it: with a base by its version there, so that a document that the base does not have
// is not immutable, and without one as the working tree has it. It gives nil for a document
// that may be edited, and for an item.
// bondstone: REQ-AGT-004
func immutableOf(in Input, n *documents.Node) *Immutable {
	if n.Item {
		return nil
	}
	if in.Change != nil {
		n = in.Change.Base(n)
	}
	if n == nil {
		return nil
	}
	trait := n.Type.Traits.Immutable
	if trait == nil || !n.StatusKnown || !slices.Contains(trait.Statuses, n.Status) {
		return nil
	}
	// The fields as the type writes them, status first; without any, only the status.
	fields := []string{}
	if len(trait.Fields) == 0 || slices.Contains(trait.Fields, "status") {
		fields = append(fields, "status")
	}
	for _, f := range trait.Fields {
		if f != "status" {
			fields = append(fields, f)
		}
	}
	return &Immutable{Status: n.Status, Fields: fields, Supersede: n.Type.Traits.Supersedable != nil}
}
