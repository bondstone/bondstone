package history

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// change is what first differs between an immutable document and its base version, and where.
type change struct {
	what string
	at   text.Place
}

// immutable reports each document that was immutable in its status at the base and is gone, or
// differs from its base version in more than the fields its type allows: another id included, its
// place not. Each is reported once, at the first difference in its frontmatter, else in its
// body, else in its companions.
// bondstone: REQ-HIS-010
func immutable(model *config.Model, m matching, headRepo, baseRepo *repo.Repo) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, was := range m.deleted {
		if was.Item || !frozen(was) {
			continue
		}
		out = append(out, report(diag.HistoryImmutable, was, text.FileOnly(was.Document.Path),
			fmt.Sprintf("%s was %s at the base and it is deleted", name(was), was.Status), restore(model, was)))
	}
	for _, p := range m.pairs {
		if p.base.Item || !frozen(p.base) {
			continue
		}
		n, was := p.head, p.base
		allowed := was.Type.Traits.Immutable.Fields
		if len(allowed) == 0 {
			allowed = []string{"status"}
		}
		head, base := n.Document, was.Document
		first := documentChange(model, head, base, allowed)
		if first == nil {
			at := baseRepo
			if p.from != nil {
				at = p.from
			}
			first = companions(head, base, headRepo, at)
		}
		if first == nil {
			continue
		}
		out = append(out, report(diag.HistoryImmutable, n, first.at,
			fmt.Sprintf("%s was %s at the base and %s; only %s may change in that status", name(n), was.Status, first.what, andList(allowed)),
			restore(model, n)))
	}
	return out
}

// frozen tells whether the type of a node makes it immutable in its status.
func frozen(n *documents.Node) bool {
	im := n.Type.Traits.Immutable
	return im != nil && n.StatusKnown && slices.Contains(im.Statuses, n.Status)
}

// restore says how to put an immutable document right.
func restore(model *config.Model, n *documents.Node) string {
	if n.Type.Traits.Supersedable == nil {
		return fmt.Sprintf("Restore %s as it was at the base.", name(n))
	}
	return fmt.Sprintf("Restore %s as it was at the base, and record the new choice as a new %s that supersedes it.",
		name(n), typeName(model, n.Type))
}

// documentChange gives the first difference of a document's own text, or nil: a key of the
// frontmatter that changed or was added, else a line of the body, else a key that was removed,
// which has no line to point at.
// bondstone: REQ-HIS-010
func documentChange(model *config.Model, head, base *documents.Document, allowed []string) *change {
	front, removed := frontChange(model, head, base, allowed)
	if front != nil && !removed {
		return front
	}
	if body := bodyChange(head, base); body != nil {
		return body
	}
	return front
}

// frontChange gives the first difference of the frontmatter of a document, or nil, and whether
// it is a key that was removed.
func frontChange(model *config.Model, head, base *documents.Document, allowed []string) (*change, bool) {
	list := func(key string) bool {
		if f := base.Type.Fields[key]; f != nil && f.Many {
			return true
		}
		return slices.ContainsFunc(model.LinksFrom(base.Type), func(l *config.Link) bool {
			return l.Name == key || l.QualifiedName() == key
		})
	}
	d := frontDifference(head.Front, base.Front, allowed, list)
	if d == nil {
		return nil, false
	}
	at, removed := d.at, d.how == "removed"
	if removed {
		at = text.FileOnly(head.Path)
	}
	if d.key == "id" && d.how == "changed" && d.was.Kind == yamlx.Scalar {
		return &change{what: fmt.Sprintf("it had the id %s at the base", d.was.Text), at: at}, false
	}
	how := map[string]string{"changed": "changed", "added": "was added", "removed": "was removed"}[d.how]
	return &change{what: fmt.Sprintf("its %s %s", d.key, how), at: at}, removed
}

// difference is a key of the frontmatter that differs.
type difference struct {
	key string
	how string      // changed, added or removed
	at  text.Place  // of the key in the head; not set for a key that was removed
	was *yamlx.Node // its value at the base, or nil for a key that was added
}

// frontDifference compares two frontmatter mappings by what their keys read as, apart from the
// keys that may change: first, in the order of the head, a key that was added or whose value
// differs, then, in the order of the base, a key that was removed. The order of keys, quotes and
// comments never count. list tells whether a key reads as a list, so that one value written
// alone equals a list of it.
// bondstone: REQ-HIS-010
func frontDifference(head, base *yamlx.Node, allowed []string, list func(key string) bool) *difference {
	now, then := pairs(head), pairs(base)
	find := func(in []yamlx.Pair, key string) *yamlx.Node {
		for _, p := range in {
			if keyText(p.Key) == key {
				return p.Value
			}
		}
		return nil
	}
	for _, p := range now {
		key := keyText(p.Key)
		if slices.Contains(allowed, key) {
			continue
		}
		was := find(then, key)
		switch {
		case was == nil:
			return &difference{key: key, how: "added", at: p.Key.Place}
		case !sameValue(p.Value, was, list(key)):
			return &difference{key: key, how: "changed", at: p.Key.Place, was: was}
		}
	}
	for _, p := range then {
		if key := keyText(p.Key); !slices.Contains(allowed, key) && find(now, key) == nil {
			return &difference{key: key, how: "removed", was: p.Value}
		}
	}
	return nil
}

