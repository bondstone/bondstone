package known

import (
	"bytes"
	"cmp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// header is the first line of a recorded list.
const header = "# Written by bondstone baseline. Do not edit: run bondstone baseline."

var bom = []byte{0xEF, 0xBB, 0xBF}

// Entry gives the entry that records a violation: its rule, its node or else its file, and its
// detail. ok is false for a violation that names neither, which no entry can record.
// bondstone: REQ-ADO-006
func Entry(d diag.Diagnostic) (e config.KnownEntry, ok bool) {
	node, file := targetOf(d)
	return config.KnownEntry{Rule: d.Rule, Node: node, File: file, Detail: d.Detail}, node != "" || file != ""
}

// Record gives the bytes of the list that holds the entries, each once, sorted by rule, then by
// node or file, then by detail, an entry without detail first. old are the bytes of the list
// that exists, whose line endings and byte-order mark the new one keeps, or nil. It gives nil
// when there is no entry.
// bondstone: REQ-ADO-005
func Record(entries []config.KnownEntry, old []byte) []byte {
	sorted := Sorted(entries)
	if len(sorted) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString(header + "\nknown:\n")
	for _, e := range sorted {
		b.WriteString("  - rule: " + value(e.Rule) + "\n")
		if e.Node != "" {
			b.WriteString("    node: " + value(e.Node) + "\n")
		} else {
			b.WriteString("    file: " + value(e.File) + "\n")
		}
		if e.Detail != nil {
			b.WriteString("    detail: " + value(*e.Detail) + "\n")
		}
	}
	return asBefore(b.String(), old)
}

// Sorted gives the entries in the order of the list, each once.
// bondstone: REQ-ADO-005
func Sorted(entries []config.KnownEntry) []config.KnownEntry {
	out := slices.Clone(entries)
	detail := func(e config.KnownEntry) (bool, string) {
		if e.Detail == nil {
			return false, ""
		}
		return true, *e.Detail
	}
	slices.SortStableFunc(out, func(a, b config.KnownEntry) int {
		has, da := detail(a)
		hasB, db := detail(b)
		order := cmp.Or(strings.Compare(a.Rule, b.Rule), strings.Compare(a.Node+a.File, b.Node+b.File), strings.Compare(a.Node, b.Node))
		if order != 0 {
			return order
		}
		switch {
		case has == hasB:
			return strings.Compare(da, db)
		case has:
			return 1
		}
		return -1
	})
	return slices.CompactFunc(out, func(a, b config.KnownEntry) bool { return EntryKey(a) == EntryKey(b) })
}

// value writes a value so that it reads back as given. A character that does not show, such as a
// line break in the target of a link, is written escaped in double quotes.
// bondstone: REQ-ADO-005
func value(s string) string {
	if strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsGraphic(r) }) {
		return strconv.Quote(s)
	}
	return yamlx.Write(s, false)
}

// asBefore gives a new list with the line endings and the byte-order mark of the one it replaces:
// CRLF when the first line of that one ends so.
// bondstone: REQ-ADO-005
func asBefore(list string, old []byte) []byte {
	if at := bytes.IndexByte(old, '\n'); at > 0 && old[at-1] == '\r' {
		list = strings.ReplaceAll(list, "\n", "\r\n")
	}
	if bytes.HasPrefix(old, bom) {
		return append(slices.Clone(bom), list...)
	}
	return []byte(list)
}

// Prune gives the bytes of the list without the entries to drop, with every other byte as it
// was, or nil when no entry is left.
// bondstone: REQ-ADO-011
func Prune(old []byte, drop []config.KnownEntry) []byte {
	ed, err := text.NewEditor(config.KnownPath, old)
	if err != nil {
		return old
	}
	doc, ok := yamlx.Parse(ed.Source, &diag.Sink{})
	if !ok || doc.Root.Kind != yamlx.Mapping {
		return old
	}
	var list *yamlx.Node
	for _, p := range doc.Root.Pairs {
		if p.Key.Text == "known" {
			list = p.Value
		}
	}
	if list == nil {
		return old
	}
	places := map[text.Place]bool{}
	for _, e := range drop {
		places[e.Place] = true
	}
	dropped := make([]bool, len(list.Items))
	n := 0
	for i, item := range list.Items {
		if places[config.EntryPlace(doc, item)] {
			dropped[i], n = true, n+1
		}
	}
	switch {
	case n == 0:
		return old
	case n == len(list.Items):
		return nil
	case list.Style == yamlx.FlowStyle:
		pruneFlow(ed, list, dropped)
	default:
		pruneBlock(ed, list, dropped)
	}
	return ed.Bytes()
}

// pruneBlock removes the lines of each dropped entry of a block list, from the line of its - to
// the last line of its value.
// bondstone: REQ-ADO-011
func pruneBlock(ed *text.Editor, list *yamlx.Node, dropped []bool) {
	src := ed.Source
	start := func(line int) int {
		if line > len(src.LineStarts) {
			return len(src.Text)
		}
		return src.LineStarts[line-1]
	}
	for i, item := range list.Items {
		if !dropped[i] {
			continue
		}
		first := item.Place.Line
		for first > 1 && !strings.HasPrefix(strings.TrimLeft(src.Line(first), " \t"), "-") {
			first--
		}
		var last int
		if item.Style == yamlx.FlowStyle {
			last, _ = src.Pos(yamlx.FlowEnd(src, item))
		} else {
			last = yamlx.LastLine(src, item, len(item.Pairs)-1)
		}
		ed.Replace(start(first), start(last+1), "")
	}
}

// pruneFlow removes each run of dropped entries of a flow list with the comma that separates it
// from the entries that stay.
// bondstone: REQ-ADO-011
func pruneFlow(ed *text.Editor, list *yamlx.Node, dropped []bool) {
	src := ed.Source
	start := func(i int) int { return src.Offset(list.Items[i].Place.Line, list.Items[i].Place.Column) }
	end := func(i int) int { return yamlx.FlowEnd(src, list.Items[i]) + 1 }
	for i := 0; i < len(list.Items); i++ {
		if !dropped[i] {
			continue
		}
		j := i
		for j+1 < len(list.Items) && dropped[j+1] {
			j++
		}
		switch {
		case j+1 < len(list.Items):
			to := start(j + 1)
			// A comment between the entries stays.
			if strings.Contains(src.Text[end(j):to], "#") {
				to = end(j) + strings.IndexByte(src.Text[end(j):to], ',') + 1
			}
			ed.Replace(start(i), to, "")
		default:
			// The last run: the comma before it goes with it. A list without a stayed entry
			// before it has none, but then every entry is dropped.
			from := end(i - 1)
			if strings.Contains(src.Text[from:start(i)], "#") {
				ed.Replace(from, from+strings.IndexByte(src.Text[from:start(i)], ',')+1, "")
				from = start(i)
			}
			ed.Replace(from, end(j), "")
		}
		i = j
	}
}
