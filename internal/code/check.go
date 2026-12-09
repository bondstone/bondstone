package code

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
)

// Check reads the code of the repository and gives what the checks of code find: the ids that
// tags name, the tags that cover no code, and the nodes that need code and have no tag.
func Check(r *repo.Repo, m *config.Model, g *documents.Graph) ([]diag.Diagnostic, map[string]bool) {
	var diags []diag.Diagnostic
	covered := map[string]bool{}
	for _, path := range Files(r, m) {
		b, err := r.Read(path)
		if err != nil {
			continue // not read, and nothing is reported about a code file's content
		}
		f := Parse(b, Marks(m, path))
		diags = append(diags, checkIDs(path, f, g)...)
		diags = append(diags, checkRegions(path, f)...)
		for _, t := range f.Tags {
			if t.Covers() {
				for _, id := range t.IDs {
					covered[id.Text] = true
				}
			}
		}
	}
	return append(diags, checkCoverage(g, covered)...), covered
}

// checkIDs checks each id of each tag of a file, whether or not the tag covers code: an id
// that names no node, unless its document is not loaded, a node whose type is not
// code-traceable, and a node that is retired. Each is at the id, on the code file.
// bondstone: REQ-TAG-005
func checkIDs(path string, f *File, g *documents.Graph) []diag.Diagnostic {
	var diags []diag.Diagnostic
	for _, t := range f.Tags {
		for _, id := range t.IDs {
			at := text.Place{File: path, Line: t.Line, Column: id.Column}
			nodes := g.ByID[id.Text]
			if len(nodes) == 0 {
				if !g.Known[id.Text] {
					diags = append(diags, tagProblem(diag.CodeUnknownNode, at, id.Text,
						fmt.Sprintf("the tag names %s, which is no node", id.Text),
						fmt.Sprintf("Write the id of an existing node in the tag, or remove %s from it.", id.Text)))
				}
				continue
			}
			n := nodes[0] // a second node with the id is an id.duplicate already
			ct := n.Type.Traits.CodeTraceable
			switch {
			case ct == nil:
				diags = append(diags, tagProblem(diag.CodeNotTraceable, at, id.Text,
					fmt.Sprintf("the tag names %s, whose type %s is not code-traceable", id.Text, n.Type.Name),
					fmt.Sprintf("Tag code only for nodes of a code-traceable type; remove %s from the tag.", id.Text)))
			case slices.Contains(ct.Retired, n.Status):
				diags = append(diags, tagProblem(diag.CodeRetired, at, id.Text,
					fmt.Sprintf("the tag names %s, which is %s and no longer needs code", id.Text, n.Status),
					fmt.Sprintf("Remove %s from the tag, and remove the code it covers if nothing else needs it.", id.Text)))
			}
		}
	}
	return diags
}

// checkRegions reports each tag of a file that covers no code, at the column of bondstone:.
// bondstone: REQ-TAG-006
func checkRegions(path string, f *File) []diag.Diagnostic {
	var diags []diag.Diagnostic
	for _, t := range f.Tags {
		if t.Covers() {
			continue
		}
		var ids []string
		for _, id := range t.IDs {
			ids = append(ids, id.Text)
		}
		joined := strings.Join(ids, ", ")
		diags = append(diags, tagProblem(diag.CodeEmptyRegion, text.Place{File: path, Line: t.Line, Column: t.Column}, joined,
			fmt.Sprintf("the tag of %s covers no code", joined),
			"Put the tag directly above the code it names, with no blank line between them, or, to cover the whole file, above everything but comments, followed by a blank line."))
	}
	return diags
}

// tagProblem gives a problem of a tag: on the code file, on no node, with the id or ids as the
// detail, and no fix, since no command fixes a tag.
func tagProblem(rule string, at text.Place, detail, message, hint string) diag.Diagnostic {
	c, _ := diag.LookupCheck(rule)
	return diag.Diagnostic{Rule: rule, Severity: c.Default, Place: at, Message: message, Hint: hint, Detail: &detail}
}

// checkCoverage reports each node of a code-traceable type that needs code and that no tag
// that covers code names. A node needs code when its status is under needs-code or, when the
// trait lists none, when its status is not under retired. It is at the document without a
// line, or at the heading of an item, at the severity of the trait, or warn.
// bondstone: REQ-TAG-007
func checkCoverage(g *documents.Graph, covered map[string]bool) []diag.Diagnostic {
	var diags []diag.Diagnostic
	for _, n := range g.Nodes {
		ct := n.Type.Traits.CodeTraceable
		if n.ID == "" || ct == nil || covered[n.ID] {
			continue
		}
		if len(ct.NeedsCode) > 0 && !slices.Contains(ct.NeedsCode, n.Status) ||
			len(ct.NeedsCode) == 0 && slices.Contains(ct.Retired, n.Status) {
			continue
		}
		message := fmt.Sprintf("%s needs code, and no tag that covers code names it", n.ID)
		if n.Status != "" {
			message = fmt.Sprintf("%s is %s, which needs code, and no tag that covers code names it", n.ID, n.Status)
		}
		hint := fmt.Sprintf("Tag the code that implements %s with a comment line \"bondstone: %s\" directly above it; a file is read for tags only when code.include in the profile names it.", n.ID, n.ID)
		if len(ct.NeedsCode) > 0 {
			hint += fmt.Sprintf(" If %s is not built yet, give it a status that needs no code.", n.ID)
		}
		at := text.FileOnly(n.Document.Path)
		if n.Item {
			at = n.Heading
		}
		id := n.ID
		sev := diag.Warn
		if ct.Severity != "" {
			sev = diag.Severity(ct.Severity)
		}
		diags = append(diags, diag.Diagnostic{Rule: diag.CodeUncovered, Severity: sev, Place: at,
			Message: message, Hint: hint, Node: &id})
	}
	return diags
}
