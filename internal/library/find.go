package library

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bondstone/bondstone/internal/repo"
)

// Find gives the installed library, listed, or a Library with no Dir when none is installed;
// either way it holds the folders that were looked in. See Locate.
// bondstone: REQ-CMP-001
func Find(started string) *Library {
	dir, lookedIn := Locate(started)
	if dir == "" {
		return &Library{LookedIn: lookedIn, Files: map[string]repo.Entry{}, Components: map[string][]string{}}
	}
	return Open(dir, lookedIn)
}

// Locate gives the folder of the installed library, and the folders it looked in, in order.
// started is the path that the engine was started as. The library lies at
// <prefix>/share/bondstone/library, where <prefix> is the parent of the folder of the
// executable: first for the path as started, with its links not resolved, and then for the
// path with its links resolved. The first folder that exists is the library; dir is empty
// when none does. No environment variable is read.
// bondstone: REQ-CMP-001
func Locate(started string) (dir string, lookedIn []string) {
	var paths []string
	if started != "" {
		p := started
		if !strings.ContainsAny(p, `/\`) {
			if found, err := exec.LookPath(p); err == nil {
				p = found
			}
		}
		if abs, err := filepath.Abs(p); err == nil {
			paths = append(paths, abs)
		}
	}
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		paths = append(paths, exe)
	}
	seen := map[string]bool{}
	for _, p := range paths {
		cand := filepath.ToSlash(filepath.Join(filepath.Dir(filepath.Dir(p)), "share", "bondstone", "library"))
		if seen[cand] {
			continue
		}
		seen[cand] = true
		lookedIn = append(lookedIn, cand)
	}
	for _, cand := range lookedIn {
		if fi, err := os.Stat(filepath.FromSlash(cand)); err == nil && fi.IsDir() {
			return cand, lookedIn
		}
	}
	return "", lookedIn
}
