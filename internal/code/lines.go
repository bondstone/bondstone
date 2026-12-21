package code

import "bytes"

// splitLines reads the bytes of a file as lines. A UTF-8 byte-order mark at the start is
// dropped. A line ends at each LF, and a CR directly before that LF is dropped with it; a CR
// anywhere else stays in the line. The last line counts when it has no LF, and a file that
// ends in LF has no empty line after it. No byte is decoded.
// bondstone: REQ-TAG-003
func splitLines(b []byte) []Line {
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
	var lines []Line
	for len(b) > 0 {
		var raw []byte
		if i := bytes.IndexByte(b, '\n'); i >= 0 {
			raw, b = b[:i], b[i+1:]
			raw = bytes.TrimSuffix(raw, []byte{'\r'})
		} else {
			raw, b = b, nil
		}
		lines = append(lines, newLine(string(raw)))
	}
	return lines
}

// newLine gives a line its indentation, the number of spaces and tabs before its first other
// byte, each counting one, and whether it holds nothing else.
func newLine(s string) Line {
	n := 0
	for n < len(s) && (s[n] == ' ' || s[n] == '\t') {
		n++
	}
	return Line{Text: s, Indent: n, Blank: n == len(s)}
}
