package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

// Every diagnostic has a hint: the scripts of the configuration run again, and after each
// profile check, the command runs it again as JSON and records any diagnostic whose hint is
// empty.
func TestEveryDiagnosticHasAHint(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "testdata", "scripts", "req-cfg-*.txtar"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no scripts of the configuration: %v", err)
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
