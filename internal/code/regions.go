package code

import "strings"

// findRegions gives each tag of a file its region: tags on consecutive lines form a group, and
// every tag of a group has the region of the group's last tag.
//
// A blank line directly below the group makes the region the whole file, lines 1 to the last
// line that is not blank, when every line above the group is blank or starts with a mark after
// its indentation and a line below the group is not blank, and empty otherwise; no line below
// makes it empty. Else the region starts
// below the group and ends before the first later line that is a tag indented no deeper than
// the group's last tag, or that is not blank, follows a blank line and is indented no deeper
// than the region's first line, or at the end of the file, without the blank lines at its end.
// bondstone: REQ-TAG-004
func findRegions(f *File, marks []string) {
	isTag := make(map[int]bool, len(f.Tags))
	for _, t := range f.Tags {
		isTag[t.Line] = true
	}
	for i := 0; i < len(f.Tags); {
		j := i
		for j+1 < len(f.Tags) && f.Tags[j+1].Line == f.Tags[j].Line+1 {
			j++
		}
		first, last := regionOf(f, marks, isTag, f.Tags[i].Line, f.Tags[j].Line)
		for _, t := range f.Tags[i : j+1] {
			t.First, t.Last = first, last
		}
		i = j + 1
	}
}

// regionOf gives the region of a group of tags on lines from..to; it is empty, with
// last < first, when the group covers no code.
func regionOf(f *File, marks []string, isTag map[int]bool, from, to int) (first, last int) {
	lines := f.Lines
	empty := func() (int, int) { return to + 1, to }
	if to == len(lines) {
		return empty()
	}
	if lines[to].Blank { // line to+1
		for _, l := range lines[:from-1] {
			if !l.Blank && !startsWithMark(l.Text[l.Indent:], marks) {
				return empty()
			}
		}
		end := len(lines)
		for end > 0 && lines[end-1].Blank {
			end--
		}
		if end <= to { // nothing but blank lines below the group
			return empty()
		}
		return 1, end
	}
	first = to + 1
	indent := lines[to].Indent // of the first line of the region
	depth := lines[to-1].Indent
	end := len(lines)
	for n := to + 2; n <= len(lines); n++ {
		l := lines[n-1]
		if (isTag[n] && l.Indent <= depth) || (!l.Blank && lines[n-2].Blank && l.Indent <= indent) {
			end = n - 1
			break
		}
	}
	for end >= first && lines[end-1].Blank {
		end--
	}
	return first, end
}

func startsWithMark(s string, marks []string) bool {
	for _, m := range marks {
		if m != "" && strings.HasPrefix(s, m) {
			return true
		}
	}
	return false
}
