package pattern

import (
	"strings"
	"testing"
)

func TestShared(t *testing.T) {
	for _, p := range []string{
		`^[A-Z][A-Z0-9]{1,5}$`,
		`\b(SHALL|MUST)\b`,
		`^#### Scenario: \S`,
		`\(?=`,         // an escaped ( opens no lookaround
		`[(?=]`,        // nor does ( inside a class
		`a\\1`,         // an escaped backslash before 1 is no backreference
		`[[:alpha:]]+`, // a class name inside a class
		`[a-z&]`,       // a single & is a literal in both
		`(?i)abc`,
		`(?P<name>x)`,
		`[\[]`,
	} {
		if err := Check(p); err != nil {
			t.Errorf("Check(%q) = %v, want nil", p, err)
		}
	}
}

func TestRefused(t *testing.T) {
	for _, c := range []struct{ p, want string }{
		// 1. Lookaround.
		{`^(?=A)`, "lookaround"},
		{`(?!x)`, "lookaround"},
		{`(?<=a)b`, "lookaround"},
		{`(?<!a)b`, "lookaround"},
		// 2. Backreferences.
		{`(a)\1`, "backreference"},
		{`(?P<x>a)\k<x>`, "backreference"},
		// 3. Not accepted by Go, nor by RE2.
		{`[`, "syntax error"},
		{`a{1001}`, "syntax error"},
		{`\C`, "syntax error"},
		{`(?x) a`, "syntax error"},
		// 4. Accepted by Go, refused or read otherwise by Rust.
		{`\Qa.b\E`, "Rust"},
		{`\<word\>`, "Rust"},
		{`a\>`, "Rust"},
		{`\b{start}x`, "Rust"},
		{`[a-z&&[^aeiou]]`, "Rust"},
		{`[\w--x]`, "Rust"},
		{`[a~~b]`, "Rust"},
		{`[a[b]]`, "Rust"},
	} {
		err := Check(c.p)
		if err == nil {
			t.Errorf("Check(%q) = nil, want an error naming %s", c.p, c.want)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("Check(%q) = %v, want it to name %s", c.p, err, c.want)
		}
	}
}
