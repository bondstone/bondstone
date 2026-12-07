package config

import (
	"regexp"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/yamlx"
)

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// reservedComponents are names that no component may have.
var reservedComponents = []string{"profile", "bondstone"}

// isName tells whether a text is a well-formed name.
func isName(s string) bool { return nameRe.MatchString(s) }

// name reads a name of a component, type, field, status, link, inverse, role, rule or view:
// lowercase ASCII letters, digits and -, starting with a letter. what says what it names,
// such as "type".
// bondstone: REQ-CFG-011
func (l *loader) name(n *yamlx.Node, what string) (string, bool) {
	if n == nil || n.Kind == yamlx.Bad {
		return "", false
	}
	if n.Kind != yamlx.Scalar {
		l.r.Expected(n, "a "+what+" name", "a name", true)
		return "", false
	}
	if !isName(n.Text) {
		l.sink.Invalid(n.Place, diag.ProblemName,
			"%q is not a well-formed %s name; expected lowercase ASCII letters, digits and -, starting with a letter",
			n.Text, what)
		return n.Text, false
	}
	return n.Text, true
}

// componentName checks the name of a component: well-formed, and not reserved.
// bondstone: REQ-CFG-011
func (l *loader) componentName(s string, n *yamlx.Node, kind string) bool {
	if !isName(s) {
		l.sink.Invalid(n.Place, diag.ProblemName,
			"%q is not a well-formed %s name; expected lowercase ASCII letters, digits and -, starting with a letter",
			s, kind)
		return false
	}
	for _, r := range reservedComponents {
		if s == r {
			l.sink.Invalid(n.Place, diag.ProblemReserved,
				"%q is reserved; expected a %s name other than profile and bondstone", s, kind)
			return false
		}
	}
	return true
}
