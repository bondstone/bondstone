package repo

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
)

// Ignored gives the paths, among those given, that the repository's own .gitignore files
// ignore, whether or not a file is there. Only git knows its rules exactly, and it lists
// ignored files that do not exist only from an index, so the paths are put into a temporary
// index outside the repository, which then lists those that are ignored. Neither the
// repository's index nor its objects are written. No git runs when there is no path.
// bondstone: REQ-VEW-008
func (r *Repo) Ignored(paths []string) (map[string]bool, *diag.EnvError) {
	ignored := map[string]bool{}
	if len(paths) == 0 {
		return ignored, nil
	}
	tmp, err := os.MkdirTemp("", "bondstone-index-")
	if err != nil {
		return nil, gitFailed(err)
	}
	defer os.RemoveAll(tmp)
	index := filepath.Join(tmp, "index")
	run := func(input string, args ...string) ([]byte, error) {
		cmd := exec.Command("git", append([]string{"--no-replace-objects", "-C", r.Root, "-c", "core.ignorecase=false"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+index)
		cmd.Stdin = strings.NewReader(input)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if msg := strings.TrimSpace(stderr.String()); err != nil && msg != "" {
			return out, errors.New(msg)
		}
		return out, err
	}
	// The id of the empty blob, which differs with the hash of the repository; nothing is
	// written.
	empty, err := run("", "hash-object", "--stdin")
	if err != nil {
		return nil, gitFailed(err)
	}
	var entries strings.Builder
	for _, p := range paths {
		entries.WriteString("100644 " + strings.TrimSpace(string(empty)) + "\t" + p + "\x00")
	}
	if _, err := run(entries.String(), "update-index", "--add", "-z", "--index-info"); err != nil {
		return nil, gitFailed(err)
	}
	listed, err := run("", "ls-files", "-z", "-c", "-i", "--exclude-per-directory=.gitignore")
	if err != nil {
		return nil, gitFailed(err)
	}
	for _, p := range split0(listed) {
		ignored[p] = true
	}
	return ignored, nil
}
