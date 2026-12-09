package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

// Every diagnostic has a hint: the scripts of the configuration, of the documents and of the
// components and of the code tags run again, and after each check, profile check, update or packs, the command runs
// it again as JSON and records any diagnostic whose hint is empty.
func TestEveryDiagnosticHasAHint(t *testing.T) {
	var files []string
	for _, pattern := range []string{"req-cfg-*.txtar", "req-doc-*.txtar", "req-cmp-*.txtar", "req-tag-*.txtar"} {
		found, err := filepath.Glob(filepath.Join("..", "..", "testdata", "scripts", pattern))
		if err != nil || len(found) == 0 {
			t.Fatalf("no scripts %s: %v", pattern, err)
		}
		files = append(files, found...)
	}
	p := scriptParams("")
	p.Files = files
	setupScript := p.Setup
	p.Setup = func(env *testscript.Env) error {
		if err := setupScript(env); err != nil {
			return err
		}
		hints := filepath.Join(env.WorkDir, ".home", "hints")
		env.Setenv(hintsFileEnv, hints)
		env.Defer(func() {
			if b, err := os.ReadFile(hints); err == nil && len(b) > 0 {
				env.T().Fatal("diagnostics without a hint:\n" + string(b))
			}
		})
		return nil
	}
	testscript.Run(t, p)
}
