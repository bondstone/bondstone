package pins

import (
	"bytes"
	"slices"
	"strings"
)

// Header is the first line of the file.
const Header = "# Written by bondstone update. Do not edit: run bondstone update."

// Encode writes .bondstone/pins.yaml: the header, then pins:, when a component is pinned, with
// one entry for each, sorted by kind and then by name, with kind, name, version, source, for a
// git source git, ref and path, and fingerprint, one per line; then sources:, when a source is
// pinned, with one entry for each, sorted by git, ref and path, with git, ref, path and commit.
// It gives nil when nothing is pinned, so that the file is deleted. old is the file that is
// replaced, or nil.
// bondstone: REQ-CMP-008
func Encode(pins []Pin, sources []SourcePin, old []byte) []byte {
	if len(pins) == 0 && len(sources) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString(Header + "\n")
	if len(pins) > 0 {
		sorted := slices.Clone(pins)
		Sort(sorted)
		b.WriteString("pins:\n")
		for _, p := range sorted {
			b.WriteString("  - kind: " + p.Kind + "\n")
			b.WriteString("    name: " + p.Name + "\n")
			b.WriteString("    version: " + p.Version.String() + "\n")
			b.WriteString("    source: " + p.Source + "\n")
			if p.Source == Git {
				b.WriteString("    git: " + scalar(p.URL) + "\n")
				b.WriteString("    ref: " + scalar(p.Ref) + "\n")
				if p.Path != "" {
					b.WriteString("    path: " + scalar(p.Path) + "\n")
				}
			}
			b.WriteString("    fingerprint: " + p.Fingerprint + "\n")
		}
	}
	if len(sources) > 0 {
		sorted := slices.Clone(sources)
		SortSources(sorted)
		b.WriteString("sources:\n")
		for _, s := range sorted {
			b.WriteString("  - git: " + scalar(s.URL) + "\n")
			b.WriteString("    ref: " + scalar(s.Ref) + "\n")
			if s.Path != "" {
				b.WriteString("    path: " + scalar(s.Path) + "\n")
			}
			b.WriteString("    commit: " + s.Commit + "\n")
		}
	}
	out := b.String()
	// The line endings and the byte-order mark of the file that is replaced stay.
	// bondstone: REQ-CMP-012
	rest := bytes.TrimPrefix(old, []byte{0xEF, 0xBB, 0xBF})
	if i := bytes.IndexByte(rest, '\n'); i > 0 && rest[i-1] == '\r' {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	if bytes.HasPrefix(old, []byte{0xEF, 0xBB, 0xBF}) {
		out = "\xEF\xBB\xBF" + out
	}
	return []byte(out)
}

// scalar writes a URL, a ref or a path so that it reads back as given: without quotes when it
// holds only characters that mean nothing in YAML, and otherwise in double quotes, with " and \
// escaped. None holds a line break or another control character.
// bondstone: REQ-CMP-008
func scalar(s string) string {
	plain := s != "" && s != "null" && s != "Null" && s != "NULL" && !strings.HasSuffix(s, ":")
	for i, c := range []byte(s) {
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '.' || c == '/'
		plain = plain && (letter || i > 0 && strings.IndexByte(":@+%=~-", c) >= 0)
	}
	if plain {
		return s
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
