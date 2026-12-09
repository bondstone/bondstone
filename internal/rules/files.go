package rules

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
	"go.yaml.in/yaml/v3"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
)

// fillPath fills {dir} with the folder of a path and {stem} with its name without its extension;
// a / that follows an empty {dir} at the start is dropped.
// bondstone: REQ-RUL-015, REQ-RUL-017
func fillPath(template, of string) string {
	dir := path.Dir(of)
	if dir == "." {
		dir = ""
	}
	base := path.Base(of)
	stem := strings.TrimSuffix(base, path.Ext(base))
	out := strings.ReplaceAll(strings.ReplaceAll(template, "{dir}", dir), "{stem}", stem)
	if dir == "" && strings.HasPrefix(template, "{dir}/") {
		out = strings.TrimPrefix(out, "/")
	}
	return out
}

// requireFile compares the node's field, or a fixed value, with the scalar at a key of a
// structured file, by their text.
// bondstone: REQ-RUL-015
func (e *evaluator) requireFile(rule *config.Rule, req *config.Requirement, n *documents.Node) []violation {
	filled := fillPath(req.File, n.Document.Path)
	key := strings.Join(req.Key, ".")
	values := baseValues(n)
	if req.Field != "" {
		values["field"] = req.Field
	}
	broken := func(message string) []violation {
		v := ofNode(rule, n, message, detailOf(filled))
		v.values = values
		return []violation{v}
	}
	var want string
	switch {
	case req.Value != nil:
		want = *req.Value
	default:
		have := valuesOf(n, req.Field)
		if len(have) == 0 || !sets(n, req.Field) {
			return broken(fmt.Sprintf("%s does not set the field %q that %s is compared with", subject(n), req.Field, filled))
		}
		want = canonical(fieldType(n, req.Field), have[0])
	}
	found, problem := readKey(e.r, filled, req.Key)
	switch {
	case problem != "":
		return broken(fmt.Sprintf("%s expects %q at %s of %s, and %s", subject(n), want, key, filled, problem))
	case found != want:
		return broken(fmt.Sprintf("%s expects %q at %s of %s, and it holds %q", subject(n), want, key, filled, found))
	}
	return nil
}

// canonical writes a value of a field as ADR-038 compares it: an integer in decimal, and every
// other type as written.
func canonical(kind, s string) string {
	if kind == "integer" {
		if i, err := strconv.Atoi(s); err == nil {
			return strconv.Itoa(i)
		}
	}
	return s
}

// readKey reads a structured file of the repository, JSON, YAML or TOML by its extension, and
// follows the keys, one map key after another. It gives the text of the scalar there, as
// written, or says what it found instead.
// bondstone: REQ-RUL-015
func readKey(r *repo.Repo, file string, keys []string) (found, problem string) {
	if !r.Present(file) {
		return "", "the repository has no file at this path"
	}
	entry, _ := r.Lookup(file)
	switch {
	case entry.Gitlink:
		return "", "the repository has no file at this path"
	case entry.Symlink:
		return "", "it is a symbolic link"
	}
	b, err := r.Read(file)
	if err != nil {
		return "", "it cannot be read: " + err.Error()
	}
	src, err := text.NewSource(file, b)
	if err != nil {
		return "", "it is not valid UTF-8"
	}
	switch strings.ToLower(path.Ext(file)) {
	case ".json":
		return readJSON(src.Text, keys)
	case ".toml":
		return readTOML(src.Text, keys)
	}
	return readYAML(src.Text, keys)
}

func noKey(keys []string) string { return "it has no key " + strings.Join(keys, ".") }

// readJSON reads a number as it was written.
func readJSON(s string, keys []string) (string, string) {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	var root any
	if err := dec.Decode(&root); err != nil {
		return "", "it cannot be parsed as JSON: " + err.Error()
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		return "", "it cannot be parsed as JSON: more than one value"
	}
	v := root
	for _, k := range keys {
		m, ok := v.(map[string]any)
		if !ok {
			return "", noKey(keys)
		}
		if v, ok = m[k]; !ok {
			return "", noKey(keys)
		}
	}
	switch v := v.(type) {
	case string:
		return v, ""
	case json.Number:
		return v.String(), ""
	case bool:
		return strconv.FormatBool(v), ""
	case nil:
		return "", "it holds null there"
	case []any:
		return "", "it holds a list there"
	}
	return "", "it holds a map there"
}

