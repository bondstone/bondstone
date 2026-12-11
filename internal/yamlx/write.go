package yamlx

import (
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
)

// Write gives a value as it is written into YAML so that it reads back as given: without quotes
// when it reads as the same text that way, and otherwise in double quotes, with " and \ escaped
// by \. inList says that it is an element of a flow list or a value of a flow mapping, where a
// comma or a bracket needs quotes too. The value holds no line break and no other control
// character.
// bondstone: REQ-EDT-002
func Write(s string, inList bool) string {
	if readsPlain(s, inList) {
		return s
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// WriteList gives a list as a flow list, each element written as Write writes it.
// bondstone: REQ-EDT-002
func WriteList(values []string) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = Write(v, true)
	}
	return "[" + strings.Join(out, ", ") + "]"
}

// readsPlain tells whether a value written without quotes reads back as one plain scalar with
// the same text. An empty value, and those that YAML reads as nothing, never do.
// bondstone: REQ-EDT-002
func readsPlain(s string, inList bool) bool {
	if slices.Contains([]string{"", "~", "null", "Null", "NULL"}, s) {
		return false
	}
	line := "k: " + s
	if inList {
		if strings.ContainsAny(s, ",[]{}") {
			return false
		}
		line = "k: [" + s + "]"
	}
	src, err := text.NewSource("", []byte(line+"\n"))
	if err != nil {
		return false
	}
	var sink diag.Sink
	d, ok := Parse(src, &sink)
	if !ok || sink.Len() > 0 || d.Root.Kind != Mapping || len(d.Root.Pairs) != 1 {
		return false
	}
	v := d.Root.Pairs[0].Value
	if inList {
		if v.Kind != Sequence || len(v.Items) != 1 {
			return false
		}
		v = v.Items[0]
	}
	return v.Kind == Scalar && v.Style == Plain && v.Text == s
}
