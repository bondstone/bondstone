package pins

import (
	"bytes"
	"strings"
)

// Header is the first line of the file.
const Header = "# Written by bondstone update. Do not edit: run bondstone update."

// Encode writes the pins as .bondstone/pins.yaml: the header, pins:, and one entry for each
// pin, sorted by kind and then by name, each with kind, name, version, source and
// fingerprint, one per line. It gives nil when no pin is left, so that the file is deleted.
// old is the file that is replaced, or nil.
// bondstone: REQ-CMP-008
func Encode(pins []Pin, old []byte) []byte {
	if len(pins) == 0 {
		return nil
	}
	sorted := append([]Pin(nil), pins...)
	Sort(sorted)
	var b strings.Builder
	b.WriteString(Header + "\npins:\n")
	for _, p := range sorted {
		b.WriteString("  - kind: " + p.Kind + "\n")
		b.WriteString("    name: " + p.Name + "\n")
		b.WriteString("    version: " + p.Version.String() + "\n")
		b.WriteString("    source: " + Source + "\n")
		b.WriteString("    fingerprint: " + p.Fingerprint + "\n")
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
