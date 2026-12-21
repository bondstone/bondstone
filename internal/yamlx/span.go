package yamlx

import (
	"strings"

	"github.com/bondstone/bondstone/internal/text"
)

// The reader gives where a value starts. An edit also needs where it ends, which is told here
// from the text, for the few kinds of values that bondstone edits.

// Span gives the offsets in the text at which a scalar starts and ends, its quotes included. ok
// is false for a block scalar and for one that is written over several lines.
// bondstone: REQ-EDT-001
func Span(src *text.Source, n *Node) (from, to int, ok bool) {
	if n == nil || n.Kind != Scalar {
		return 0, 0, false
	}
	from = src.Offset(n.Place.Line, n.Place.Column)
	switch rest := src.Text[from:]; n.Style {
	case Plain:
		if n.Text == "" || strings.Contains(n.Text, "\n") || !strings.HasPrefix(rest, n.Text) {
			return 0, 0, false
		}
		return from, from + len(n.Text), true
	case SingleQuoted, DoubleQuoted:
		end := quotedEnd(rest)
		if end < 0 || strings.Contains(rest[:end], "\n") {
			return 0, 0, false
		}
		return from, from + end, true
	}
	return 0, 0, false
}

// quotedEnd gives the length of the quoted scalar that s starts with, or -1: a single-quoted one
// ends at a quote that is not doubled, a double-quoted one at a quote that no \ escapes.
func quotedEnd(s string) int {
	if s == "" || s[0] != '\'' && s[0] != '"' {
		return -1
	}
	quote := s[0]
	for i := 1; i < len(s); i++ {
		switch {
		case quote == '"' && s[i] == '\\':
			i++
		case s[i] != quote:
		case quote == '\'' && i+1 < len(s) && s[i+1] == '\'':
			i++
		default:
			return i + 1
		}
	}
	return -1
}

// LastLine gives the number of the last line of the i-th pair of a mapping that is written as a
// block: the line before the next key, or before the end of the mapping, without the blank lines
// and comments that follow the value.
// bondstone: REQ-EDT-001
func LastLine(src *text.Source, m *Node, i int) int {
	key := m.Pairs[i].Key
	indent := key.Place.Column - 1
	last := len(src.LineStarts)
	if i+1 < len(m.Pairs) {
		last = m.Pairs[i+1].Key.Place.Line - 1
	} else {
		// The mapping ends where a line is indented less than its keys, or where the document or
		// the frontmatter ends.
		for line := key.Place.Line + 1; line <= len(src.LineStarts); line++ {
			s := src.Line(line)
			trimmed := strings.TrimLeft(s, " \t")
			marker := s == "---" || s == "..." || strings.HasPrefix(s, "--- ")
			if marker || trimmed != "" && !strings.HasPrefix(trimmed, "#") && len(s)-len(trimmed) < indent {
				last = line - 1
				break
			}
		}
	}
	// A line of a block scalar that starts with # is part of its text, not a comment.
	block := endsInBlockScalar(m.Pairs[i].Value)
	for last > key.Place.Line {
		s := src.Line(last)
		trimmed := strings.TrimLeft(s, " \t")
		comment := strings.HasPrefix(trimmed, "#") && !(block && len(s)-len(trimmed) > indent)
		if trimmed != "" && !comment {
			break
		}
		last--
	}
	return last
}

// endsInBlockScalar tells whether the last scalar of a value is a block scalar.
func endsInBlockScalar(n *Node) bool {
	switch {
	case n.Style == FlowStyle:
		return false
	case n.Kind == Mapping && len(n.Pairs) > 0:
		return endsInBlockScalar(n.Pairs[len(n.Pairs)-1].Value)
	case n.Kind == Sequence && len(n.Items) > 0:
		return endsInBlockScalar(n.Items[len(n.Items)-1])
	}
	return n.Style == Literal || n.Style == Folded
}

// FlowEnd gives the offset of the ] that ends a flow list, or -1.
// bondstone: REQ-EDT-001
func FlowEnd(src *text.Source, n *Node) int {
	s := src.Text
	depth := 0
	// before is the last character that is not blank: a quote opens a quoted scalar only where a
	// value starts, so that the one in it's does not.
	before := byte('[')
	for i := src.Offset(n.Place.Line, n.Place.Column); i < len(s); i++ {
		switch c := s[i]; {
		case c == ' ' || c == '\t' || c == '\n':
			continue
		case c == '#' && i > 0 && strings.IndexByte(" \t\n", s[i-1]) >= 0:
			for i+1 < len(s) && s[i+1] != '\n' {
				i++
			}
			continue
		case (c == '\'' || c == '"') && strings.IndexByte("[{,:", before) >= 0:
			if end := quotedEnd(s[i:]); end > 0 {
				i += end - 1
			}
		case c == '[' || c == '{':
			depth++
		case c == ']' || c == '}':
			if depth--; depth == 0 {
				return i
			}
		}
		before = s[i]
	}
	return -1
}

// EntryIndent gives how the last entry of a block list is indented: the spaces before its -,
// and those before its first key or its value.
// bondstone: REQ-EDT-001
func EntryIndent(src *text.Source, list *Node) (dash, key int) {
	if len(list.Items) == 0 {
		return 0, 2
	}
	at := list.Items[len(list.Items)-1].Place
	key = at.Column - 1
	// The - stands before the value on its line, or alone on a line above it.
	for line := at.Line; line >= 1; line-- {
		s := src.Line(line)
		trimmed := strings.TrimLeft(s, " ")
		if strings.HasPrefix(trimmed, "-") {
			return len(s) - len(trimmed), key
		}
	}
	return max(key-2, 0), key
}
