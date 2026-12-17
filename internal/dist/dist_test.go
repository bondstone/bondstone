package dist

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/testrepo"
)

// files is a small repository that holds what the packages are built from: an engine that
// builds, a library with an adapter whose tool has a companion, and a companion that no adapter
// names.
func files(version string) map[string]string {
	return map[string]string{
		"go.mod":                                "module example.test/engine\n\ngo 1.21\n",
		"go.sum":                                "",
		"cmd/bondstone/main.go":                 "package main\n\nfunc main() {}\n",
		"internal/version/version.go":           "package version\n\nconst Engine = \"" + version + "\"\n",
		"LICENSE":                               "The license.\n",
		"skill/bondstone/SKILL.md":              "The skill.\n",
		"library/packs/note/pack.yaml":          "version: 1.0.0\n",
		"library/packs/note/templates/note.md":  "A template.\n",
		"library/packs/note/fixtures/a/b.txt":   "A fixture.\n",
		"library/adapters/track/adapter.yaml":   "version: 1.0.0\ntool:\n  name: tracker\n",
		"library/adapters/plain/adapter.yaml":   "version: 1.0.0\ntool:\n  name: untold\n",
		"companion/tracker/extension/ext.yml":   "An extension.\n",
		"companion/tracker/preset/preset.yml":   "A preset.\n",
		"companion/tracker/notes.md":            "Neither of the two folders.\n",
		"companion/elsewhere/extension/ext.yml": "No adapter names this tool.\n",
	}
}

func committed(t *testing.T, version string) string {
	t.Helper()
	dir := testrepo.New(t, files(version))
	testrepo.Commit(t, dir, "first")
	return dir
}

