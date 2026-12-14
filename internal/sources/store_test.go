package sources_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/sources"
	"github.com/bondstone/bondstone/internal/testrepo"
)

// url gives the file:// URL of a folder.
func url(dir string) string {
	p := filepath.ToSlash(dir)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return "file://" + p
}

func TestStore(t *testing.T) {
	const manifest = "version: 1.0.0\nengine: ^1.0\ndescription: Notes.\n"
	team := testrepo.New(t, map[string]string{
		"bondstone/packs/notes/pack.yaml":         manifest,
		"bondstone/packs/notes/templates/note.md": "text\n",
		"bondstone/packs/notes/README.md":         "not listed\n",
		"bondstone/Packs2/other/pack.yaml":        manifest,
		"packs/outside/pack.yaml":                 manifest,
	})
	commit := testrepo.Commit(t, team, "one")
	testrepo.Git(t, team, "tag", "v1")
	work := testrepo.New(t, map[string]string{"a.txt": "a\n"})
	testrepo.Commit(t, work, "work")

	store := sources.OpenStore(work)
	dir, found := store.Folder()
	if !found || filepath.Base(dir) != "sources" {
		t.Fatalf("the store is %q", dir)
	}
	src := sources.New(url(team), "v1", "bondstone")
	if store.Has(src.URL, commit) {
		t.Fatal("the store holds what was never fetched")
	}
	got, envErr := store.Fetch(src)
	if envErr != nil || got != commit {
		t.Fatalf("%s %v, want %s", got, envErr, commit)
	}
	if !store.Has(src.URL, commit) {
		t.Fatal("the store does not hold what was fetched")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || len(entries[0].Name()) != 24 {
		t.Fatalf("%v %v", entries, err)
	}
	lib, hasPath, envErr := store.Open(src, commit)
	if envErr != nil || !hasPath {
		t.Fatal(hasPath, envErr)
	}
	prefix := "<" + url(team) + "@v1>/bondstone/"
	if len(lib.Files) != 2 || !lib.Has("pack", "notes") || lib.Has("pack", "outside") {
		t.Errorf("files %v", lib.Files)
	}
	if b, err := lib.Read(prefix + "packs/notes/pack.yaml"); err != nil || string(b) != manifest {
		t.Errorf("%q %v", b, err)
	}
	folder := library.Open(filepath.Join(team, "bondstone"), nil)
	a, _ := lib.Fingerprint("pack", "notes")
	b, _ := folder.Fingerprint("pack", "notes")
	if a == "" || a != b {
		t.Errorf("fingerprints %q and %q", a, b)
	}
	if _, hasPath, _ := store.Open(sources.New(src.Git, "v1", "tools"), commit); hasPath {
		t.Error("a folder that the commit lacks is found")
	}

	// A worktree shares the store.
	wt := filepath.Join(t.TempDir(), "wt")
	testrepo.Git(t, work, "worktree", "add", "-q", wt, "-b", "other")
	shared := sources.OpenStore(wt)
	if !shared.Has(src.URL, commit) {
		t.Error("the worktree does not find the commit")
	}

	if _, envErr := sources.OpenStore(work).Fetch(sources.New(src.Git, "v9", "")); envErr == nil || !strings.Contains(envErr.Message, "no tag, branch or commit v9") {
		t.Error(envErr)
	}
	if _, envErr := store.Fetch(sources.New(url(team)+"-gone", "v1", "")); envErr == nil || !strings.Contains(envErr.Message, "could not be fetched: ") {
		t.Error(envErr)
	}
}

// A pinned commit that no branch and no tag holds, such as that of refs/pull/1/head, is fetched
// by the source's ref.
func TestFetchPinnedByARefThatIsNeitherABranchNorATag(t *testing.T) {
	team := testrepo.New(t, map[string]string{"a.txt": "a\n"})
	testrepo.Commit(t, team, "one")
	testrepo.Git(t, team, "checkout", "-q", "-b", "pull")
	testrepo.Write(t, team, map[string]string{"a.txt": "b\n"})
	commit := testrepo.Commit(t, team, "two")
	testrepo.Git(t, team, "update-ref", "refs/pull/1/head", commit)
	testrepo.Git(t, team, "checkout", "-q", "main")
	testrepo.Git(t, team, "branch", "-q", "-D", "pull")

	// A new clone, which has fetched nothing.
	work := testrepo.New(t, map[string]string{"a.txt": "a\n"})
	store := sources.OpenStore(work)
	src := sources.New(url(team), "refs/pull/1/head", "")
	if env := store.FetchPinned(src, commit); env != nil {
		t.Fatal(env)
	}
	if !store.Has(src.URL, commit) {
		t.Error("the store does not hold the pinned commit")
	}
}
