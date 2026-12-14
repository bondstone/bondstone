package athand

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/views"
)

// input writes a repository into a temporary folder, reads it as context does, and gives what
// a listing of the paths is made of.
func input(t *testing.T, files map[string]string, paths ...string) Input {
	t.Helper()
	dir := t.TempDir()
	for path, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	r, env := repo.Open(dir)
	if env != nil {
		t.Fatal(env)
	}
	m, diags, env := config.Load(r, &library.Library{}, nil)
	if env != nil {
		t.Fatal(env)
	}
	if len(diags) > 0 {
		t.Fatalf("the configuration: %v", diags)
	}
	_, _, g := documents.Check(r, m)
	_, tagged := code.Check(r, m, g)
	slices.Sort(paths)
	return Input{Repo: r, Model: m, Graph: g, Made: views.Make(m, g, tagged), Paths: paths}
}

// the pack of the tests: plans that hold tasks, with a link between tasks and between plans.
const testPack = `version: 1.0.0
engine: ^1.0
description: Plans and their tasks.
types:
  plan:
    description: A plan.
    id: PLAN-{n:3}
    path: docs/{id}.md
    fields:
      code: { required: false, description: A code. }
    traits:
      lifecycle:
        statuses: [draft, done]
  task:
    description: A task.
    item-of: plan
    section: Tasks
    heading: "### {id}: {title}"
    id: T-{n:3}
    traits:
      lifecycle:
        statuses: [open, shut]
        default: open
      code-traceable:
        needs-code: [shut]
links:
  needs:
    description: What it needs.
    from: plan
    to: plan
    inverse: needed-by
views:
  plans:
    file: docs/README.md
    title: Plans
    layout: table
    select: { type: plan }
    columns: [id, title]
`

func plan(n, extra string, tasks ...string) string {
	s := "---\nid: PLAN-" + n + "\ntype: plan\ntitle: Plan " + n + "\nstatus: draft\n" + extra + "---\n\n## Tasks\n\n"
	for _, id := range tasks {
		s += "### " + id + ": Task " + id + "\n\nDo it.\n\n"
	}
	return strings.TrimSuffix(s, "\n")
}

func base(extra map[string]string) map[string]string {
	files := map[string]string{
		".bondstone/profile.yaml":                  "engine: ^1.0\ntarget: main\npacks: [plans@^1.0]\ncode:\n  include: [\"src/**\"]\n  exclude: [\"src/gen/**\"]\n",
		".bondstone/packs/plans/pack.yaml":         testPack,
		"docs/PLAN-001.md":                         plan("001", "", "T-001", "T-002"),
		".bondstone/packs/plans/templates/plan.md": "## Tasks\n",
	}
	for path, content := range extra {
		files[path] = content
	}
	return files
}

func TestFilesWithoutABase(t *testing.T) {
	in := input(t, base(map[string]string{
		".gitignore":                        "ignored/\n*.tmp\n",
		"src/a.py":                          "# bondstone: T-002, T-001\ndef a():\n    pass\n",
		"ignored/x.py":                      "# bondstone: T-001\ndef x():\n    pass\n",
		"src/other/.bondstone/profile.yaml": "engine: ^1.0\n",
		"notes.md":                          "Notes.\n",
	}),
		"docs/PLAN-001.md", "docs/README.md", "ignored/x.py", "notes.md", "src/a.py",
		"src/new.py", "src/gen/new.py", "src/new.tmp", "src/other/new.py", "doc.py")
	files, env := Files(in)
	if env != nil {
		t.Fatal(env)
	}
	want := []File{
		{Path: "doc.py", Change: "added"},
		{Path: "docs/PLAN-001.md", Change: "modified", Document: "PLAN-001"},
		{Path: "docs/README.md", Change: "added", View: "plans/plans"},
		{Path: "ignored/x.py", Change: "modified"},
		{Path: "notes.md", Change: "modified"},
		{Path: "src/a.py", Change: "modified", Code: true, Tags: []Tag{{Line: 1, IDs: []string{"T-002", "T-001"}}}},
		{Path: "src/gen/new.py", Change: "added"},
		{Path: "src/new.py", Change: "added", Code: true},
		{Path: "src/new.tmp", Change: "added"},
		{Path: "src/other/new.py", Change: "added"},
	}
	if !reflect.DeepEqual(files, want) {
		t.Errorf("files:\n%+v\nwant\n%+v", files, want)
	}
}

// The tags of a code file are the same whatever its line endings, byte-order mark and the
// encoding of a comment.
func TestTagsOfAnyLineEndingAndEncoding(t *testing.T) {
	lf := "# Caf\xe9\n# bondstone: T-001\ndef a():\n    pass\n"
	in := input(t, base(map[string]string{
		"src/lf.py":   lf,
		"src/crlf.py": "\xef\xbb\xbf" + strings.ReplaceAll(lf, "\n", "\r\n"),
	}), "src/crlf.py", "src/lf.py")
	files, env := Files(in)
	if env != nil {
		t.Fatal(env)
	}
	want := []Tag{{Line: 2, IDs: []string{"T-001"}}}
	for _, f := range files {
		if !reflect.DeepEqual(f.Tags, want) {
			t.Errorf("%s: tags %+v, want %+v", f.Path, f.Tags, want)
		}
	}
}
