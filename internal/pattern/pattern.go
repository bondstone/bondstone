// Package pattern checks that a regular expression is written in the syntax that RE2, Go and
// Rust share, so that every implementation reads it alike.
package pattern

import (
	"fmt"
	"regexp/syntax"
	"strings"
)

// Check gives the first problem of a pattern, or nil: lookaround, a backreference, a syntax
// error that Go reports, or a construct that Go accepts and Rust refuses or reads otherwise.
// bondstone: REQ-CFG-024
func Check(p string) error {
	if tok, ok := scan(p, lookaround); ok {
		return fmt.Errorf("holds lookaround %q, which RE2, Go and Rust do not read", tok)
	}
	if tok, ok := scan(p, backreference); ok {
		return fmt.Errorf("holds a backreference %q, which RE2, Go and Rust do not read", tok)
	}
	if _, err := syntax.Parse(p, syntax.Perl); err != nil {
		msg := err.Error()
		if e, ok := err.(*syntax.Error); ok {
			msg = fmt.Sprintf("%s: %q", e.Code, e.Expr)
		}
		return fmt.Errorf("has a syntax error: %s", msg)
	}
	if tok, ok := scan(p, notShared); ok {
		return fmt.Errorf("holds %q, which Go reads but Rust refuses or reads otherwise", tok)
	}
	return nil
}

// A matcher looks at the pattern from i on, outside or inside a character class, and gives
// the construct it finds there.
type matcher func(p string, i int, inClass bool) (string, bool)

// scan walks a pattern, skipping escaped characters, and gives the first construct that a
// matcher finds.
func scan(p string, m matcher) (string, bool) {
	inClass := false
	for i := 0; i < len(p); i++ {
		if tok, ok := m(p, i, inClass); ok {
			return tok, true
		}
		switch c := p[i]; {
		case c == '\\':
			i++ // the escaped character is never syntax
		case c == '[' && !inClass:
			inClass = true
			// A ] right after [ or [^ is a literal.
			if strings.HasPrefix(p[i+1:], "^]") {
				i += 2
			} else if strings.HasPrefix(p[i+1:], "]") {
				i++
			}
		case c == '[' && inClass:
			if end := classNameEnd(p, i); end > 0 {
				i = end - 1
			}
		case c == ']' && inClass:
			inClass = false
		}
	}
	return "", false
}

func lookaround(p string, i int, inClass bool) (string, bool) {
	if inClass {
		return "", false
	}
	for _, tok := range []string{"(?<=", "(?<!", "(?=", "(?!"} {
		if strings.HasPrefix(p[i:], tok) {
			return tok, true
		}
	}
	return "", false
}

func backreference(p string, i int, _ bool) (string, bool) {
	if p[i] != '\\' || i+1 >= len(p) {
		return "", false
	}
	if c := p[i+1]; c >= '1' && c <= '9' {
		return p[i : i+2], true
	}
	if strings.HasPrefix(p[i+1:], "k<") {
		return `\k<`, true
	}
	return "", false
}

func notShared(p string, i int, inClass bool) (string, bool) {
	rest := p[i:]
	if !inClass {
		for _, tok := range []string{`\Q`, `\<`, `\>`, `\b{`, `\B{`} {
			if strings.HasPrefix(rest, tok) {
				return tok, true
			}
		}
		if strings.HasPrefix(rest, "(?") {
			// Flags: (?flags) or (?flags:...); anything else, such as (?P<name>, is a group.
			j := 2
			for j < len(rest) && strings.IndexByte("imsuUxR-", rest[j]) >= 0 {
				j++
			}
			if j < len(rest) && (rest[j] == ')' || rest[j] == ':') && strings.ContainsAny(rest[2:j], "xR") {
				return rest[:j+1], true
			}
		}
		return "", false
	}
	for _, tok := range []string{"&&", "--", "~~"} {
		if strings.HasPrefix(rest, tok) {
			return tok, true
		}
	}
	if rest[0] == '[' && classNameEnd(p, i) < 0 {
		return "[", true
	}
	return "", false
}

// classNameEnd gives the end of a class name such as [:alpha:] that starts at i, or -1.
func classNameEnd(p string, i int) int {
	if !strings.HasPrefix(p[i:], "[:") {
		return -1
	}
	end := strings.Index(p[i+2:], ":]")
	if end < 0 {
		return -1
	}
	return i + 2 + end + 2
}
