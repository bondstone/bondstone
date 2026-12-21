package text

import (
	"errors"
	"sort"
	"unicode/utf8"
)

// ErrNotUTF8 is returned for bytes that are not valid UTF-8.
var ErrNotUTF8 = errors.New("the file is not UTF-8")

// Source is the text of one file as every reader sees it: UTF-8, without a byte-order mark,
// and with LF as its only line ending.
type Source struct {
	Path       string // relative to the root of the repository, with /
	Text       string // normalised: no byte-order mark, LF only
	HadBOM     bool
	LineStarts []int // offsets in Text at which each line starts; LineStarts[0] is 0

	// origOffsets maps offsets in Text back to the original bytes. Each entry says that
	// Text from norm on lies at orig on in the original bytes, until the next entry.
	origOffsets []shift
}

type shift struct{ norm, orig int }

// NewSource reads the bytes of the file at path.
func NewSource(path string, b []byte) (*Source, error) {
	s := &Source{Path: path}
	text, err := s.normalise(b)
	if err != nil {
		return nil, err
	}
	s.Text = text
	s.LineStarts = []int{0}
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			s.LineStarts = append(s.LineStarts, i+1)
		}
	}
	return s, nil
}

// normalise refuses bytes that are not UTF-8, drops a leading byte-order mark and turns
// CRLF and a lone CR into LF, remembering where each part came from.
// bondstone: REQ-CFG-002
func (s *Source) normalise(b []byte) (string, error) {
	if !utf8.Valid(b) {
		return "", ErrNotUTF8
	}
	start := 0
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		s.HadBOM = true
		start = 3
	}
	s.origOffsets = []shift{{0, start}}
	out := make([]byte, 0, len(b)-start)
	for i := start; i < len(b); i++ {
		c := b[i]
		if c != '\r' {
			out = append(out, c)
			continue
		}
		out = append(out, '\n')
		if i+1 < len(b) && b[i+1] == '\n' {
			i++
			s.origOffsets = append(s.origOffsets, shift{len(out), i + 1})
		}
	}
	return string(out), nil
}

// Pos gives the line and column of an offset in Text. Both count from 1, and the column
// counts characters, not bytes.
// bondstone: REQ-OUT-001
func (s *Source) Pos(offset int) (line, column int) {
	if offset < 0 {
		offset = 0
	}
	if offset > len(s.Text) {
		offset = len(s.Text)
	}
	i := sort.Search(len(s.LineStarts), func(i int) bool { return s.LineStarts[i] > offset }) - 1
	return i + 1, utf8.RuneCountInString(s.Text[s.LineStarts[i]:offset]) + 1
}

// Place gives the place of an offset in Text.
func (s *Source) Place(offset int) Place {
	line, column := s.Pos(offset)
	return Place{File: s.Path, Line: line, Column: column}
}

// Offset gives the offset in Text of a line and a column in characters, both from 1.
func (s *Source) Offset(line, column int) int {
	if line < 1 || line > len(s.LineStarts) {
		return len(s.Text)
	}
	off := s.LineStarts[line-1]
	for c := 1; c < column && off < len(s.Text) && s.Text[off] != '\n'; c++ {
		_, size := utf8.DecodeRuneInString(s.Text[off:])
		off += size
	}
	return off
}

// Line gives the text of a line, from 1, without its line ending.
func (s *Source) Line(line int) string {
	if line < 1 || line > len(s.LineStarts) {
		return ""
	}
	start := s.LineStarts[line-1]
	end := len(s.Text)
	if line < len(s.LineStarts) {
		end = s.LineStarts[line] - 1
	}
	return s.Text[start:end]
}

// OrigOffset maps an offset in Text back to the offset of the same byte in the original
// bytes, so that an edit can replace exactly the bytes it changes.
func (s *Source) OrigOffset(offset int) int {
	i := sort.Search(len(s.origOffsets), func(i int) bool { return s.origOffsets[i].norm > offset }) - 1
	if i < 0 {
		i = 0
	}
	sh := s.origOffsets[i]
	return sh.orig + offset - sh.norm
}
