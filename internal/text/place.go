// Package text turns the bytes of a file into text that every reader sees alike, and says
// where a place in it is.
package text

// Place is where something is in a file of the repository. Lines and columns count from 1;
// Line is 0 for a place that has no line, such as a whole file.
type Place struct {
	File   string // relative to the root of the repository, with / between folders
	Line   int
	Column int
}

// FileOnly is the place of a whole file.
func FileOnly(file string) Place { return Place{File: file} }

// HasLine tells whether the place names a line.
func (p Place) HasLine() bool { return p.Line > 0 }
