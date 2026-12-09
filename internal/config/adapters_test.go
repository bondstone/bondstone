package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bondstone/bondstone/internal/repo"
)

// loadFiles writes files to a folder that is no git working tree, lists them as a repository
// and loads its configuration.
func loadFiles(t *testing.T, files map[string]string) (*Model, int) {
	t.Helper()
	dir := t.TempDir()
	r := &repo.Repo{Root: dir, Files: map[string]repo.Entry{}}
	for path, content := range files {
		abs := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		r.Files[path] = repo.Entry{Path: path, Tracked: true}
	}
	m, diags, env := Load(r, nil, nil)
	if env != nil {
		t.Fatalf("environment error: %s", env.Message)
	}
	errors := 0
	for _, d := range diags {
		t.Logf("%v: %s", d.Place, d.Message)
		errors++
	}
	return m, errors
}

const trackerProfile = "engine: ^1.0\ntarget: main\nadapters: [tracker@^1.0]\n"

const trackerManifest = `version: 1.0.0
engine: ^1.0
description: The adapter tracker.
tool: {name: tracker, tested: ["^2.0", ">=2.3, <3"]}
roles: {change: [story]}
types:
  story:
    description: A story.
    path: stories/{id}.md
    id: "ST-{n}"
    title: {key: name}
    status: {key: state}
    links: {key: refs}
    traits:
      lifecycle: {statuses: [open, done]}
      finished: [done]
  feature:
    description: A feature.
    path: "specs/{id}/spec.md"
    id: "{n:3}-{slug}"
    title: {heading: 1, pattern: "^Feature: (.+)$"}
    links: frontmatter
  note:
    description: A note.
    path: notes/{id}.md
`

func TestAdapterManifest(t *testing.T) {
	m, bad := loadFiles(t, map[string]string{
		".bondstone/profile.yaml":                  trackerProfile,
		".bondstone/adapters/tracker/adapter.yaml": trackerManifest,
	})
	if bad != 0 {
		t.Fatalf("%d problems, want none", bad)
	}
	c := m.Adapters["tracker"]
	if c == nil || c.Kind != AdapterKind || c.Name != "tracker" {
		t.Fatalf("adapter = %+v", c)
	}
	if c.Tool == nil || c.Tool.Name != "tracker" || len(c.Tool.Tested) != 2 ||
		c.Tool.Tested[0].Text != "^2.0" || c.Tool.Tested[1].Text != ">=2.3, <3" {
		t.Fatalf("tool = %+v", c.Tool)
	}
	if len(c.TypeOrder) != 3 || len(c.Links) != 0 || len(c.Rules) != 0 {
		t.Fatalf("types %v, links %d, rules %d", c.TypeOrder, len(c.Links), len(c.Rules))
	}
	for _, name := range c.TypeOrder {
		ty := c.Types[name]
		if !ty.Adapted() || ty.Kind != DocumentType || ty.Pack != c || len(ty.Fields) != 0 || len(ty.Sections) != 0 {
			t.Errorf("type %s = %+v", name, ty)
		}
	}
	story := c.Types["story"].Reading
	if story.TitleKey != "name" || story.StatusKey != "state" || story.LinksKey != "refs" || story.LinksInFront ||
		story.TitlePattern != nil || story.TitleLevel != 0 {
		t.Errorf("story reading = %+v", story)
	}
	feature := c.Types["feature"].Reading
	if feature.TitleKey != "" || feature.TitleLevel != 1 || feature.TitleText != "^Feature: (.+)$" ||
		feature.TitlePattern == nil || !feature.LinksInFront || feature.LinksKey != "" || feature.StatusKey != "" {
		t.Errorf("feature reading = %+v", feature)
	}
	if got := feature.TitlePattern.FindStringSubmatch("Feature: Snooze")[1]; got != "Snooze" {
		t.Errorf("title group = %q", got)
	}
	if note := c.Types["note"].Reading; *note != (Reading{}) {
		t.Errorf("note reading = %+v, want none", note)
	}
	if got := m.RoleHolders["change"]; len(got) != 1 || got[0] != c.Types["story"] {
		t.Errorf("role holders = %v", got)
	}
	if m.Counts.Adapters != 1 || m.Counts.Types != 3 {
		t.Errorf("counts = %+v", m.Counts)
	}
}

func TestPackTypeHasNoReading(t *testing.T) {
	m, bad := loadFiles(t, map[string]string{
		".bondstone/profile.yaml": "engine: ^1.0\ntarget: main\npacks: [adr@^1.0]\n",
		".bondstone/packs/adr/pack.yaml": `version: 1.0.0
engine: ^1.0
description: The pack adr.
types:
  adr:
    description: An adr.
    id: ADR-{n}
    path: docs/adr/{id}.md
`,
		".bondstone/packs/adr/templates/adr.md": "A body.\n",
	})
	if bad != 0 {
		t.Fatalf("%d problems, want none", bad)
	}
	if ty := m.Packs["adr"].Types["adr"]; ty.Adapted() || ty.Reading != nil {
		t.Errorf("a pack's type has a reading: %+v", ty.Reading)
	}
}