func at(t *testing.T, dir string) *repo.Repo {
	t.Helper()
	r, env := repo.AtCommit(dir, "HEAD")
	if env != nil {
		t.Fatal(env)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func TestEngineVersion(t *testing.T) {
	dir := committed(t, "1.2.3")
	// What the checkout holds does not count.
	testrepo.Write(t, dir, map[string]string{"internal/version/version.go": "package version\n\nconst Engine = \"9.9.9\"\n"})
	got, err := EngineVersion(at(t, dir))
	if err != nil || got != "1.2.3" {
		t.Errorf("got %q, %v; want 1.2.3", got, err)
	}
}

func TestBuildRefusesAnotherVersion(t *testing.T) {
	dir := committed(t, "1.0.0")
	out := filepath.Join(t.TempDir(), "out")
	written, err := Build(dir, "HEAD", "1.0.1", "1.0.0", out)
	if err == nil || err.Error() != "1.0.1 is not the engine's version 1.0.0" || len(written) != 0 {
		t.Fatalf("got %v, %v", written, err)
	}
	if entries, _ := os.ReadDir(out); len(entries) != 0 {
		t.Errorf("it wrote %d files", len(entries))
	}
}

func TestBuildRefusesAFolderThatIsNotEmpty(t *testing.T) {
	dir := committed(t, "1.0.0")
	out := t.TempDir()
	if err := os.WriteFile(filepath.Join(out, "old"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	written, err := Build(dir, "HEAD", "", "1.0.0", out)
	if err == nil || err.Error() != out+" is not empty" || len(written) != 0 {
		t.Fatalf("got %v, %v", written, err)
	}
	if entries, _ := os.ReadDir(out); len(entries) != 1 {
		t.Errorf("it wrote into the folder: %d files", len(entries))
	}
}

func TestBuildRefusesAVersionThatIsNone(t *testing.T) {
	dir := committed(t, "1.0.0")
	for _, v := range []string{"v1.0.0", "1.0", "../1.0.0", "1.0.0/x"} {
		if _, err := Build(dir, "HEAD", "", v, t.TempDir()); err == nil || !strings.Contains(err.Error(), "semantic version") {
			t.Errorf("%s: got %v", v, err)
		}
	}
}

var when = time.Date(2026, 12, 1, 10, 30, 0, 0, time.UTC)

func unsorted() []Entry {
	return []Entry{
		{Path: "share/b/z.txt", Mode: 0o644, Body: []byte("z\n")},
		{Path: "bin/tool", Mode: 0o755, Body: []byte("#!\n")},
		{Path: "share/a.txt", Mode: 0o644, Body: []byte("a\n")},
	}
}

func TestTarGz(t *testing.T) {
	b, err := tarGz(unsorted(), when)
	if err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if gz.Name != "" || !gz.ModTime.IsZero() {
		t.Errorf("gzip has the name %q and the time %s", gz.Name, gz.ModTime)
	}
	var paths []string
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, h.Name)
		if h.Typeflag != tar.TypeReg {
			t.Errorf("%s is no file", h.Name)
		}
		if h.Uid != 0 || h.Gid != 0 || h.Uname != "" || h.Gname != "" || !h.ModTime.Equal(when) {
			t.Errorf("%s: uid %d, gid %d, user %q, group %q, time %s", h.Name, h.Uid, h.Gid, h.Uname, h.Gname, h.ModTime)
		}
		want := int64(0o644)
		if h.Name == "bin/tool" {
			want = 0o755
		}
		if h.Mode != want {
			t.Errorf("%s has the mode %o", h.Name, h.Mode)
		}
	}
	if want := []string{"bin/tool", "share/a.txt", "share/b/z.txt"}; !slices.Equal(paths, want) {
		t.Errorf("entries %v, want %v", paths, want)
	}
	again, err := tarGz(unsorted(), when)
	if err != nil || !bytes.Equal(b, again) {
		t.Error("the same entries gave other bytes")
	}
}

func TestZip(t *testing.T) {
	b, err := zipped(unsorted(), when)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, f := range zr.File {
		paths = append(paths, f.Name)
		if !f.Modified.Equal(when) {
			t.Errorf("%s has the time %s", f.Name, f.Modified)
		}
		want := os.FileMode(0o644)
		if f.Name == "bin/tool" {
			want = 0o755
		}
		if f.Mode() != want {
			t.Errorf("%s has the mode %s", f.Name, f.Mode())
		}
	}
	if want := []string{"bin/tool", "share/a.txt", "share/b/z.txt"}; !slices.Equal(paths, want) {
		t.Errorf("entries %v, want %v", paths, want)
	}
}

func TestLibraryEntries(t *testing.T) {
	entries, err := libraryEntries(at(t, committed(t, "1.0.0")))
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, e := range entries {
		paths = append(paths, e.Path)
	}
	slices.Sort(paths)
	want := []string{
		"share/bondstone/library/adapters/plain/adapter.yaml",
		"share/bondstone/library/adapters/track/adapter.yaml",
		"share/bondstone/library/adapters/track/companion/extension/ext.yml",
		"share/bondstone/library/adapters/track/companion/preset/preset.yml",
		"share/bondstone/library/packs/note/fixtures/a/b.txt",
		"share/bondstone/library/packs/note/pack.yaml",
		"share/bondstone/library/packs/note/templates/note.md",
		"share/doc/bondstone-library/LICENSE",
	}
	if !slices.Equal(paths, want) {
		t.Errorf("entries\n%s\nwant\n%s", strings.Join(paths, "\n"), strings.Join(want, "\n"))
	}
}

func TestSums(t *testing.T) {
	got := string(sums(map[string][]byte{"b.zip": []byte("b"), "a.tar.gz": []byte("a")}))
	want := "ca978112ca1bbdcafac231b39a23dc4da786eff8147c4e72b9807785afee48bb  a.tar.gz\n" +
		"3e23e8160039594a33894f6564e1b1348bbd7a0088d42c4acb73eeaed59c009d  b.zip\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// A whole build of the small repository: the archives of both packages, and their checksums.
func TestBuild(t *testing.T) {
	if testing.Short() {
		t.Skip("builds an engine for six platforms")
	}
	dir := committed(t, "1.0.0")
	out := filepath.Join(t.TempDir(), "out")
	written, err := Build(dir, "HEAD", "1.0.0", "2.0.0", out)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"bondstone-1.0.0-darwin-amd64.tar.gz", "bondstone-1.0.0-darwin-arm64.tar.gz",
		"bondstone-1.0.0-linux-amd64.tar.gz", "bondstone-1.0.0-linux-arm64.tar.gz",
		"bondstone-1.0.0-windows-amd64.zip", "bondstone-1.0.0-windows-arm64.zip",
		"bondstone-library-2.0.0.tar.gz", "bondstone-library-2.0.0.zip", "SHA256SUMS",
	}
	if !slices.Equal(written, want) {
		t.Errorf("wrote %v, want %v", written, want)
	}
	entries, _ := os.ReadDir(out)
	if len(entries) != len(want) {
		t.Errorf("the folder holds %s files", strconv.Itoa(len(entries)))
	}
}
