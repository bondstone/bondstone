package text

import (
	"errors"
	"testing"
)

func TestLineStartsAndPos(t *testing.T) {
	s, err := NewSource("f.yaml", []byte("ab\ncdé\n\nxyz"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := s.LineStarts, []int{0, 3, 8, 9}; !equalInts(got, want) {
		t.Fatalf("LineStarts = %v, want %v", got, want)
	}
	for _, c := range []struct{ offset, line, column int }{
		{0, 1, 1}, {1, 1, 2}, {2, 1, 3},
		{3, 2, 1}, {5, 2, 3}, // é starts at byte 5
		{7, 2, 4}, // after é, which is two bytes but one character
		{8, 3, 1}, {9, 4, 1}, {12, 4, 4},
	} {
		line, column := s.Pos(c.offset)
		if line != c.line || column != c.column {
			t.Errorf("Pos(%d) = %d:%d, want %d:%d", c.offset, line, column, c.line, c.column)
		}
	}
}

func TestColumnsCountCharacters(t *testing.T) {
	s, _ := NewSource("f", []byte("Zählt: véry\n"))
	off := len("Zählt: vé")
	if _, column := s.Pos(off); column != 10 {
		t.Errorf("column of r = %d, want 10", column)
	}
	if got := s.Offset(1, 10); got != off {
		t.Errorf("Offset(1, 10) = %d, want %d", got, off)
	}
}

func TestByteOrderMark(t *testing.T) {
	s, err := NewSource("f", []byte("\xEF\xBB\xBFkey: value\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !s.HadBOM || s.Text != "key: value\n" {
		t.Fatalf("HadBOM %v, Text %q", s.HadBOM, s.Text)
	}
	if line, column := s.Pos(0); line != 1 || column != 1 {
		t.Errorf("the byte-order mark counts as a column: %d:%d", line, column)
	}
	if got := s.OrigOffset(0); got != 3 {
		t.Errorf("OrigOffset(0) = %d, want 3", got)
	}
}

func TestLineEndings(t *testing.T) {
	for name, in := range map[string]string{
		"LF":    "a: 1\nb: >-\n  x\n  y\n",
		"CRLF":  "a: 1\r\nb: >-\r\n  x\r\n  y\r\n",
		"CR":    "a: 1\rb: >-\r  x\r  y\r",
		"mixed": "a: 1\nb: >-\r\n  x\n  y\r\n",
	} {
		s, err := NewSource("f", []byte(in))
		if err != nil {
			t.Fatal(err)
		}
		if want := "a: 1\nb: >-\n  x\n  y\n"; s.Text != want {
			t.Errorf("%s: Text = %q, want %q", name, s.Text, want)
		}
	}
}

func TestOrigOffset(t *testing.T) {
	orig := "\xEF\xBB\xBFab\r\ncd\re\r\nf"
	s, err := NewSource("f", []byte(orig))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(s.Text); i++ {
		o := s.OrigOffset(i)
		want := s.Text[i]
		got := orig[o]
		if want == '\n' {
			if got != '\r' && got != '\n' {
				t.Errorf("OrigOffset(%d) = %d holds %q, want a line ending", i, o, got)
			}
			continue
		}
		if got != want {
			t.Errorf("OrigOffset(%d) = %d holds %q, want %q", i, o, got, want)
		}
	}
}

func TestNotUTF8(t *testing.T) {
	for name, in := range map[string][]byte{
		"Latin-1":           []byte("description: caf\xE9\n"),
		"UTF-16LE with BOM": {0xFF, 0xFE, 'a', 0, ':', 0, ' ', 0, '1', 0, '\n', 0, 0x00, 0xD8},
		"lone continuation": {'a', 0x80},
	} {
		if _, err := NewSource("f", in); !errors.Is(err, ErrNotUTF8) {
			t.Errorf("%s: err = %v, want ErrNotUTF8", name, err)
		}
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
