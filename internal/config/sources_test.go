package config

import (
	"testing"

	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/sources"
)

// A file of a source belongs to the library whose prefix is the longest that fits.
func TestLibraryOfTheLongestPrefix(t *testing.T) {
	l := &loader{lib: &library.Library{}}
	for _, path := range []string{"a", "a/b"} {
		src := sources.New("file:///t/team.git", "v1", path)
		l.gits = append(l.gits, &GitSource{Source: src, Lib: library.FromFiles(src.Prefix(), map[string]repo.Entry{}, nil)})
	}
	for path, want := range map[string]*library.Library{
		"<file:///t/team.git@v1>/a/packs/x/pack.yaml":   l.gits[0].Lib,
		"<file:///t/team.git@v1>/a/b/packs/x/pack.yaml": l.gits[1].Lib,
		"<library>/packs/x/pack.yaml":                   l.lib,
	} {
		if got, ok := l.libraryOf(path); !ok || got != want {
			t.Errorf("%s: %v %v", path, got, ok)
		}
	}
	if _, ok := l.libraryOf("docs/x.md"); ok {
		t.Error("a file of the repository belongs to a library")
	}
}
