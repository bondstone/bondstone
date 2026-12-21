package yamlx

import (
	"strconv"
	"strings"
)

// Flow writes a node as flow YAML, as it was written: a map as {k: v, …} in the order written,
// a list as [a, b], and a scalar as it was, a quoted one in its quotes, and a plain one in
// single quotes where flow YAML would read it otherwise.
func Flow(n *Node) string {
	if n == nil {
		return "null"
	}
	switch n.Kind {
	case Mapping:
		parts := make([]string, 0, len(n.Pairs))
		for _, p := range n.Pairs {
			parts = append(parts, Flow(p.Key)+": "+Flow(p.Value))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case Sequence:
		parts := make([]string, 0, len(n.Items))
		for _, it := range n.Items {
			parts = append(parts, Flow(it))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case Scalar:
		switch n.Style {
		case SingleQuoted:
			return "'" + strings.ReplaceAll(n.Text, "'", "''") + "'"
		case DoubleQuoted, Literal, Folded:
			return strconv.Quote(n.Text)
		}
		if plainInFlow(n.Text) {
			return n.Text
		}
		return "'" + strings.ReplaceAll(n.Text, "'", "''") + "'"
	}
	return "null"
}

// plainInFlow tells whether a text that was written plain reads back as the same plain
// scalar in flow YAML.
func plainInFlow(s string) bool {
	if s == "" || s != strings.TrimSpace(s) || strings.ContainsAny(s, ",[]{}\n\t") {
		return false
	}
	if strings.Contains(s, ": ") || strings.Contains(s, " #") || strings.HasSuffix(s, ":") {
		return false
	}
	switch s[0] {
	case '&', '*', '!', '|', '>', '\'', '"', '%', '@', '`', '#':
		return false
	case '-', '?', ':':
		return len(s) > 1 && s[1] != ' '
	}
	return true
}
