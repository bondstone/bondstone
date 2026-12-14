package sources

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Store is the folder of fetched sources of a clone, which every worktree of it shares:
// <git common dir>/bondstone/sources.
type Store struct {
	root  string
	asked bool
	dir   string
	found bool
	heads map[string]string // URL and ref → commit, of what this run fetched
}

// OpenStore gives the folder of fetched sources of the repository whose working tree has the
// root. It runs nothing until the folder is asked for, and writes nothing.
func OpenStore(root string) *Store { return &Store{root: root, heads: map[string]string{}} }

// Folder gives the folder, asking git for the common folder of the repository once, and false
// when git names none.
// bondstone: REQ-CMP-015
func (s *Store) Folder() (string, bool) {
	if s.asked {
		return s.dir, s.found
	}
	s.asked = true
	out, err := exec.Command("git", "--no-replace-objects", "-C", s.root, "rev-parse", "--git-common-dir").Output()
	dir := filepath.FromSlash(strings.TrimRight(string(out), "\r\n"))
	if err != nil || dir == "" {
		return "", false
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(s.root, dir)
	}
	s.dir, s.found = filepath.Join(dir, "bondstone", "sources"), true
	return s.dir, true
}

// bare gives the bare repository of a URL without user info, one for each.
// bondstone: REQ-CMP-015
func (s *Store) bare(url string) string {
	dir, _ := s.Folder()
	sum := sha256.Sum256([]byte(url))
	return filepath.Join(dir, hex.EncodeToString(sum[:])[:24])
}

// Has tells whether the bare repository of a URL holds a commit.
func (s *Store) Has(url, commit string) bool {
	if _, ok := s.Folder(); !ok {
		return false
	}
	_, ok := resolve(s.bare(url), commit)
	return ok
}

// resolve gives the commit that a revision names in a bare repository.
func resolve(bare, rev string) (string, bool) {
	if _, err := os.Stat(bare); err != nil {
		return "", false
	}
	out, _, ok := run(command(bare, "rev-parse", "--verify", "--quiet", rev+"^{commit}"))
	return strings.TrimSpace(out), ok
}