// readYAML keeps the text of a plain scalar as written, and follows aliases.
func readYAML(s string, keys []string) (string, string) {
	var doc yaml.Node
	if err := yaml.NewDecoder(strings.NewReader(s)).Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return "", noKey(keys)
		}
		return "", "it cannot be parsed as YAML: " + strings.TrimPrefix(err.Error(), "yaml: ")
	}
	if len(doc.Content) == 0 {
		return "", noKey(keys)
	}
	n := follow(doc.Content[0])
	for _, k := range keys {
		if n.Kind != yaml.MappingNode {
			return "", noKey(keys)
		}
		var next *yaml.Node
		for i := 0; i+1 < len(n.Content); i += 2 {
			if key := follow(n.Content[i]); key.Kind == yaml.ScalarNode && key.Value == k {
				next = follow(n.Content[i+1])
				break
			}
		}
		if next == nil {
			return "", noKey(keys)
		}
		n = next
	}
	switch {
	case n.Kind == yaml.SequenceNode:
		return "", "it holds a list there"
	case n.Kind == yaml.MappingNode:
		return "", "it holds a map there"
	case n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null":
		return "", "it holds null there"
	}
	return n.Value, ""
}

func follow(n *yaml.Node) *yaml.Node {
	for n.Kind == yaml.AliasNode && n.Alias != nil {
		n = n.Alias
	}
	return n
}

// readTOML validates the file with a parser that types its values, and reads the text of the
// scalar as written with the parser that keeps it.
func readTOML(s string, keys []string) (string, string) {
	if err := toml.Unmarshal([]byte(s), &map[string]any{}); err != nil {
		return "", "it cannot be parsed as TOML: " + err.Error()
	}
	type entry struct {
		path []string
		kind unstable.Kind
		data string
	}
	var entries []entry
	var maps, arrays [][]string // the paths of tables, and of arrays of tables
	var table []string
	partsOf := func(n *unstable.Node) []string {
		var out []string
		for it := n.Key(); it.Next(); {
			out = append(out, string(it.Node().Data))
		}
		return out
	}
	var collect func(prefix []string, n *unstable.Node)
	collect = func(prefix []string, n *unstable.Node) {
		p := append(append([]string(nil), prefix...), partsOf(n)...)
		v := n.Value()
		entries = append(entries, entry{path: p, kind: v.Kind, data: string(v.Data)})
		if v.Kind == unstable.InlineTable {
			maps = append(maps, p)
			for it := v.Children(); it.Next(); {
				collect(p, it.Node())
			}
		}
	}
	var p unstable.Parser
	p.Reset([]byte(s))
	for p.NextExpression() {
		n := p.Expression()
		switch n.Kind {
		case unstable.Table:
			table = partsOf(n)
			maps = append(maps, table)
		case unstable.ArrayTable:
			table = partsOf(n)
			arrays = append(arrays, table)
		case unstable.KeyValue:
			collect(table, n)
		}
	}
	for _, e := range entries {
		if equal(e.path, keys) {
			switch e.kind {
			case unstable.Array:
				return "", "it holds a list there"
			case unstable.InlineTable:
				return "", "it holds a map there"
			}
			return e.data, ""
		}
	}
	for _, a := range arrays {
		if hasPrefix(keys, a) {
			return "", "it holds a list there"
		}
	}
	// A table at the key itself, even an empty one, is a map; a key of a scalar at the key
	// itself was found above.
	for _, m := range append(maps, entryPaths(entries, func(e entry) []string { return e.path })...) {
		if len(m) >= len(keys) && hasPrefix(m, keys) {
			return "", "it holds a map there"
		}
	}
	return "", noKey(keys)
}

func entryPaths[E any](es []E, f func(E) []string) [][]string {
	var out [][]string
	for _, e := range es {
		out = append(out, f(e))
	}
	return out
}

func equal(a, b []string) bool { return len(a) == len(b) && hasPrefix(a, b) }

// hasPrefix tells whether a list starts with another.
func hasPrefix(list, prefix []string) bool {
	if len(prefix) > len(list) {
		return false
	}
	for i := range prefix {
		if list[i] != prefix[i] {
			return false
		}
	}
	return true
}
