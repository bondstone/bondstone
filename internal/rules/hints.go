package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
)

var placeholderRe = regexp.MustCompile(`\{([a-z]+)\}`)

// baseValues gives the values that every node requirement gives: {node}, {document}, {file}
// and {status}.
// bondstone: REQ-RUL-018
func baseValues(n *documents.Node) map[string]string {
	status := n.Status
	if status == "" {
		status = "none"
	}
	return map[string]string{
		"node":     n.ID,
		"document": n.Document.Node.ID,
		"file":     n.Document.Path,
		"status":   status,
	}
}

// linkValues gives the values of a violation of a linked requirement of a diff rule: those of
// the node it lies on, and {link} with the name that the requirement wrote.
// bondstone: REQ-RUL-018
func linkValues(n *documents.Node, link string) map[string]string {
	values := baseValues(n)
	values["link"] = link
	return values
}

// Fill replaces each placeholder of a text that the values give, and leaves no other.
// bondstone: REQ-RUL-018
func Fill(s string, values map[string]string) string {
	return placeholderRe.ReplaceAllStringFunc(s, func(m string) string {
		if v, ok := values[m[1:len(m)-1]]; ok {
			return v
		}
		return m
	})
}

// SplitFix splits a fix at runs of spaces and then fills in each argument, so that a value
// that holds a space stays one argument.
// bondstone: REQ-RUL-018
func SplitFix(fix string, values map[string]string) []string {
	var out []string
	for _, a := range strings.Fields(fix) {
		out = append(out, Fill(a, values))
	}
	return out
}

// DefaultHint gives the hint of a rule that has none: it names what is to be made right, says
// what the rule asks and where to read more.
// bondstone: REQ-RUL-018
func DefaultHint(r *config.Rule, subject string) string {
	d := strings.TrimSpace(r.Description)
	if !strings.HasSuffix(d, ".") && !strings.HasSuffix(d, "!") && !strings.HasSuffix(d, "?") {
		d += "."
	}
	return fmt.Sprintf("Make %s satisfy %s: %s Run bondstone explain %s to see what it asks.", subject, r.FullName(), d, r.FullName())
}

// hintOf gives the hint of a violation: the rule's hint filled in, or the default hint, which
// names the node, the file of an existence rule, or the change.
// bondstone: REQ-RUL-018
func hintOf(r *config.Rule, v *violation) string {
	if r.Hint != "" {
		return strings.TrimSpace(Fill(r.Hint, v.values))
	}
	subject := v.values["node"]
	switch {
	case v.node != nil:
	case r.Kind == "diff":
		subject = "the change"
	default:
		subject = v.values["file"]
	}
	return DefaultHint(r, subject)
}

// fixOf gives the fix of a violation: the rule's fix, filled in and split into arguments, when
// this engine has its command, and nothing otherwise. A violation on the change has no node to
// fill a fix in with, so it has none.
// bondstone: REQ-RUL-018
func fixOf(r *config.Rule, v *violation) []string {
	if r.Fix == "" || !config.HasCommand(r.Fix) || r.Kind == "diff" && v.node == nil {
		return nil
	}
	return SplitFix(r.Fix, v.values)
}
