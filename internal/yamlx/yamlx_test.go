package yamlx

import (
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
)

func parse(t *testing.T, s string) (*Doc, *diag.Sink) {
	t.Helper()
	src, err := text.NewSource("f.yaml", []byte(s))
	if err != nil {
		t.Fatal(err)
	}
	var sink diag.Sink
	d, _ := Parse(src, &sink)
	return d, &sink
}

func messages(s *diag.Sink) []string {
	var out []string
	for _, d := range s.Diagnostics() {
		out = append(out, d.Message)
	}
	return out
}

func TestRefused(t *testing.T) {
	for _, c := range []struct {
		name, in, want string
		line, column   int
	}{
		{"anchor", "a: &base 1\n", "an anchor \"&base\"", 1, 4},
		{"alias", "a: &x 1\nb: *x\n", "an alias \"*x\"", 2, 4},
		{"alias of no anchor", "a: 1\nb: *base\n", "an alias \"*base\"", 2, 4},
		{"merge key", "a:\n  <<: {b: 1}\n", "a merge key \"<<\"", 2, 3},
		{"tag", "a: !text x\n", "a tag \"!text\"", 1, 4},
		{"duplicate key", "a: 1\nb: 2\na: 3\n", "duplicate key \"a\", first at line 1", 3, 1},
		{"second document", "a: 1\n---\nb: 2\n", "a second YAML document", 2, 1},
		{"syntax", "a: 1\n  b: 2\n", "the file is not valid YAML", 2, 1},
		{"unclosed flow", "a: 1\nb: [1, 2\n", "the file is not valid YAML", 2, 1},
	} {
		_, sink := parse(t, c.in)
		found := false
		for _, d := range sink.Diagnostics() {
			if strings.HasPrefix(d.Message, c.want) {
				found = true
				if d.Place.Line != c.line || d.Place.Column != c.column {
					t.Errorf("%s: at %d:%d, want %d:%d", c.name, d.Place.Line, d.Place.Column, c.line, c.column)
				}
			}
		}
		if !found {
			t.Errorf("%s: no %q in %q", c.name, c.want, messages(sink))
		}
	}
}

func TestQuotedMergeKeyIsText(t *testing.T) {
	d, sink := parse(t, "\"<<\": 1\n")
	if sink.Len() != 0 || len(d.Root.Pairs) != 1 {
		t.Errorf("a quoted << is refused: %q", messages(sink))
	}
}

func TestScalarsAsWritten(t *testing.T) {
	d, sink := parse(t, "a: 1.0\nb: on\nc: 2026-12-31\nd: \"x\"\ne:\nf: ~\n")
	if sink.Len() != 0 {
		t.Fatal(messages(sink))
	}
	want := map[string]string{"a": "1.0", "b": "on", "c": "2026-12-31", "d": "x", "f": "~"}
	for _, p := range d.Root.Pairs {
		if w, ok := want[p.Key.Text]; ok && (p.Value.Text != w || p.Value.Kind != Scalar) {
			t.Errorf("%s = %q (%v), want %q", p.Key.Text, p.Value.Text, p.Value.Kind, w)
		}
		if p.Key.Text == "e" && p.Value.Kind != Null {
			t.Errorf("e is %v, want Null", p.Value.Kind)
		}
	}
}

func value(t *testing.T, s string) *Node {
	t.Helper()
	d, sink := parse(t, "v: "+s+"\n")
	if sink.Len() != 0 {
		t.Fatalf("%s: %q", s, messages(sink))
	}
	return d.Root.Pairs[0].Value
}

