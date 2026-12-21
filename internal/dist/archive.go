package dist

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"sort"
	"time"
)

// Entry is one file of an archive.
type Entry struct {
	Path string
	Mode int64 // 0644 or 0755
	Body []byte
}

func sortedByPath(entries []Entry) []Entry {
	out := append([]Entry(nil), entries...)
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// tarGz gives a .tar.gz of the entries with the same bytes every time: the files sorted by path,
// with no entry for a folder, the time given as the time of each, no owner, and a gzip header
// without a name and a time.
// bondstone: REQ-SET-003
func tarGz(entries []Entry, when time.Time) ([]byte, error) {
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	tw := tar.NewWriter(gz)
	for _, e := range sortedByPath(entries) {
		h := &tar.Header{Typeflag: tar.TypeReg, Name: e.Path, Mode: e.Mode, Size: int64(len(e.Body)), ModTime: when}
		if err := tw.WriteHeader(h); err != nil {
			return nil, err
		}
		if _, err := tw.Write(e.Body); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// zipped gives a .zip of the entries with the same bytes every time: the files sorted by path,
// with no entry for a folder and the time given as the time of each. A zip names no owner.
// bondstone: REQ-SET-003
func zipped(entries []Entry, when time.Time) ([]byte, error) {
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, e := range sortedByPath(entries) {
		h := &zip.FileHeader{Name: e.Path, Method: zip.Deflate, Modified: when.UTC()}
		h.SetMode(os.FileMode(e.Mode))
		w, err := zw.CreateHeader(h)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(e.Body); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
