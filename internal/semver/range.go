package semver

import (
	"fmt"
	"strings"
)

// Op is the operator of a comparator.
type Op string

const (
	OpCaret Op = "^"
	OpTilde Op = "~"
	OpEq    Op = "="
	OpGt    Op = ">"
	OpGe    Op = ">="
	OpLt    Op = "<"
	OpLe    Op = "<="
	OpAny   Op = "*"
)

// Comparator is one condition of a range.
type Comparator struct {
	Op      Op
	Version Version // missing parts read as 0
	Parts   int     // how many parts were written: 1 to 3
}

// Range is one or more comparators, separated by commas, that a version must all meet.
type Range struct {
	Text        string
	Comparators []Comparator
}

func (r Range) String() string { return r.Text }

// ParseRange reads a range: comparators separated by commas, each ^X.Y, ~X.Y, =X.Y.Z, >,
// >=, < or <= followed by a version whose missing parts read as 0, or * for any version.
// bondstone: REQ-CFG-008
func ParseRange(s string) (Range, error) {
	r := Range{Text: s}
	if strings.TrimSpace(s) == "" {
		return r, fmt.Errorf("the range is empty")
	}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		c, err := parseComparator(part)
		if err != nil {
			return r, err
		}
		r.Comparators = append(r.Comparators, c)
	}
	return r, nil
}

func parseComparator(s string) (Comparator, error) {
	if s == "*" {
		return Comparator{Op: OpAny}, nil
	}
	var op Op
	for _, o := range []Op{OpGe, OpLe, OpCaret, OpTilde, OpEq, OpGt, OpLt} {
		if strings.HasPrefix(s, string(o)) {
			op = o
			break
		}
	}
	if op == "" {
		return Comparator{}, fmt.Errorf("%q has no operator", s)
	}
	rest := strings.TrimSpace(strings.TrimPrefix(s, string(op)))
	parts := strings.Split(rest, ".")
	if rest == "" || len(parts) > 3 {
		return Comparator{}, fmt.Errorf("%q has no version of 1 to 3 parts", s)
	}
	var n [3]int
	for i, p := range parts {
		v, ok := number(p)
		if !ok {
			return Comparator{}, fmt.Errorf("%q is not a version part in %q", p, s)
		}
		n[i] = v
	}
	return Comparator{Op: op, Version: Version{n[0], n[1], n[2]}, Parts: len(parts)}, nil
}

// Accepts tells whether a version meets every comparator of the range.
// bondstone: REQ-CFG-008
func (r Range) Accepts(v Version) bool {
	for _, c := range r.Comparators {
		if !c.accepts(v) {
			return false
		}
	}
	return len(r.Comparators) > 0
}

func (c Comparator) accepts(v Version) bool {
	cmp := v.Compare(c.Version)
	switch c.Op {
	case OpAny:
		return true
	case OpEq:
		return cmp == 0
	case OpGt:
		return cmp > 0
	case OpGe:
		return cmp >= 0
	case OpLt:
		return cmp < 0
	case OpLe:
		return cmp <= 0
	case OpCaret:
		// Below the next major version, or below the next minor version when the major is 0.
		upper := Version{c.Version.Major + 1, 0, 0}
		if c.Version.Major == 0 {
			upper = Version{0, c.Version.Minor + 1, 0}
		}
		return cmp >= 0 && v.Compare(upper) < 0
	case OpTilde:
		return cmp >= 0 && v.Compare(Version{c.Version.Major, c.Version.Minor + 1, 0}) < 0
	}
	return false
}
