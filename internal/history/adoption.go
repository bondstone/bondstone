package history

import (
	"fmt"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/repo"
)

// Adoption says how a check against a base treats the adoption of bondstone: at is the adoption
// commit to read, when the base is older than it, and adopting tells whether the change is the
// one that adopts bondstone. base is the base commit, and baseHasProfile whether it holds a
// profile. diags reports an adoption commit that the repository does not have.
func Adoption(m *config.Model, root, base string, baseHasProfile bool) (at string, adopting bool, diags []diag.Diagnostic) {
	recorded := ""
	if m.Profile.Adopted != "" {
		id, ok := repo.CommitOf(root, m.Profile.Adopted)
		if ok {
			recorded = id
		} else {
			diags = missingCommit(m, diags)
		}
	}
	at, adopting = since(root, base, recorded, baseHasProfile)
	return at, adopting, diags
}

// since gives the adoption commit that the base is older than, being one of its ancestors and
// not the commit itself, and whether the change adopts bondstone: without such a commit, the
// base holds no profile.
// bondstone: REQ-ADO-002
func since(root, base, adopted string, baseHasProfile bool) (at string, adopting bool) {
	if adopted != "" && adopted != base && repo.IsAncestor(root, base, adopted) {
		return adopted, false
	}
	return "", !baseHasProfile
}

// missingCommit reports the adoption commit that the repository does not have, at the value of
// adopted in the profile, on no node, at its effective severity.
// bondstone: REQ-ADO-004
func missingCommit(m *config.Model, diags []diag.Diagnostic) []diag.Diagnostic {
	c, _ := diag.LookupCheck(diag.HistoryAdoptionCommit)
	id := m.Profile.Adopted
	return append(diags, diag.Diagnostic{
		Rule: c.ID, Severity: c.Default, Place: m.Profile.AdoptedPlace, Detail: &id,
		Message: fmt.Sprintf("adopted names the commit %s, which this repository does not have", id),
		Hint: "Fetch the history of the target branch, such as with git fetch --unshallow, or record the adoption " +
			"commit again with bondstone baseline --adopted=<rev>.",
	})
}
