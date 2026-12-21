package config

import (
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// fileState says what became of a file that was asked for.
type fileState int

const (
	fileRead   fileState = iota // read
	fileAbsent                  // not in the file set; nothing was reported
	fileFailed                  // reported: a symbolic link, not UTF-8, or not readable
)

// symlinkOn gives the first path, from the configuration folder down to path itself, that is
// a symbolic link in the file set, or "".
func (l *loader) symlinkOn(path string) string {
	parts := strings.Split(path, "/")
	for i := 1; i <= len(parts); i++ {
		p := strings.Join(parts[:i], "/")
		if e, ok := l.lookup(p); ok && e.Symlink {
			return p
		}
	}
	return ""
}

// lookup finds a path in the file set: a path that starts with <library>/ in the listing of
// the installed library, any other in the git file set.
func (l *loader) lookup(path string) (repo.Entry, bool) {
	if lib, ok := l.libraryOf(path); ok {
		if lib == nil {
			return repo.Entry{}, false
		}
		e, ok := lib.Files[path]
		return e, ok
	}
	return l.repo.Lookup(path)
}

// libraryOf gives the library that a path belongs to, by its prefix: the installed library, the
// source of a component under test, or the git source whose prefix is the longest that the path
// starts with, since one source may lie in a folder of another. ok is false for a path of the
// repository.
func (l *loader) libraryOf(path string) (lib *library.Library, ok bool) {
	switch {
	case strings.HasPrefix(path, library.Prefix):
		return l.lib, true
	case strings.HasPrefix(path, library.SourcePrefix):
		return l.srcLib, true
	}
	for _, g := range l.gits {
		if g.Lib != nil && strings.HasPrefix(path, g.Lib.Prefix) && (lib == nil || len(g.Lib.Prefix) > len(lib.Prefix)) {
			lib, ok = g.Lib, true
		}
	}
	return lib, ok
}

// read gives the bytes of a path of the file set or of the installed library.
func (l *loader) read(path string) ([]byte, error) {
	if lib, ok := l.libraryOf(path); ok {
		if lib == nil {
			return nil, library.ErrAbsent
		}
		return lib.Read(path)
	}
	return l.repo.Read(path)
}

// under lists the paths of the file set, or of the installed library, below a folder.
func (l *loader) under(dir string) []string {
	lib, ok := l.libraryOf(dir)
	if !ok {
		return l.repo.Under(dir)
	}
	if lib == nil {
		return nil
	}
	prefix := strings.TrimSuffix(dir, "/") + "/"
	var out []string
	for p := range lib.Files {
		if strings.HasPrefix(p, prefix) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// reportSymlink reports a file or folder that is a symbolic link, at that path.
// bondstone: REQ-CFG-003
func (l *loader) reportSymlink(path string) {
	l.sink.Invalid(text.FileOnly(path), diag.ProblemSymlink,
		"%s is a symbolic link, which bondstone does not follow; expected a file or folder in the repository", path)
}

// source reads a configuration file through the file set. A path that is not in the file
// set is absent. A file or folder on its way that is a symbolic link is reported there.
// bondstone: REQ-CFG-003
func (l *loader) source(path string) (*text.Source, fileState) {
	if link := l.symlinkOn(path); link != "" {
		l.reportSymlink(link)
		return nil, fileFailed
	}
	if module := l.submoduleOn(path); module != "" {
		l.reportSubmodule(module)
		return nil, fileFailed
	}
	if _, ok := l.lookup(path); !ok {
		return nil, fileAbsent
	}
	b, err := l.read(path)
	if err != nil {
		l.sink.Invalid(text.FileOnly(path), diag.ProblemUnreadable, "the file cannot be read: %v", err)
		return nil, fileFailed
	}
	return l.decode(path, b)
}

// decode turns the bytes of a file into text, reporting a file that is not UTF-8.
// bondstone: REQ-CFG-002
func (l *loader) decode(path string, b []byte) (*text.Source, fileState) {
	src, err := text.NewSource(path, b)
	if err != nil {
		l.sink.Invalid(text.FileOnly(path), diag.ProblemNotUTF8, "the file is not UTF-8; expected UTF-8 text")
		return nil, fileFailed
	}
	return src, fileRead
}

// doc reads a configuration file as YAML. It gives nil when the file is absent, reported, or
// cannot be parsed.
func (l *loader) doc(path string) (*yamlx.Doc, fileState) {
	src, st := l.source(path)
	if st != fileRead {
		return nil, st
	}
	d, ok := yamlx.Parse(src, l.sink)
	if !ok {
		return nil, fileFailed
	}
	return d, fileRead
}

// configPath gives the path of a file of the configuration.
func configPath(parts ...string) string {
	return repo.ConfigDir + "/" + strings.Join(parts, "/")
}