func TestTypedReaders(t *testing.T) {
	read := func(f func(r *Reader, n *Node) bool, s string) bool {
		var sink diag.Sink
		r := &Reader{Sink: &sink}
		ok := f(r, value(t, s))
		if ok != (sink.Len() == 0) {
			t.Errorf("%s: ok %v with %d reports", s, ok, sink.Len())
		}
		return ok
	}
	boolean := func(r *Reader, n *Node) bool { _, ok := r.Bool(n, "v"); return ok }
	integer := func(r *Reader, n *Node) bool { _, ok := r.Int(n, "v"); return ok }
	date := func(r *Reader, n *Node) bool { _, ok := r.Date(n, "v"); return ok }
	version := func(r *Reader, n *Node) bool { _, ok := r.Version(n, "v"); return ok }
	txt := func(r *Reader, n *Node) bool { _, ok := r.Text(n, "v"); return ok }
	list := func(r *Reader, n *Node) bool { _, ok := r.List(n, "v", "things"); return ok }
	for _, c := range []struct {
		name string
		f    func(*Reader, *Node) bool
		ok   []string
		bad  []string
	}{
		{"boolean", boolean, []string{"true", "false"}, []string{"yes", "no", "on", "True", "TRUE", `"true"`, "1"}},
		{"integer", integer, []string{"0", "12", "-3"}, []string{"0x10", "1.5", "1e3", `"1"`, "+1", "1_000", "0o7"}},
		{"date", date, []string{"2026-12-31", `"2026-12-31"`, `'2026-02-28'`}, []string{"31.12.2026", "2026-02-30", "2026-1-1", "today"}},
		{"version", version, []string{"1.0.0", `"2.3.4"`}, []string{"1.0", "01.0.0", "1.0.0-rc"}},
		{"text", txt, []string{"1.0", "on", "2026-12-31", `""`}, []string{"[a]", "{a: 1}"}},
		{"list", list, []string{"[a, b]", "[]"}, []string{"a", "{a: 1}"}},
	} {
		for _, s := range c.ok {
			if !read(c.f, s) {
				t.Errorf("%s refuses %s", c.name, s)
			}
		}
		for _, s := range c.bad {
			if read(c.f, s) {
				t.Errorf("%s accepts %s", c.name, s)
			}
		}
	}
}

func TestMap(t *testing.T) {
	d, _ := parse(t, "a: 1\nb: 2\nzz: 3\n")
	var sink diag.Sink
	r := &Reader{Sink: &sink}
	m, ok := r.Map(d.Root, "the thing", []string{"a", "b", "c"}, []string{"a", "c"})
	if ok || m == nil {
		t.Fatalf("Map gave %v, %v", m, ok)
	}
	got := messages(&sink)
	want := []string{
		`unknown key "zz" in the thing; expected one of a, b, c`,
		`missing required key "c" in the thing`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("messages %q, want %q", got, want)
	}
	if m.Get("zz") != nil || m.Get("a") == nil || strings.Join(m.Keys(), ",") != "a,b" {
		t.Errorf("keys %v", m.Keys())
	}
}

func TestFlow(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"selector", "{type: adr, status: accepted}", "{type: adr, status: accepted}"},
		{"nested", "{all: [{type: adr}, {not: {status: draft}}]}", "{all: [{type: adr}, {not: {status: draft}}]}"},
		{"pattern in single quotes", "{text: '^Owner approved\\.$', section: Notes}", "{text: '^Owner approved\\.$', section: Notes}"},
		{"quote doubled", "{text: 'it''s'}", "{text: 'it''s'}"},
		{"globs", "[\"src/**\", docs/*.md]", "[\"src/**\", docs/*.md]"},
		{"quoted date", "{date: '2027-01-01', until: 2027-06-30}", "{date: '2027-01-01', until: 2027-06-30}"},
		{"block map", "type: adr\nstatus: [accepted, proposed]\n", "{type: adr, status: [accepted, proposed]}"},
		{"plain that flow reads otherwise", "{a: \"x, y\"}", "{a: \"x, y\"}"},
	} {
		d, sink := parse(t, c.in)
		if sink.Len() > 0 {
			t.Fatalf("%s: %v", c.name, messages(sink))
		}
		if got := Flow(d.Root); got != c.want {
			t.Errorf("%s: Flow = %s, want %s", c.name, got, c.want)
		}
	}
}
