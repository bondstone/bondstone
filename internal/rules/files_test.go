package rules

import "testing"

// readJSON, readYAML and readTOML say the same of the same value: the text of a scalar as
// written, and for anything else what is there, an empty table or map included.
func TestReadKey(t *testing.T) {
	type read func(string, []string) (string, string)
	formats := map[string]read{"json": readJSON, "yaml": readYAML, "toml": readTOML}
	for _, c := range []struct {
		name  string
		files map[string]string
		keys  []string
		found string
		prob  string
	}{
		{"a scalar as written", map[string]string{
			"json": `{"tool": {"version": 1.10}}`,
			"yaml": "tool:\n  version: 1.10\n",
			"toml": "[tool]\nversion = 1.10\n",
		}, []string{"tool", "version"}, "1.10", ""},
		{"a string by its value", map[string]string{
			"json": `{"name": "a\tb"}`,
			"yaml": "name: \"a\\tb\"\n",
			"toml": "name = \"a\\tb\"\n",
		}, []string{"name"}, "a\tb", ""},
		{"a map", map[string]string{
			"json": `{"tool": {"x": 1}}`,
			"yaml": "tool:\n  x: 1\n",
			"toml": "[tool]\nx = 1\n",
		}, []string{"tool"}, "", "it holds a map there"},
		{"an empty map", map[string]string{
			"json": `{"tool": {}}`,
			"yaml": "tool: {}\n",
			"toml": "[tool]\n",
		}, []string{"tool"}, "", "it holds a map there"},
		{"an empty inline map", map[string]string{
			"toml": "tool = {}\n",
		}, []string{"tool"}, "", "it holds a map there"},
		{"a list", map[string]string{
			"json": `{"v": ["1"]}`,
			"yaml": "v: [\"1\"]\n",
			"toml": "v = [\"1\"]\n",
		}, []string{"v"}, "", "it holds a list there"},
		{"a missing key", map[string]string{
			"json": `{"tool": {"x": 1}}`,
			"yaml": "tool:\n  x: 1\n",
			"toml": "[tool]\nx = 1\n",
		}, []string{"tool", "y"}, "", "it has no key tool.y"},
	} {
		for format, s := range c.files {
			found, prob := formats[format](s, c.keys)
			if found != c.found || prob != c.prob {
				t.Errorf("%s, %s: got %q and %q, want %q and %q", c.name, format, found, prob, c.found, c.prob)
			}
		}
	}
}
