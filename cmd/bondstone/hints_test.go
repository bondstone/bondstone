package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

// Every diagnostic has a hint: the scripts of the configuration, of the documents, of the
// components, of the code tags, of the rules, of the fixtures, of history, of the exemptions, of
// the views and of the acceptance scenarios run again, and after each check, gen, profile check, update, packs, rules, explain or pack
// test, the command runs again as JSON, with --base or --base=<rev> as the script gave it, and
// records any diagnostic whose hint is empty, those of a fixture that it does not expect
// included.
func TestEveryDiagnosticHasAHint(t *testing.T) {
	var files []string
	for _, pattern := range []string{"req-cfg-*.txtar", "req-doc-*.txtar", "req-cmp-*.txtar", "req-tag-*.txtar",
		"req-rul-*.txtar", "req-fxt-*.txtar", "req-his-*.txtar", "req-exm-*.txtar", "req-vew-*.txtar", "acceptance-*.txtar"} {
		found, err := filepath.Glob(filepath.Join("..", "..", "testdata", "scripts", pattern))
		if err != nil || (len(found) == 0 && !strings.HasPrefix(pattern, "acceptance-")) {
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
