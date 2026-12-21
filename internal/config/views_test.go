package config

import (
	"os"
	"slices"
	"testing"
)

// libraryFiles gives the profile and the manifests of components of the library, as copies in
// the repository.
func libraryFiles(t *testing.T, profile string, components ...string) map[string]string {
	t.Helper()
	files := map[string]string{".bondstone/profile.yaml": profile}
	for _, c := range components {
		kind := map[string]string{"packs": "pack", "bridges": "bridge", "adapters": "adapter"}[c[:len(c)-len("/")-len(nameOf(c))]]
		b, err := os.ReadFile("../../library/" + c + "/" + kind + ".yaml")
		if err != nil {
			t.Fatal(err)
		}
		files[".bondstone/"+c+"/"+kind+".yaml"] = string(b)
		if kind == "pack" {
			entries, err := os.ReadDir("../../library/" + c + "/templates")
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				b, err := os.ReadFile("../../library/" + c + "/templates/" + e.Name())
				if err != nil {
					t.Fatal(err)
				}
				files[".bondstone/"+c+"/templates/"+e.Name()] = string(b)
			}
		}
	}
	return files
}

func nameOf(component string) string {
	for i := len(component) - 1; i >= 0; i-- {
		if component[i] == '/' {
			return component[i+1:]
		}
	}
	return component
}

// What the names of the views of the library stand for is noted on each view.
func TestNamesOfViews(t *testing.T) {
	m, bad := loadFiles(t, libraryFiles(t,
		"engine: ^1.0\ntarget: main\npacks: [adr@^1.0, capability@^1.0, release@^1.0]\n"+
			"bridges: [release-change@^1.0, adr-capability@^1.0]\nroles: {change: [adr]}\n",
		"packs/adr", "packs/capability", "packs/release", "bridges/release-change", "bridges/adr-capability"))
	if bad != 0 {
		t.Fatalf("%d problems, want none", bad)
	}

	log := m.Packs["adr"].Views["decision-log"]
	want := []ColumnKind{ColumnBuiltin, ColumnBuiltin, ColumnBuiltin, ColumnField, ColumnBuiltin, ColumnLink, ColumnLink}
	if !slices.Equal(log.ColumnKinds, want) {
		t.Errorf("kinds of the decision log = %v, want %v", log.ColumnKinds, want)
	}
	supersedes := m.Packs["adr"].Links["supersedes"]
	if r := log.ColumnLinks[5]; !slices.Equal(r.Links, []*Link{supersedes}) || len(r.Inverses) != 0 {
		t.Errorf("supersedes = %+v", r)
	}
	if r := log.ColumnLinks[6]; len(r.Links) != 0 || !slices.Equal(r.Inverses, []*Link{supersedes}) {
		t.Errorf("superseded-by = %+v", r)
	}

	requirements := m.Packs["capability"].Views["requirements"]
	want = []ColumnKind{ColumnBuiltin, ColumnBuiltin, ColumnBuiltin, ColumnBuiltin}
	if !slices.Equal(requirements.ColumnKinds, want) {
		t.Errorf("kinds of the requirements = %v, want %v", requirements.ColumnKinds, want)
	}

	changelog := m.Bridges["release-change"].Views["changelog"]
	includes := m.Bridges["release-change"].Links["includes"]
	if len(changelog.FollowLinks) != 1 || !slices.Equal(changelog.FollowLinks[0].Links, []*Link{includes}) {
		t.Errorf("follow of the changelog = %+v", changelog.FollowLinks)
	}
}
