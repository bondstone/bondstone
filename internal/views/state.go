package views

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
)

// Judge says how the file of each view stands.
func Judge(r *repo.Repo, made []Made) ([]Judged, *diag.EnvError) {
	// A file that is not listed is not there, and may be ignored: git is asked once for all.
	var unlisted []string
	for _, m := range made {
		if _, listed := r.Lookup(m.File); !listed {
			unlisted = append(unlisted, m.File)
		}
	}
	ignored, env := r.Ignored(unlisted)
	if env != nil {
		return nil, env
	}
	out := make([]Judged, len(made))
	for i, m := range made {
		j := Judged{Made: m}
		j.Why, j.Other = blocked(r, m.File)
		// What an ignored path holds is not in the repository, so it blocks only as what no
		// writing could replace.
		if j.Why == NotGenerated && ignored[m.File] {
			j.Why = 0
		}
		switch {
		case j.Why != 0:
			j.State = Blocked
		default:
			j.State = there(r, m, ignored[m.File])
		}
		out[i] = j
	}
	return out, nil
}

// there says how a view stands whose file nothing blocks. A file that .gitignore ignores and
// git does not track is not there, and gen does not write it.
// bondstone: REQ-VEW-008
func there(r *repo.Repo, m Made, ignored bool) State {
	switch {
	case ignored:
		return Ignored
	case r.Present(m.File):
		return compare(r, m)
	}
	return Missing
}

// blocked says what stands at the file of a view that bondstone never writes over: nothing
// but a generated file is ever written over. It gives 0 when the view may be written there.
// bondstone: REQ-VEW-010
func blocked(r *repo.Repo, file string) (why Why, other string) {
	for _, dir := range r.Others {
		if strings.HasPrefix(file, dir+"/") {
			return OtherRepo, dir
		}
	}
	// A symbolic link above the file would lead the writing elsewhere, and a file there that
	// someone wrote is theirs. A generated file there that no view writes is an orphan, which
	// gen deletes before it writes.
	parts := strings.Split(file, "/")
	for i := 1; i < len(parts); i++ {
		dir := strings.Join(parts[:i], "/")
		fi, err := os.Lstat(abs(r, dir))
		switch {
		case err != nil || fi.IsDir():
			continue
		case fi.Mode()&fs.ModeSymlink != 0:
			return SymlinkAbove, dir
		}
		if _, orphan := orphanView(r, dir); !orphan {
			return FileAbove, dir
		}
		return 0, ""
	}
	e, listed := r.Lookup(file)
	fi, err := os.Lstat(abs(r, file))
	switch {
	case listed && e.Symlink, err == nil && fi.Mode()&fs.ModeSymlink != 0:
		return Symlink, ""
	case listed && e.Gitlink, err == nil && fi.IsDir(), r.HasDir(file):
		return Folder, ""
	case err != nil:
		return 0, ""
	}
	// The file is there, tracked or not; also where the file system ignores case and it is
	// listed under another spelling.
	if b, err := os.ReadFile(abs(r, file)); err != nil || !generated(b) {
		return NotGenerated, ""
	}
	return 0, ""
}

func generated(b []byte) bool {
	_, ok := text.GeneratedView(b)
	return ok
}

// compare tells whether the generated file of a view holds the text of the view, read as every
// document is: without a byte-order mark, with CRLF and a CR alone as LF, and with a last line
// without LF read as if it had one. A file that is not UTF-8 is stale.
// bondstone: REQ-VEW-008
func compare(r *repo.Repo, m Made) State {
	b, err := r.Read(m.File)
	if err != nil {
		return Stale
	}
	src, err := text.NewSource(m.File, b)
	if err != nil {
		return Stale
	}
	have := src.Text
	if !strings.HasSuffix(have, "\n") {
		have += "\n"
	}
	if have != m.Text {
		return Stale
	}
	return Current
}

func abs(r *repo.Repo, path string) string { return filepath.Join(r.Root, filepath.FromSlash(path)) }
