package history

import (
	"testing"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/testrepo"
)

func TestAdoption(t *testing.T) {
	dir := testrepo.New(t, testrepo.NotesRepo(""))
	base := testrepo.Commit(t, dir, "base")
	adopted := testrepo.Commit(t, dir, "adopted")
	after := testrepo.Commit(t, dir, "after")
	missing := "0123456789abcdef0123456789abcdef01234567"
	for _, c := range []struct {
		name, recorded, base string
		profiled             bool
		at                   string
		adopting, reported   bool
	}{
		{"nothing recorded, no profile at the base", "", base, false, "", true, false},
		{"nothing recorded, a profile at the base", "", base, true, "", false, false},
		{"a commit that is not there", missing, base, false, "", true, true},
		{"a base older than the adoption commit", adopted, base, false, adopted, false, false},
		{"the adoption commit as the base", adopted, adopted, true, "", false, false},
		{"a base after the adoption commit", adopted, after, true, "", false, false},
	} {
		_, m := testrepo.Load(t, dir)
		m.Profile.Adopted = c.recorded
		at, adopting, diags := Adoption(m, dir, c.base, c.profiled)
		reported := len(diags) == 1 && diags[0].Rule == diag.HistoryAdoptionCommit && *diags[0].Detail == missing && diags[0].Node == nil
		if at != c.at || adopting != c.adopting || reported != c.reported || (!c.reported && len(diags) > 0) {
			t.Errorf("%s: at %q, adopting %v, %v", c.name, at, adopting, diags)
		}
	}
}

// A node that the base lacks and the adoption commit has is paired with its version there, and
// read from that commit; a node that neither has is new.
func TestPairAdopted(t *testing.T) {
	files := testrepo.NotesRepo("")
	dir := testrepo.New(t, files)
	baseID := testrepo.Commit(t, dir, "base")
	testrepo.Write(t, dir, map[string]string{"docs/notes/NOTE-1.md": testrepo.Note("1", "open")})
	adoptedID := testrepo.Commit(t, dir, "adopted")
	testrepo.Write(t, dir, map[string]string{"docs/notes/NOTE-2.md": testrepo.Note("2", "gone")})
	r, m := testrepo.Load(t, dir)
	graph := func(id string) (*repo.Repo, *documents.Graph) {
		at, env := repo.AtCommit(dir, id)
		if env != nil {
			t.Fatal(env)
		}
		t.Cleanup(func() { at.Close() })
		_, _, g := documents.Check(at, m)
		return at, g
	}
	_, head := func() (*repo.Repo, *documents.Graph) { _, _, g := documents.Check(r, m); return r, g }()
	_, base := graph(baseID)
	adoptedRepo, adopted := graph(adoptedID)
	matched := match(head, base)
	pairAdopted(&matched, &Version{Repo: adoptedRepo, Graph: adopted})
	if len(matched.pairs) != 1 || matched.pairs[0].head.ID != "NOTE-1" || matched.pairs[0].from != adoptedRepo {
		t.Errorf("pairs %+v", matched.pairs)
	}
	if len(matched.added) != 1 || matched.added[0].ID != "NOTE-2" || len(matched.deleted) != 0 {
		t.Errorf("added %v, deleted %v", matched.added, matched.deleted)
	}
	got := Check(m, head, base, nil, r, nil, &Version{Repo: adoptedRepo, Graph: adopted})
	if len(got) != 1 || got[0].Rule != diag.HistoryNewStatus || *got[0].Node != "NOTE-2" {
		t.Errorf("%v", got)
	}
}
