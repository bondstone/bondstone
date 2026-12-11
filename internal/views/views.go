// Package views makes the views that the configuration declares, tables, trees and matrices of
// the nodes as Markdown, tells how the file of each stands, and writes them.
package views

import (
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
)

// Made is a view in use with the text it makes of the repository.
type Made struct {
	View *config.View
	Name string // qualified, as component/view or profile/view
	File string // as the view writes it
	Text string // the whole text, LF only, ending in one LF
}

// State says how the file of a view stands.
type State int

const (
	Current State = iota
	Stale
	Missing
	Ignored // missing, and the repository's .gitignore files ignore its file
	Blocked // what stands at the file is not bondstone's to write over
)

// Why says what stands at the file of a blocked view.
type Why int

const (
	NotGenerated Why = iota + 1
	Symlink
	Folder
	OtherRepo
	SymlinkAbove // a folder above the file is a symbolic link
	FileAbove    // a folder above the file is a file that gen does not delete
)

// Judged is a view and how its file stands.
type Judged struct {
	Made  Made
	State State
	Why   Why    // for Blocked
	Other string // for OtherRepo, SymlinkAbove and FileAbove: the folder of the other repository, the link or the file
}

// Orphan is a generated file that no view in use writes.
type Orphan struct {
	File string
	View string // the view that its first line names
}

// GenResult is what generating did, and what it reports before the gate.
type GenResult struct {
	Changes []diag.GenChange
	Counts  diag.ViewCounts
	Diags   []diag.Diagnostic
}