// pairs gives the keys of a frontmatter, none for a file without one.
func pairs(front *yamlx.Node) []yamlx.Pair {
	if front == nil {
		return nil
	}
	return front.Pairs
}

func keyText(k *yamlx.Node) string {
	if k.Kind == yamlx.Scalar {
		return k.Text
	}
	return yamlx.Flow(k)
}

// sameValue tells whether two values read the same: a scalar by its text, a list item by item,
// and a map key by key whatever their order.
func sameValue(a, b *yamlx.Node, list bool) bool {
	if list {
		return slices.EqualFunc(values(a), values(b), func(a, b *yamlx.Node) bool { return sameValue(a, b, false) })
	}
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case yamlx.Scalar:
		return a.Text == b.Text
	case yamlx.Sequence:
		return slices.EqualFunc(a.Items, b.Items, func(a, b *yamlx.Node) bool { return sameValue(a, b, false) })
	case yamlx.Mapping:
		if len(a.Pairs) != len(b.Pairs) {
			return false
		}
		other := map[string]*yamlx.Node{}
		for _, p := range b.Pairs {
			other[keyText(p.Key)] = p.Value
		}
		for _, p := range a.Pairs {
			if v := other[keyText(p.Key)]; v == nil || !sameValue(p.Value, v, false) {
				return false
			}
		}
	}
	return true
}

// values gives the items of a value that reads as a list: none for an empty one, and one for a
// value written alone.
func values(v *yamlx.Node) []*yamlx.Node {
	switch v.Kind {
	case yamlx.Null:
		return nil
	case yamlx.Sequence:
		return v.Items
	}
	return []*yamlx.Node{v}
}

// bodyChange gives the first line of the body of a document that differs, or nil.
func bodyChange(head, base *documents.Document) *change {
	now := head.Source.Text[head.BodyStart:]
	i, same := firstDifferentLine(now, base.Source.Text[base.BodyStart:])
	if same {
		return nil
	}
	first, _ := head.Source.Pos(head.BodyStart)
	return &change{what: "its body changed", at: lineOf(head.Path, now, i, first)}
}

// lineOf gives the place of line i, from 0, of a text that starts on line first of a file, or
// the file when the text has no such line.
func lineOf(file, s string, i, first int) text.Place {
	if i >= len(lines(s)) {
		return text.FileOnly(file)
	}
	return text.Place{File: file, Line: first + i, Column: 1}
}

// lines splits text whose line endings are LF into its lines. The LF at the end never counts.
func lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// firstDifferentLine gives the first line, from 0, at which two texts differ, or that they are
// the same.
func firstDifferentLine(head, base string) (int, bool) {
	a, b := lines(head), lines(base)
	for i := range max(len(a), len(b)) {
		if i >= len(a) || i >= len(b) || a[i] != b[i] {
			return i, false
		}
	}
	return 0, true
}

// companions gives the first change of a document's companions, or nil: the files that the
// entries of its derived status name, in its folder, but for the document itself. One that was
// added or deleted, or whose text differs, changes the document; one that cannot be read counts
// as changed.
// bondstone: REQ-HIS-011
func companions(head, base *documents.Document, headRepo, baseRepo *repo.Repo) *change {
	seen := map[string]bool{}
	for _, entry := range base.Type.Traits.DerivedStatus {
		var file *config.PathGlob
		switch {
		case entry.Exists != nil:
			file = entry.Exists
		case entry.TasksDone != nil:
			file = entry.TasksDone
		default:
			continue
		}
		then, now := path.Join(path.Dir(base.Path), file.Text), path.Join(path.Dir(head.Path), file.Text)
		if then == base.Path || seen[then] {
			continue
		}
		seen[then] = true
		was, is := baseRepo.Present(then), headRepo.Present(now)
		switch {
		case !was && !is:
			continue
		case !was:
			return &change{what: now + " was added", at: text.FileOnly(now)}
		case !is:
			return &change{what: now + " was deleted", at: text.FileOnly(now)}
		}
		before, errBefore := source(baseRepo, then)
		after, errAfter := source(headRepo, now)
		if errBefore != nil || errAfter != nil {
			return &change{what: now + " changed", at: text.FileOnly(now)}
		}
		if i, same := firstDifferentLine(after.Text, before.Text); !same {
			return &change{what: now + " changed", at: lineOf(now, after.Text, i, 1)}
		}
	}
	return nil
}

// source reads a file as every reader sees text: without a byte-order mark and with LF.
func source(r *repo.Repo, file string) (*text.Source, error) {
	b, err := r.Read(file)
	if err != nil {
		return nil, err
	}
	return text.NewSource(file, b)
}
