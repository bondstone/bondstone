package yamlx

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/semver"
)

// Reader reads the values of a document as their keys expect them. Every reader reports a
// value that is not what was expected into the sink, gives false, and lets the caller carry
// on. A Bad node gives false without a report, since it was reported already.
type Reader struct {
	Sink *diag.Sink
}

// Map is a mapping that was read: its allowed keys, in the order they were written.
type Map struct {
	Node  *Node
	pairs map[string]Pair
	keys  []string
}

// Get gives the value of a key, or nil.
func (m *Map) Get(key string) *Node {
	if m == nil {
		return nil
	}
	if p, ok := m.pairs[key]; ok {
		return p.Value
	}
	return nil
}

// Key gives the node of a key, or nil.
func (m *Map) Key(key string) *Node {
	if m == nil {
		return nil
	}
	if p, ok := m.pairs[key]; ok {
		return p.Key
	}
	return nil
}

// Has tells whether a key was written.
func (m *Map) Has(key string) bool {
	if m == nil {
		return false
	}
	_, ok := m.pairs[key]
	return ok
}

// Keys gives the keys that were written and allowed, in order.
func (m *Map) Keys() []string {
	if m == nil {
		return nil
	}
	return m.keys
}

// In says where something is, for messages: `"key" in the type adr`.
func In(key, where string) string { return fmt.Sprintf("%q in %s", key, where) }

// found says what a node holds, for messages. wantScalar is true where a single value was
// expected, so that a scalar is named by its text alone.
func found(n *Node, wantScalar bool) string {
	switch n.Kind {
	case Null:
		return "empty"
	case Sequence:
		return "a list"
	case Mapping:
		return "a map"
	}
	if wantScalar {
		return fmt.Sprintf("%q", n.Text)
	}
	return fmt.Sprintf("text %q", n.Text)
}

// Expected reports that a node is not what was expected, saying what it is and what was
// expected instead.
// bondstone: REQ-CFG-004
func (r *Reader) Expected(n *Node, subject, expected string, wantScalar bool) {
	if n == nil || n.Kind == Bad {
		return
	}
	r.Sink.Invalid(n.Place, diag.ProblemWrongValue, "%s is %s; expected %s", subject, found(n, wantScalar), expected)
}

// Map reads a mapping. It reports a key that is not allowed there, naming it and the keys
// that are, and a required key that is missing, at the place of the mapping. allowed nil
// allows every key.
// bondstone: REQ-CFG-005
func (r *Reader) Map(n *Node, where string, allowed, required []string) (*Map, bool) {
	if n == nil || n.Kind == Bad {
		return nil, false
	}
	if n.Kind != Mapping {
		r.Sink.Invalid(n.Place, diag.ProblemWrongValue, "%s is %s; expected a map", where, found(n, false))
		return nil, false
	}
	m := &Map{Node: n, pairs: map[string]Pair{}}
	for _, p := range n.Pairs {
		if p.Key.Kind != Scalar {
			if p.Key.Kind != Bad {
				r.Sink.Invalid(p.Key.Place, diag.ProblemWrongValue, "a key in %s is %s; expected text", where, found(p.Key, false))
			}
			continue
		}
		if allowed != nil && !contains(allowed, p.Key.Text) {
			r.Sink.Invalid(p.Key.Place, diag.ProblemUnknownKey, "unknown key %q in %s; expected one of %s",
				p.Key.Text, where, strings.Join(allowed, ", "))
			continue
		}
		m.pairs[p.Key.Text] = p
		m.keys = append(m.keys, p.Key.Text)
	}
	ok := true
	for _, k := range required {
		if !m.Has(k) {
			r.Sink.Invalid(n.Place, diag.ProblemMissingKey, "missing required key %q in %s", k, where)
			ok = false
		}
	}
	return m, ok
}

// List reads a sequence.
// bondstone: REQ-CFG-005
func (r *Reader) List(n *Node, subject, of string) ([]*Node, bool) {
	if n == nil || n.Kind == Bad {
		return nil, false
	}
	if n.Kind != Sequence {
		r.Expected(n, subject, "a list of "+of, false)
		return nil, false
	}
	return n.Items, true
}

