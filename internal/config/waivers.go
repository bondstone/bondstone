package config

import (
	"fmt"
	"strings"

	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Waiver is one entry of the profile's waivers, as it was read. gate judges it.
type Waiver struct {
	Rule    string
	Node    string
	File    string
	All     *bool
	Until   string // a date YYYY-MM-DD, or "" when not written or not a date
	Reason  string
	Place   text.Place      // the entry: the - of the list
	Present map[string]bool // the keys that were written
	Broken  bool            // a value was reported as the wrong kind
}

var waiverKeys = []string{"rule", "node", "file", "all", "until", "reason"}

// waivers reads the profile's waivers: a list of entries with no keys but rule, node, file,
// all, until and reason, each value of its kind. What a waiver means is judged by gate.
// bondstone: REQ-CFG-035
func (l *loader) waivers(n *yamlx.Node, doc *yamlx.Doc) []Waiver {
	subject := yamlx.In("waivers", "the profile")
	items, ok := l.r.List(n, subject, "entries with rule, until and reason, and a node, a file or all")
	if !ok {
		return nil
	}
	var out []Waiver
	for i, it := range items {
		where := fmt.Sprintf("entry %d of waivers in the profile", i+1)
		w := Waiver{Place: entryPlace(doc, it), Present: map[string]bool{}}
		m, _ := l.r.Map(it, where, waiverKeys, nil)
		if m == nil {
			w.Broken = true
			out = append(out, w)
			continue
		}
		for _, k := range m.Keys() {
			w.Present[k] = true
			v := m.Get(k)
			sub := yamlx.In(k, where)
			var good bool
			switch k {
			case "rule":
				w.Rule, good = l.r.Text(v, sub)
			case "node":
				w.Node, good = l.r.Text(v, sub)
			case "file":
				var g PathGlob
				g, good = l.path(v, sub)
				w.File = g.Text
			case "all":
				var b bool
				if b, good = l.r.Bool(v, sub); good {
					w.All = &b
				}
			case "until":
				w.Until, good = l.r.Date(v, sub)
			case "reason":
				w.Reason, good = l.r.Text(v, sub)
			}
			if !good {
				w.Broken = true
			}
		}
		out = append(out, w)
	}
	return out
}

// entryPlace gives the place of the - that starts a list entry, or the place of the entry's
// first key when that cannot be told.
func entryPlace(doc *yamlx.Doc, n *yamlx.Node) text.Place {
	if doc == nil || doc.Source == nil || n.Place.Line == 0 {
		return n.Place
	}
	line := []rune(doc.Source.Line(n.Place.Line))
	col := n.Place.Column - 1
	if col > len(line) {
		return n.Place
	}
	before := strings.TrimRight(string(line[:col]), " \t")
	if strings.HasSuffix(before, "-") {
		p := n.Place
		p.Column = len([]rune(before))
		return p
	}
	return n.Place
}
