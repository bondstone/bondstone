package repo_test

import (
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"maps"

	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/testrepo"
)

func TestAtTree(t *testing.T) {
	work := testrepo.New(t, map[string]string{
		"README.md":          "outside\n",
		"sub/crlf.md":        "\xEF\xBB\xBFa\r\nb\r\n",
		"sub/lf.md":          "a\nb\n",
		"sub/.gitattributes": "",
		".gitattributes":     "* text eol=crlf\n",
	})
	testrepo.Git(t, work, "add", "-A")
	// The blobs are put in the index as written, so that .gitattributes converts none.
	for _, f := range []string{"sub/crlf.md", "sub/lf.md"} {
		id := testrepo.Git(t, work, "hash-object", "-w", "--no-filters", f)
		testrepo.Git(t, work, "update-index", "--add", "--cacheinfo", "100644,"+id+","+f)
	}
	testrepo.Git(t, work, "update-index", "--add", "--cacheinfo", "120000,"+testrepo.Git(t, work, "hash-object", "-w", "--no-filters", "sub/lf.md")+",sub/link.md")
	testrepo.Git(t, work, "update-index", "--add", "--cacheinfo", "160000,1111111111111111111111111111111111111111,sub/module")
	testrepo.Git(t, work, "commit", "-q", "-m", "one")
	commit := testrepo.Git(t, work, "rev-parse", "HEAD")
	bare := filepath.Join(t.TempDir(), "bare.git")
	testrepo.Git(t, work, "clone", "-q", "--bare", ".", bare)
	testrepo.Git(t, bare, "config", "core.autocrlf", "true")

	// A hook's variables that name another repository change nothing.
	t.Setenv("GIT_DIR", filepath.Join(work, ".git"))
	t.Setenv("GIT_INDEX_FILE", filepath.Join(work, "nosuch"))

	r, err := repo.AtTree(bare, commit, "sub")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	got := slices.Sorted(maps.Keys(r.Files))
	want := []string{"sub/.gitattributes", "sub/crlf.md", "sub/link.md", "sub/lf.md", "sub/module"}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("files %v, want %v", got, want)
	}
	for path, content := range map[string]string{"sub/crlf.md": "\xEF\xBB\xBFa\r\nb\r\n", "sub/lf.md": "a\nb\n"} {
		b, err := r.Read(path)
		if err != nil || string(b) != content {
			t.Errorf("%s: %q %v, want %q", path, b, err, content)
		}
	}
	if !r.Files["sub/link.md"].Symlink && runtime.GOOS != "windows" {
		t.Error("the symbolic link is not listed as one")
	}
	if !r.Files["sub/module"].Gitlink {
		t.Error("the submodule is not listed as one")
	}
	empty, err := repo.AtTree(bare, commit, "nosuch")
	if err != nil {
		t.Fatal(err)
	}
	defer empty.Close()
	if len(empty.Files) != 0 {
		t.Errorf("a folder that the commit lacks holds %v", empty.Files)
	}
	// A file is no folder.
	file, err := repo.AtTree(bare, commit, "README.md")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if len(file.Files) != 0 {
		t.Errorf("a file taken as a folder holds %v", file.Files)
	}
}

// Git for Windows reaches a file of a bare repository deep in the git folder of a clone, such as
// the lock of a ref of a fetched source, only with core.longpaths.
func TestBareCommandLongPaths(t *testing.T) {
	cmd := repo.BareCommand("/bare", "update-ref", "refs/x", "HEAD")
	at := slices.Index(cmd.Args, "core.longpaths=true")
	if at < 1 || cmd.Args[at-1] != "-c" || at > slices.Index(cmd.Args, "update-ref") {
		t.Errorf("git runs without core.longpaths before its command: %q", cmd.Args)
	}
}
