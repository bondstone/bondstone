// Package sources holds what a git source is, how it is named and what makes it valid, the
// folder of fetched sources, and everything that runs git for a source.
package sources

import (
	"strings"

	"github.com/bondstone/bondstone/internal/pins"
)

// Source is one git source that the profile, a preset or the pins name.
type Source struct {
	Git  string // the URL as written, user info included; never shown
	URL  string // without user info
	Ref  string
	Path string // the folder that holds the components, or "" for the root
}

// New gives the source that these values name.
func New(git, ref, path string) Source {
	return Source{Git: git, URL: withoutUserInfo(git), Ref: ref, Path: path}
}

// withoutUserInfo gives a URL without the user name and password it carries. The user of the
// form [<user>@]<host>:<path> is user info too.
// bondstone: REQ-CMP-017
func withoutUserInfo(url string) string {
	if scheme, rest, ok := strings.Cut(url, "://"); ok {
		end := len(rest)
		if i := strings.IndexAny(rest, "/?#"); i >= 0 {
			end = i
		}
		if at := strings.LastIndexByte(rest[:end], '@'); at >= 0 {
			rest = rest[at+1:]
		}
		return scheme + "://" + rest
	}
	colon := strings.IndexByte(url, ':')
	if colon < 0 {
		return url
	}
	if at := strings.LastIndexByte(url[:colon], '@'); at >= 0 && !strings.ContainsRune(url[:colon], '/') {
		return url[at+1:]
	}
	return url
}

// ID tells one source from another: two entries with the same ID are one source.
// bondstone: REQ-CMP-014
func (s Source) ID() string { return s.URL + "\x00" + s.Ref + "\x00" + s.Path }

// Name is how output and pins name a source.
// bondstone: REQ-CMP-008
func (s Source) Name() string { return pins.SourceName(s.URL, s.Ref, s.Path) }

// Prefix is how a file of a source is named in output: Prefix followed by its path below the
// source's folder.
// bondstone: REQ-CMP-016
func (s Source) Prefix() string {
	prefix := "<" + s.URL + "@" + s.Ref + ">/"
	if s.Path != "" {
		prefix += s.Path + "/"
	}
	return prefix
}

// IsCommit tells whether a ref is the full id of a commit.
func IsCommit(ref string) bool {
	if len(ref) != 40 && len(ref) != 64 {
		return false
	}
	for _, c := range []byte(ref) {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
