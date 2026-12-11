package history

import (
	"sync"

	"github.com/bondstone/bondstone/internal/repo"
)

// onDisk remembers what the comparisons of one change learned of the files of the working tree:
// whether each is there, and the id of its blob. A check against a base compares the working
// tree with the base, and again with the parent of each commit of the change whose trailers it
// reads, so that without it every file would be looked at and read once per comparison, and
// opening a file is slow on some systems. It keeps no content, and nothing of a commit, whose
// files name their blobs already.
// bondstone: REQ-HIS-013
type onDisk struct {
	mu      sync.Mutex
	present map[string]bool
	ids     map[idKey]string
}

// idKey is a path and the number of hex digits of the ids it was compared with.
type idKey struct {
	path string
	size int
}

func newOnDisk() *onDisk {
	return &onDisk{present: map[string]bool{}, ids: map[idKey]string{}}
}

// there tells whether a file of the file set is there, as Present does, asking the disk once for
// a file of the working tree.
// bondstone: REQ-HIS-013
func (d *onDisk) there(r *repo.Repo, path string) bool {
	if d == nil || !r.InWorkingTree() {
		return r.Present(path)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	is, ok := d.present[path]
	if !ok {
		is = r.Present(path)
		d.present[path] = is
	}
	return is
}

// idOf gives the id of the blob of a path's content, of size hex digits: at a commit the object
// that the commit names, without reading it; in the working tree the hash of the file's bytes,
// read once.
// bondstone: REQ-HIS-013
func (d *onDisk) idOf(r *repo.Repo, path string, size int) (string, error) {
	if !r.InWorkingTree() {
		if object := r.Files[path].Object; len(object) == size {
			return object, nil
		}
	}
	key := idKey{path, size}
	if d != nil && r.InWorkingTree() {
		d.mu.Lock()
		id, ok := d.ids[key]
		d.mu.Unlock()
		if ok {
			return id, nil
		}
	}
	b, err := r.Content(path)
	if err != nil {
		return "", err
	}
	id := blobID(b, size)
	if d != nil && r.InWorkingTree() {
		d.mu.Lock()
		d.ids[key] = id
		d.mu.Unlock()
	}
	return id, nil
}
