package text

import (
	"slices"
	"strings"
)

// Editor changes the bytes of a file by places of the text that was read from them, and keeps
// every other byte: line endings and the byte-order mark included.
type Editor struct {
	Source *Source // the text as read, whose offsets and lines the edits name

	bytes []byte
	edits []byteEdit
}

// byteEdit replaces the bytes from from up to to by with; an insertion has from == to.
type byteEdit struct {
	from, to int
	with     string
}

// NewEditor reads the bytes of the file at path for editing.
func NewEditor(path string, b []byte) (*Editor, error) {
	src, err := NewSource(path, b)
	if err != nil {
		return nil, err
	}
	return &Editor{Source: src, bytes: b}, nil
}

// Replace replaces what lies between two offsets of the text by s. Neither holds a line ending.
// bondstone: REQ-EDT-001
func (e *Editor) Replace(from, to int, s string) {
	e.edits = append(e.edits, byteEdit{e.Source.OrigOffset(from), e.Source.OrigOffset(to), s})
}

// Insert inserts whole lines before the line with a number, from 1; one past the last line
// appends them. Each ends as the line it follows does, or, at the top of the file, as the line
// below it. After a last line without a line ending, that line gets the ending of the line above
// it, LF in a file of one line, and the new last line gets none.
// bondstone: REQ-EDT-001
func (e *Editor) Insert(line int, lines []string) {
	if len(lines) == 0 {
		return
	}
	count := e.lineCount()
	if line > count && count > 0 && !strings.HasSuffix(e.Source.Text, "\n") {
		ending := e.endingOf(count - 1)
		at := len(e.bytes)
		e.edits = append(e.edits, byteEdit{at, at, ending + strings.Join(lines, ending)})
		return
	}
	at := len(e.bytes)
	if line <= count {
		at = e.Source.OrigOffset(e.Source.LineStarts[line-1])
	}
	followed := min(line, count+1) - 1
	if followed == 0 {
		followed = 1
	}
	ending := e.endingOf(followed)
	e.edits = append(e.edits, byteEdit{at, at, strings.Join(lines, ending) + ending})
}

// lineCount gives how many lines the file holds; a line ending at its end starts none.
func (e *Editor) lineCount() int {
	n := len(e.Source.LineStarts)
	if e.Source.Text == "" || strings.HasSuffix(e.Source.Text, "\n") {
		n--
	}
	return n
}

// endingOf gives the line ending of the line with a number as the bytes write it: CRLF, a CR
// alone or LF, and LF for a line that has none, or is not there.
// bondstone: REQ-EDT-001
func (e *Editor) endingOf(line int) string {
	if line < 1 || line >= len(e.Source.LineStarts) {
		return "\n"
	}
	next := e.Source.OrigOffset(e.Source.LineStarts[line])
	switch before := e.bytes[:next]; {
	case len(before) >= 2 && before[len(before)-2] == '\r' && before[len(before)-1] == '\n':
		return "\r\n"
	case len(before) >= 1 && before[len(before)-1] == '\r':
		return "\r"
	}
	return "\n"
}

// Bytes gives the bytes of the file with every edit.
// bondstone: REQ-EDT-001
func (e *Editor) Bytes() []byte {
	edits := slices.Clone(e.edits)
	// By place, an insertion before what is replaced at the same place.
	slices.SortStableFunc(edits, func(a, b byteEdit) int {
		if a.from != b.from {
			return a.from - b.from
		}
		return a.to - b.to
	})
	var out []byte
	done := 0
	for _, ed := range edits {
		if ed.from < done {
			panic("text: two edits of " + e.Source.Path + " overlap")
		}
		out = append(out, e.bytes[done:ed.from]...)
		out = append(out, ed.with...)
		done = ed.to
	}
	return append(out, e.bytes[done:]...)
}

// Changed tells whether any edit was taken.
func (e *Editor) Changed() bool { return len(e.edits) > 0 }
