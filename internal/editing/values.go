package editing

import (
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// valueAt reads a value that a line of a field block writes, at its offset in a source, so that
// its places are those of the source.
func valueAt(src *text.Source, offset int, value string) *yamlx.Node {
	line, column := src.Pos(offset)
	padded := strings.Repeat("\n", line-1) + strings.Repeat(" ", column-1) + value
	s, err := text.NewSource(src.Path, []byte(padded))
	if err != nil {
		return nil
	}
	var sink diag.Sink
	doc, ok := yamlx.Parse(s, &sink)
	if !ok || sink.Len() > 0 {
		return nil
	}
	return doc.Root
}

// replaceValue replaces a scalar of a file by a value, keeping the quotes that it is written
// in; inList says that it is an element of a flow list.
// bondstone: REQ-EDT-001
func replaceValue(ed *text.Editor, v *yamlx.Node, value string, inList bool, what string) *Refusal {
	from, to, ok := yamlx.Span(ed.Source, v)
	if !ok {
		return refuse("Write it on one line, then run the command again.", "%s is written over several lines", what)
	}
	switch v.Style {
	case yamlx.SingleQuoted:
		ed.Replace(from+1, to-1, strings.ReplaceAll(value, "'", "''"))
	case yamlx.DoubleQuoted:
		ed.Replace(from+1, to-1, strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value))
	default:
		ed.Replace(from, to, yamlx.Write(value, inList))
	}
	return nil
}

// scalarAt gives the scalar that starts at a place of a file and reads as a text, in the quotes
// that it is written in.
func scalarAt(src *text.Source, at text.Place, value string) *yamlx.Node {
	v := &yamlx.Node{Kind: yamlx.Scalar, Style: yamlx.Plain, Text: value, Place: at}
	if off := src.Offset(at.Line, at.Column); off < len(src.Text) {
		switch src.Text[off] {
		case '\'':
			v.Style = yamlx.SingleQuoted
		case '"':
			v.Style = yamlx.DoubleQuoted
		}
	}
	return v
}
