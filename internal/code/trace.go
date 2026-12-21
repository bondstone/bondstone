package code

import "slices"

// Touched gives the ids that a modification of a file touches, sorted, each once: each line
// removed from before touches the tags whose region there holds it, and each line added in
// after those whose region there does. A line that is a tag touches nothing when it is added,
// and only the nodes that it names when it is removed.
// bondstone: REQ-RUL-029
func Touched(before, after *File) []string {
	removed, added := diffLines(before.Lines, after.Lines)
	var ids []string
	tags := tagsByLine(before)
	for _, n := range removed {
		if t := tags[n]; t != nil {
			ids = appendIDs(ids, t)
		} else {
			ids = appendHolding(ids, before, n)
		}
	}
	tags = tagsByLine(after)
	for _, n := range added {
		if tags[n] == nil {
			ids = appendHolding(ids, after, n)
		}
	}
	return distinct(ids)
}

// AllCovering gives the ids of every tag of a file whose region covers code, sorted, each once:
// what a file that is added or deleted touches.
// bondstone: REQ-RUL-029
func AllCovering(f *File) []string {
	var ids []string
	for _, t := range f.Tags {
		if t.Covers() {
			ids = appendIDs(ids, t)
		}
	}
	return distinct(ids)
}

func tagsByLine(f *File) map[int]*Tag {
	out := make(map[int]*Tag, len(f.Tags))
	for _, t := range f.Tags {
		out[t.Line] = t
	}
	return out
}

// appendHolding adds the ids of every tag whose region holds a line.
func appendHolding(ids []string, f *File, line int) []string {
	for _, t := range f.Tags {
		if t.First <= line && line <= t.Last {
			ids = appendIDs(ids, t)
		}
	}
	return ids
}

func appendIDs(ids []string, t *Tag) []string {
	for _, id := range t.IDs {
		ids = append(ids, id.Text)
	}
	return ids
}

func distinct(ids []string) []string {
	slices.Sort(ids)
	return slices.Compact(ids)
}
