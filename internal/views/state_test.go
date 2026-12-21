package views

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bondstone/bondstone/internal/repo"
)

// A folder above the file of a view that is a symbolic link would lead the writing elsewhere,
// over a file that nobody asked bondstone to write.
func TestBlockedBelowASymbolicLink(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "elsewhere"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("elsewhere", filepath.Join(dir, "docs")); err != nil {
		t.Skip("this platform cannot make a symbolic link: " + err.Error())
	}
	r := &repo.Repo{Root: dir, Files: map[string]repo.Entry{"docs": {Path: "docs", Symlink: true}}}
	for _, file := range []string{"docs/README.md", "docs/deeper/README.md"} {
		if why, link := blocked(r, file); why != SymlinkAbove || link != "docs" {
			t.Errorf("blocked(%q) = %v, %q; want a symbolic link above it, docs", file, why, link)
		}
	}
	if why, _ := blocked(r, "other/README.md"); why != 0 {
		t.Errorf("a file below no link is blocked: %v", why)
	}
}
