package known

import (
	"slices"
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/testrepo"
)

// checkedOut commits the files as the base and reads it with the model of the working tree, which
// then holds now.
func checkedOut(t *testing.T, base, now map[string]string) (*config.Model, *Version) {
	t.Helper()
	dir := testrepo.New(t, base)
	commit := testrepo.Commit(t, dir, "base")
	testrepo.Write(t, dir, now)
	_, m := testrepo.Load(t, dir)
	at, env := repo.AtCommit(dir, commit)
	if env != nil {
		t.Fatal(env)
	}
	t.Cleanup(func() { at.Close() })
	_, _, g := documents.Check(at, m)
	return m, ReadVersion(at, g)
}

func notes(profile, list string) map[string]string {
	files := testrepo.NotesRepo(profile)
	files["docs/notes/NOTE-1.md"] = testrepo.Note("1", "open")
	if list != "" {
		files[".bondstone/known.yaml"] = list
	}
	return files
}

func details(m *config.Model, base, adoption *Version) (out []string) {
	for _, d := range Added(m, base, adoption, &library.Library{}, nil) {
		out = append(out, *d.Detail)
	}
	return out
}

// An entry that the base holds is no addition, whatever the order and the line endings; one that
// only the working tree holds is, on its node or on no node.
func TestAdded(t *testing.T) {
	was := "known:\n  - {rule: section.missing, node: NOTE-1}\n  - {rule: link.broken, node: NOTE-1}\n"
	now := "\ufeffknown:\r\n  - {rule: link.broken, node: NOTE-1}\r\n  - {rule: section.missing, node: NOTE-1}\r\n" +
		"  - {rule: field.missing, node: NOTE-1}\r\n  - {rule: code.unknown-node, file: src/a.go}\r\n"
	m, base := checkedOut(t, notes("", was), map[string]string{".bondstone/known.yaml": now})
	got := Added(m, base, nil, &library.Library{}, nil)
	if len(got) != 2 || *got[0].Node != "NOTE-1" || got[1].Node != nil || got[0].Place.Line != 4 || got[1].Place.Column != 3 {
		t.Fatalf("%+v", got)
	}
	if want := []string{"field.missing on NOTE-1", "code.unknown-node in src/a.go"}; !slices.Equal(details(m, base, nil), want) {
		t.Errorf("%v", details(m, base, nil))
	}
	if got := details(m, base, &Version{Known: m.Known[2:3]}); !slices.Equal(got, []string{"code.unknown-node in src/a.go"}) {
		t.Errorf("held at adoption: %v", got)
	}
}

// A list at the base that cannot be read holds nothing.
func TestAddedOverAListThatCannotBeRead(t *testing.T) {
	list := "known:\n  - {rule: section.missing, node: NOTE-1}\n"
	m, base := checkedOut(t, notes("", "known: ["), map[string]string{".bondstone/known.yaml": list})
	if got := details(m, base, nil); len(got) != 1 {
		t.Errorf("%v", got)
	}
}

// The configuration of the base is read only when an added entry is left.
func TestAddedReadsTheBaseOnlyWhenNeeded(t *testing.T) {
	list := "known:\n  - {rule: section.missing, node: NOTE-1}\n  - {rule: section.missing, node: NOTE-9}\n"
	m, base := checkedOut(t, notes("", "known:\n  - {rule: section.missing, node: NOTE-1}\n"), map[string]string{".bondstone/known.yaml": list})
	// NOTE-9 is no node of the base, so it is added without asking what the change adopts.
	got := added(m, base, nil, func() *config.Model { t.Error("the configuration of the base was read"); return nil })
	if len(got) != 1 {
		t.Errorf("%v", got)
	}
}

// A rule is newly adopted by a change that uses it first, raises it or brings in the type of the
// node, on a node that the base has, and on no other.
func TestAddedForWhatIsNewlyAdopted(t *testing.T) {
	signed := "rules:\n  titled:\n    description: D.\n    select: {type: note}\n    require: {section: T}\n"
	nopack := map[string]string{".bondstone/profile.yaml": "engine: ^1.0\ntarget: main\n", "docs/notes/NOTE-1.md": testrepo.Note("1", "open")}
	for _, c := range []struct {
		name  string
		base  map[string]string
		now   string // more lines of the profile now
		rule  string
		adopt bool
	}{
		{"a rule that the base does not have", notes("", ""), signed, "profile/titled", true},
		{"a rule raised", notes("severities: {section.missing: info}\n", ""), "", "section.missing", true},
		{"a rule raised from ignore", notes("severities: {section.missing: ignore}\n", ""), "severities: {section.missing: warn}\n", "section.missing", true},
		{"a pack that the base does not use", nopack, "", "section.missing", true},
		{"nothing newly adopted", notes("", ""), "", "section.missing", false},
		{"a warning raised to an error", notes("severities: {section.missing: warn}\n", ""), "", "section.missing", false},
		{"a check of a varying default", notes("severities: {code.uncovered: warn}\n", ""), "", "code.uncovered", false},
	} {
		list := "known:\n  - {rule: " + c.rule + ", node: NOTE-1}\n  - {rule: " + c.rule + ", node: NOTE-2}\n"
		now := notes(c.now, list)
		now["docs/notes/NOTE-2.md"] = testrepo.Note("2", "open")
		m, base := checkedOut(t, c.base, now)
		want := []string{c.rule + " on NOTE-1", c.rule + " on NOTE-2"}
		if c.adopt {
			want = want[1:]
		}
		if got := details(m, base, nil); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", c.name, got, want)
		}
	}
}
