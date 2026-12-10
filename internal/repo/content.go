package repo

import (
	"os"
	"path/filepath"
)

// Content gives the bytes that git records for a path of the file set: at a commit its blob,
// and in the working tree the bytes of the file, or, of a symbolic link, its target with /
// between folders. A checkout that cannot make a link writes a file that holds the target.
// bondstone: REQ-RUL-025
func (r *Repo) Content(path string) ([]byte, error) {
	e, ok := r.Files[path]
	if !ok {
		return nil, ErrAbsent
	}
	if r.objects != nil {
		return r.objects.read(e.Object)
	}
	file := r.abs(path)
	fi, err := os.Lstat(file)
	if err != nil {
		return nil, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(file)
		return []byte(filepath.ToSlash(target)), err
	}
	return os.ReadFile(file)
}
