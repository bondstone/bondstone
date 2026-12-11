package views

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
)

// Gen deletes every generated file that no view makes, then writes every view that is missing
// or stale, as its text with LF line endings and no byte-order mark, and leaves every other
// file as it is. It deletes first, so that a view whose file changed only in case is written
// where the old file stood, also where the file system ignores case.
// bondstone: REQ-VEW-011
func Gen(r *repo.Repo, m *config.Model, g *documents.Graph, tagged map[string]bool) (GenResult, *diag.EnvError) {
	var res GenResult
	made := Make(m, g, tagged)
	judged, env := Judge(r, made)
	if env != nil {
		return res, env
	}
	for _, o := range Orphans(r, made) {
		if err := os.Remove(abs(r, o.File)); err != nil {
			return res, cannotWrite(o.File, fmt.Sprintf("the file %s cannot be deleted: %v", o.File, err))
		}
		res.Changes = append(res.Changes, diag.GenChange{Action: "deleted", File: o.File, View: o.View})
		res.Counts.Deleted++
	}
	for _, j := range judged {
		switch j.State {
		case Current:
			res.Counts.Unchanged++
		case Missing, Stale:
			if err := write(abs(r, j.Made.File), j.Made.Text); err != nil {
				return res, cannotWrite(j.Made.File, fmt.Sprintf("the file %s of the view %s cannot be written: %v", j.Made.File, j.Made.Name, err))
			}
			res.Changes = append(res.Changes, diag.GenChange{Action: "written", File: j.Made.File, View: j.Made.Name})
			res.Counts.Written++
		case Ignored:
			res.Counts.Unwritten++
			res.Diags = append(res.Diags, notCurrent(j))
		case Blocked:
			res.Counts.Unwritten++
			res.Diags = append(res.Diags, blockedAt(j))
		}
	}
	byPath(res.Changes)
	return res, nil
}

// write writes a file as it is given, whatever git's settings say, making the folders it needs.
func write(file, content string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(content), 0o644)
}

func cannotWrite(file, message string) *diag.EnvError {
	return &diag.EnvError{Message: message, Hint: fmt.Sprintf("Make sure that the folder of %s can be written, and run bondstone gen again.", file)}
}

// byPath orders the changes by their paths, compared without case so that a file that changed
// only in case stands together, a deletion before a writing, then by bytes.
// bondstone: REQ-VEW-011
func byPath(changes []diag.GenChange) {
	sort.Slice(changes, func(i, j int) bool {
		a, b := changes[i], changes[j]
		if x, y := strings.ToLower(a.File), strings.ToLower(b.File); x != y {
			return x < y
		}
		if a.Action != b.Action {
			return a.Action == "deleted"
		}
		return a.File < b.File
	})
}
