// Package trailer reads the trailers of a commit message that exempt a change from diff rules:
// which lines of a message are trailers, what makes one malformed, and the form of one that the
// command line gives.
package trailer

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Trailer is a line of a commit message, or of the command line, that exempts a change.
type Trailer struct {
	Key     string   // as written
	Value   string   // as written, continuation lines joined with one space
	Written string   // <key>: <value>, or <key>: without a value
	Nodes   []string // the ids in brackets, trimmed; empty without brackets
	Reason  string   // the text after the brackets, or the whole value without them, trimmed
	UTF8    bool     // whether the value is UTF-8
}

// Read gives the trailers of a message whose lines end in LF: the lines of its last paragraph,
// when that is not its first, that start with one of the keys, in any case, followed by a colon
// and a space or the end of the line. A line of that paragraph that starts with a space or a tab
// continues the value of the trailer above it. A paragraph ends at a line that holds nothing but
// spaces and tabs.
// bondstone: REQ-EXM-001
func Read(message string, keys []string) []Trailer {
	lines := strings.Split(message, "\n")
	blank := func(s string) bool { return strings.Trim(s, " \t") == "" }
	end := len(lines)
	for end > 0 && blank(lines[end-1]) {
		end--
	}
	start := end
	for start > 0 && !blank(lines[start-1]) {
		start--
	}
	if !slices.ContainsFunc(lines[:start], func(s string) bool { return !blank(s) }) {
		return nil
	}
	var out []Trailer
	var key string
	var value []string
	open := false // whether the line above belongs to a trailer
	closeTrailer := func() {
		if open {
			out = append(out, newTrailer(key, strings.Join(value, " ")))
			open = false
		}
	}
	for _, line := range lines[start:end] {
		if line[0] == ' ' || line[0] == '\t' {
			if more := strings.TrimSpace(line); open && more != "" {
				value = append(value, more)
			}
			continue
		}
		closeTrailer()
		k, rest, ok := cut(line)
		if ok && slices.ContainsFunc(keys, func(wanted string) bool { return strings.EqualFold(wanted, k) }) {
			key, value, open = k, nil, true
			if first := strings.TrimSpace(rest); first != "" {
				value = []string{first}
			}
		}
	}
	closeTrailer()
	return out
}

// Given reads a trailer given on the command line: a key of letters, digits and - that starts
// with a letter, a colon, and a space and a value or nothing. Lines after the first continue the
// value. It gives false for text that is no such trailer.
// bondstone: REQ-EXM-006
func Given(s string) (Trailer, bool) {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	key, rest, ok := cut(lines[0])
	if !ok || !keyForm.MatchString(key) {
		return Trailer{}, false
	}
	var value []string
	for _, part := range append([]string{rest}, lines[1:]...) {
		if part = strings.TrimSpace(part); part != "" {
			value = append(value, part)
		}
	}
	return newTrailer(key, strings.Join(value, " ")), true
}

// keyForm is a trailer key, as a diff rule writes one under exempt.
var keyForm = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*$`)

// cut splits a line into its key and what follows the colon, when a space or the end of the line
// follows the colon.
// bondstone: REQ-EXM-001
func cut(line string) (key, rest string, ok bool) {
	key, rest, ok = strings.Cut(line, ":")
	return key, rest, ok && (rest == "" || rest[0] == ' ')
}

// newTrailer reads the value of a trailer: the ids in the brackets it starts with, and the
// reason after them.
// bondstone: REQ-EXM-001
func newTrailer(key, value string) Trailer {
	t := Trailer{Key: key, Value: value, Written: key + ":", Nodes: []string{}, Reason: value, UTF8: utf8.ValidString(value)}
	if value != "" {
		t.Written += " " + value
	}
	if inside, after, ok := brackets(value); ok {
		t.Reason = strings.TrimSpace(after)
		if strings.TrimSpace(inside) != "" {
			for _, id := range strings.Split(inside, ",") {
				t.Nodes = append(t.Nodes, strings.TrimSpace(id))
			}
		}
	}
	return t
}

// Problems says what makes a trailer malformed, where its value is neither a reason nor ids in
// brackets and then a reason, as the words that follow it in a sentence; nothing for one that is
// well formed. isNode tells whether an id names a node.
// bondstone: REQ-EXM-002
func Problems(t Trailer, isNode func(string) bool) []string {
	if !t.UTF8 {
		return []string{"is not UTF-8"}
	}
	var out []string
	if strings.HasPrefix(t.Value, "[") {
		inside, _, closed := brackets(t.Value)
		switch {
		case !closed:
			return []string{"has a [ and no ]"}
		case strings.TrimSpace(inside) == "":
			out = append(out, "names no node in its brackets")
		}
		if slices.Contains(t.Nodes, "") {
			out = append(out, "has an empty id in its brackets")
		}
		for i, id := range t.Nodes {
			if id != "" && !isNode(id) && !slices.Contains(t.Nodes[:i], id) {
				out = append(out, "names "+id+" in its brackets, which is no node")
			}
		}
	}
	if t.Reason == "" {
		out = append(out, "has no reason")
	}
	return out
}

// brackets splits a value that starts with [ at the first ].
// bondstone: REQ-EXM-001
func brackets(value string) (inside, after string, ok bool) {
	rest, opened := strings.CutPrefix(value, "[")
	if !opened {
		return "", "", false
	}
	return strings.Cut(rest, "]")
}
