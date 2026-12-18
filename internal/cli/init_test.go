package cli

import (
	"strings"
	"testing"
)

// The text of the profile that init writes: its fixed lines, the optional ones only when given.
func TestInitProfile(t *testing.T) {
	const head = "# The profile of this repository, written by bondstone init. bondstone check reads it.\n"
	lines := func(l ...string) string { return head + strings.Join(l, "\n") + "\n" }
	for _, c := range []struct {
		name                             string
		engine, target                   string
		presets, adapters, managed, code []string
		want                             string
	}{
		{"nothing given", "1.0.0", "main", nil, nil, nil, nil,
			lines("engine: ^1.0", "target: main")},
		{"the major and minor of the engine", "2.7.3", "trunk", nil, nil, nil, nil,
			lines("engine: ^2.7", "target: trunk")},
		{"an engine that is a release candidate", "1.1.0-rc.1", "main", nil, nil, nil, nil,
			lines("engine: ^1.1", "target: main")},
		{"every option, in the order given", "1.0.0", "trunk", []string{"starter@^1.0", "team@~2.1"}, []string{"speckit@^1.0"},
			[]string{"docs", "notes/"}, []string{"src/**", "**/*.go"},
			lines("engine: ^1.0", "target: trunk", "extends: [starter@^1.0, team@~2.1]", "adapters: [speckit@^1.0]",
				`managed: ["docs", "notes/"]`, "code:", `  include: ["src/**", "**/*.go"]`)},
		{"a range with a comma", "1.0.0", "main", []string{"team@>=1.0, <2"}, nil, nil, nil,
			lines("engine: ^1.0", "target: main", `extends: ["team@>=1.0, <2"]`)},
		{"a range with a space", "1.0.0", "main", []string{"team@>= 1.0"}, nil, nil, nil,
			lines("engine: ^1.0", "target: main", `extends: ["team@>= 1.0"]`)},
		{"an entry that YAML reads otherwise", "1.0.0", "main", nil, []string{"@^1.0", "*@1", "a: b@1"}, nil, nil,
			lines("engine: ^1.0", "target: main", `adapters: ["@^1.0", "*@1", "a: b@1"]`)},
		{"quotes and backslashes", "1.0.0", "main", nil, nil, []string{`a"b\c`}, nil,
			lines("engine: ^1.0", "target: main", `managed: ["a\"b\\c"]`)},
		{"a value with a line break stays one value", "1.0.0", "main\nadopted: x", nil, nil, nil, []string{"a\nb\tc"},
			lines("engine: ^1.0", `target: "main\nadopted: x"`, "code:", `  include: ["a\nb\tc"]`)},
		{"a target that YAML reads otherwise", "1.0.0", "null", nil, nil, nil, nil,
			lines("engine: ^1.0", `target: "null"`)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := initProfile(c.engine, c.target, c.presets, c.adapters, c.managed, c.code); got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}