// OneOrList reads a single value or a list of them as a list.
func (r *Reader) OneOrList(n *Node, subject, of string) ([]*Node, bool) {
	if n == nil || n.Kind == Bad {
		return nil, false
	}
	if n.Kind == Sequence {
		return n.Items, true
	}
	if n.Kind == Null {
		r.Expected(n, subject, of+" or a list of them", true)
		return nil, false
	}
	return []*Node{n}, true
}

// Text reads a scalar as text, exactly as written.
// bondstone: REQ-CFG-005
func (r *Reader) Text(n *Node, subject string) (string, bool) {
	if n == nil || n.Kind == Bad {
		return "", false
	}
	if n.Kind != Scalar {
		r.Expected(n, subject, "text", true)
		return "", false
	}
	return n.Text, true
}

// NonEmptyText reads text that is not empty.
// bondstone: REQ-CFG-005
func (r *Reader) NonEmptyText(n *Node, subject string) (string, bool) {
	if n == nil || n.Kind == Bad {
		return "", false
	}
	if n.Kind != Scalar || strings.TrimSpace(n.Text) == "" {
		r.Expected(n, subject, "text that is not empty", true)
		return "", false
	}
	return n.Text, true
}

// Bool reads true or false, written without quotes.
// bondstone: REQ-CFG-005
func (r *Reader) Bool(n *Node, subject string) (bool, bool) {
	if n == nil || n.Kind == Bad {
		return false, false
	}
	if n.Kind == Scalar && n.Style == Plain && (n.Text == "true" || n.Text == "false") {
		return n.Text == "true", true
	}
	r.Expected(n, subject, "true or false", true)
	return false, false
}

var intRe = regexp.MustCompile(`^-?[0-9]+$`)

// Int reads a decimal integer, written without quotes.
// bondstone: REQ-CFG-005
func (r *Reader) Int(n *Node, subject string) (int, bool) {
	if n == nil || n.Kind == Bad {
		return 0, false
	}
	if n.Kind == Scalar && n.Style == Plain && intRe.MatchString(n.Text) {
		if v, err := strconv.Atoi(n.Text); err == nil {
			return v, true
		}
	}
	r.Expected(n, subject, "a decimal integer", true)
	return 0, false
}

var dateRe = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

// IsDate tells whether a scalar is a date YYYY-MM-DD, with or without quotes, that the
// calendar has.
func IsDate(n *Node) bool {
	if n.Kind != Scalar || (n.Style != Plain && n.Style != SingleQuoted && n.Style != DoubleQuoted) {
		return false
	}
	if !dateRe.MatchString(n.Text) {
		return false
	}
	_, err := time.Parse("2006-01-02", n.Text)
	return err == nil
}

// Date reads a date YYYY-MM-DD.
// bondstone: REQ-CFG-005
func (r *Reader) Date(n *Node, subject string) (string, bool) {
	if n == nil || n.Kind == Bad {
		return "", false
	}
	if IsDate(n) {
		return n.Text, true
	}
	r.Expected(n, subject, "a date YYYY-MM-DD", true)
	return "", false
}

// Version reads a semantic version MAJOR.MINOR.PATCH.
// bondstone: REQ-CFG-005
func (r *Reader) Version(n *Node, subject string) (semver.Version, bool) {
	if n == nil || n.Kind == Bad {
		return semver.Version{}, false
	}
	if n.Kind == Scalar {
		if v, err := semver.ParseVersion(n.Text); err == nil {
			return v, true
		}
	}
	r.Expected(n, subject, "a semantic version such as 1.0.0", true)
	return semver.Version{}, false
}

// Range reads a range of versions.
// bondstone: REQ-CFG-005
func (r *Reader) Range(n *Node, subject string) (semver.Range, bool) {
	if n == nil || n.Kind == Bad {
		return semver.Range{}, false
	}
	if n.Kind == Scalar {
		rg, err := semver.ParseRange(n.Text)
		if err == nil {
			return rg, true
		}
		r.Sink.Invalid(n.Place, diag.ProblemWrongValue,
			"%s is the range %q, which cannot be read: %v; expected a range such as ^1.0", subject, n.Text, err)
		return semver.Range{}, false
	}
	r.Expected(n, subject, "a range of versions such as ^1.0", true)
	return semver.Range{}, false
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
