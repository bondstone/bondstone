package editing

import (
	"bytes"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Adopt gives the bytes of the profile with id as the value of adopted: in place of the value it
// has, or else as a line at its end that ends as its first line ends. Every other byte stays.
// bondstone: REQ-ADO-001
func Adopt(profile []byte, id string) []byte {
	ed, err := text.NewEditor(config.ProfilePath, profile)
	if err != nil {
		return profile
	}
	doc, ok := yamlx.Parse(ed.Source, &diag.Sink{})
	if !ok || doc.Root.Kind != yamlx.Mapping {
		return profile
	}
	root := doc.Root
	if i := slices.IndexFunc(root.Pairs, func(p yamlx.Pair) bool { return p.Key.Text == "adopted" }); i >= 0 {
		value := root.Pairs[i].Value
		from, to, ok := yamlx.Span(ed.Source, value)
		switch {
		case !ok:
			// A value over several lines is written again on the line of the key.
			key := root.Pairs[i].Key.Place
			last := yamlx.LastLine(ed.Source, root, i)
			from = ed.Source.Offset(key.Line, key.Column)
			to = ed.Source.Offset(last, 1) + len(ed.Source.Line(last))
			ed.Replace(from, to, "adopted: "+id)
		case value.Style == yamlx.SingleQuoted || value.Style == yamlx.DoubleQuoted:
			ed.Replace(from+1, to-1, id)
		default:
			ed.Replace(from, to, id)
		}
		return ed.Bytes()
	}
	end := len(ed.Source.Text)
	if root.Style == yamlx.FlowStyle {
		at := yamlx.FlowEnd(ed.Source, root)
		ed.Replace(at, at, ", adopted: "+id)
		return ed.Bytes()
	}
	line, ending := "adopted: "+id, firstEnding(profile)
	if strings.HasSuffix(ed.Source.Text, "\n") {
		ed.Replace(end, end, line+ending)
	} else {
		ed.Replace(end, end, ending+line)
	}
	return ed.Bytes()
}

// firstEnding gives the line ending of the first line of a file, LF for a file of one line.
func firstEnding(b []byte) string {
	at := bytes.IndexAny(b, "\r\n")
	switch {
	case at < 0 || b[at] == '\n':
		return "\n"
	case at+1 < len(b) && b[at+1] == '\n':
		return "\r\n"
	}
	return "\r"
}
