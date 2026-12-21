// Package library finds the library installed beside the engine, reads the files of its
// components from disk, and fingerprints a component.
package library

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/repo"
)

// Prefix is how a file of the library is named in output: Prefix followed by its path inside
// the library.
const Prefix = "<library>/"

// The kinds of components that a library holds.
var Kinds = []string{"pack", "bridge", "adapter", "preset"}

// ErrSymlink is returned by Read for a file that is a symbolic link.
var ErrSymlink = errors.New("a symbolic link")

// ErrSubmodule is returned by Read for an entry that is a submodule.
var ErrSubmodule = errors.New("a submodule")

// ErrAbsent is returned by Read for a file that the library does not list.
var ErrAbsent = errors.New("not in the library")

// SourcePrefix is how a file of the source of a component under test is named in output.
const SourcePrefix = "<source>/"

// Library is the installed library, listed.
type Library struct {
	Dir        string                // absolute, with /
	Prefix     string                // how its files are named; the default is Prefix
	LookedIn   []string              // every folder that was looked in, with /
	Files      map[string]repo.Entry // keyed by <library>/<kind>s/<name>/..., manifests and templates only
	Components map[string][]string   // kind → names, sorted

	// reader gives the bytes of a listed file of a library that is no folder; nil for a folder.
	reader func(path string) ([]byte, error)
}

// FromFiles gives a library from a listing that is no folder, such as a commit of a git source:
// the manifests of components and the files below their folders templates/, keyed by prefix and
// their path inside the library, and read through read. A symbolic link and a submodule are
// listed as such, a component's folder that is one too.
func FromFiles(prefix string, files map[string]repo.Entry, read func(path string) ([]byte, error)) *Library {
	l := &Library{Dir: prefix, Prefix: prefix, Files: files, Components: map[string][]string{}, reader: read}
	for path, e := range files {
		kind, rest, ok := strings.Cut(strings.TrimPrefix(path, prefix), "s/")
		if !ok {
			continue
		}
		name, inside, _ := strings.Cut(rest, "/")
		if inside == kind+".yaml" || inside == "" && (e.Symlink || e.Gitlink) {
			l.Components[kind] = append(l.Components[kind], name)
		}
	}
	for _, names := range l.Components {
		sort.Strings(names)
	}
	return l
}

// Open lists the installed library at dir: for each component, only its manifest and the
// files below its folder templates/, with no symbolic link followed.
// bondstone: REQ-CMP-003
func Open(dir string, lookedIn []string) *Library {
	return OpenAs(dir, lookedIn, Prefix)
}

// OpenAs lists a folder that holds packs, bridges, adapters and presets, as Open does, naming
// its files with a prefix of its own: the source of a component under test is no installed
// library.
func OpenAs(dir string, lookedIn []string, prefix string) *Library {
	l := &Library{
		Dir: filepath.ToSlash(dir), Prefix: prefix, LookedIn: lookedIn,
		Files: map[string]repo.Entry{}, Components: map[string][]string{},
	}
	for _, kind := range Kinds {
		folder := filepath.Join(dir, kind+"s")
		entries, err := os.ReadDir(folder)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			key := prefix + kind + "s/" + name
			if e.Type()&os.ModeSymlink != 0 {
				l.Files[key] = repo.Entry{Path: key, Symlink: true}
				l.Components[kind] = append(l.Components[kind], name)
				continue
			}
			if !e.IsDir() {
				continue
			}
			from := filepath.Join(folder, name)
			manifest := key + "/" + kind + ".yaml"
			fi, err := os.Lstat(filepath.Join(from, kind+".yaml"))
			if err != nil {
				continue
			}
			l.Files[manifest] = repo.Entry{Path: manifest, Symlink: fi.Mode()&os.ModeSymlink != 0}
			l.Components[kind] = append(l.Components[kind], name)
			l.listTemplates(from, key)
		}
		sort.Strings(l.Components[kind])
	}
	return l
}

// listTemplates lists the files below the folder templates/ of a component.
func (l *Library) listTemplates(from, key string) {
	root := filepath.Join(from, "templates")
	filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(from, p)
		path := key + "/" + filepath.ToSlash(rel)
		switch {
		case d.Type()&os.ModeSymlink != 0:
			l.Files[path] = repo.Entry{Path: path, Symlink: true}
		case !d.IsDir():
			l.Files[path] = repo.Entry{Path: path}
		}
		return nil
	})
}

// prefix gives how the files of the library are named.
func (l *Library) prefix() string {
	if l.Prefix == "" {
		return Prefix
	}
	return l.Prefix
}

// Installed tells whether a library is installed.
func (l *Library) Installed() bool { return l != nil && l.Dir != "" }

// Has tells whether the library holds a component with exactly this name.
func (l *Library) Has(kind, name string) bool {
	if l == nil {
		return false
	}
	_, ok := l.Files[l.prefix()+kind+"s/"+name+"/"+kind+".yaml"]
	if ok {
		return true
	}
	_, ok = l.Files[l.prefix()+kind+"s/"+name]
	return ok
}

// Read gives the bytes of a listed file. It never opens a symbolic link or a submodule.
func (l *Library) Read(path string) ([]byte, error) {
	e, ok := l.Files[path]
	if !ok {
		return nil, ErrAbsent
	}
	if e.Symlink {
		return nil, ErrSymlink
	}
	if e.Gitlink {
		return nil, ErrSubmodule
	}
	if l.reader != nil {
		return l.reader(path)
	}
	return os.ReadFile(filepath.Join(filepath.FromSlash(l.Dir), filepath.FromSlash(strings.TrimPrefix(path, l.prefix()))))
}

// Fingerprint gives the fingerprint of a component of the library, or false when one of its
// files is a symbolic link or cannot be read.
func (l *Library) Fingerprint(kind, name string) (string, bool) {
	prefix := l.prefix() + kind + "s/" + name + "/"
	var rels []string
	for path := range l.Files {
		if strings.HasPrefix(path, prefix) {
			rels = append(rels, strings.TrimPrefix(path, prefix))
		}
	}
	if len(rels) == 0 {
		return "", false
	}
	fp, err := Fingerprint(rels, func(rel string) ([]byte, error) { return l.Read(prefix + rel) })
	return fp, err == nil
}
