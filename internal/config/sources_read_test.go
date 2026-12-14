package config_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/testrepo"
)

// load reads the configuration of a repository that holds the files.
func load(t *testing.T, files map[string]string) (*config.Model, []diag.Diagnostic) {
	t.Helper()
	r, env := repo.Open(testrepo.New(t, files))
	if env != nil {
		t.Fatal(env)
	}
	m, diags, env := config.Load(r, &library.Library{}, nil)
	if env != nil {
		t.Fatal(env)
	}
	return m, diags
}

// said writes each diagnostic as its place and message.
func said(diags []diag.Diagnostic) []string {
	var out []string
	for _, d := range diags {
		out = append(out, fmt.Sprintf("%s:%d:%d: %s", d.Place.File, d.Place.Line, d.Place.Column, d.Message))
	}
	return out
}

func TestReadSources(t *testing.T) {
	const preset = "version: 1.0.0\nengine: ^1.0\ndescription: Local.\nsources:\n  - {git: \"https://sam:s3cret@example.com/x.git\", ref: v1, path: a/b}\n"
	for _, text := range []string{preset, "\xEF\xBB\xBF" + strings.ReplaceAll(preset, "\n", "\r\n")} {
		m, diags := load(t, map[string]string{
			".bondstone/profile.yaml":              "engine: ^1.0\ntarget: main\nextends: [local@^1.0]\n",
			".bondstone/presets/local/preset.yaml": text,
		})
		if len(diags) != 0 || len(m.Presets) != 1 || len(m.Presets[0].Sources) != 1 || len(m.Sources) != 1 {
			t.Fatalf("%v", said(diags))
		}
		e := m.Presets[0].Sources[0]
		got := fmt.Sprintln(e.URL, e.Ref, e.Path, e.Place.Line, e.Place.Column, e.GitPlace.Column, e.RefPlace.Column, e.PathPlace.Column)
		if want := "https://example.com/x.git v1 a/b 5 5 11 56 66\n"; got != want {
			t.Errorf("%q, want %q", got, want)
		}
		if m.Sources[0].State != config.SourceNotPinned {
			t.Errorf("state %v", m.Sources[0].State)
		}
	}
}

func TestSourcesThatDoNotFit(t *testing.T) {
	_, diags := load(t, map[string]string{".bondstone/profile.yaml": `engine: ^1.0
target: main
sources:
  - {ref: v1}
  - {git: -x, ref: v1}
  - {git: "https://sam@example.com/x.git", ref: v1}
  - {git: "https://example.com/x.git", ref: v1}
  - {git: "https://example.com/x.git", ref: v1, path: a, tag: v1}
`})
	got := strings.Join(said(diags), "\n")
	for _, want := range []string{
		":4:5: the source has no git;",
		":5:11: git starts with -, which git could read as an option",
		`:7:5: the source https://example.com/x.git@v1 is listed again in the profile`,
		`:8:58: unknown key "tag"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "sam") && strings.Contains(got, "sam@") {
		t.Errorf("the user info is shown:\n%s", got)
	}
}

func TestReadSourcePins(t *testing.T) {
	const commit = "0123456789012345678901234567890123456789"
	m, diags := load(t, map[string]string{
		".bondstone/profile.yaml": "engine: ^1.0\ntarget: main\n",
		".bondstone/pins.yaml":    "sources:\n  - git: https://example.com/x.git\n    ref: v1\n    path: a\n    commit: " + commit + "\n",
	})
	if len(diags) != 0 || len(m.SourcePins) != 1 || !m.PinsRead {
		t.Fatalf("%v %+v", said(diags), m.SourcePins)
	}
	p := m.SourcePins[0]
	if p.Name() != "https://example.com/x.git@v1:a" || p.Commit != commit || p.Place.Line != 2 || p.Place.Column != 3 {
		t.Errorf("%+v", p)
	}
	m, diags = load(t, map[string]string{
		".bondstone/profile.yaml": "engine: ^1.0\ntarget: main\n",
		".bondstone/pins.yaml": `sources:
  - git: https://sam:s3cret@example.com/x.git
    ref: v1
    commit: ` + commit + `
  - git: https://example.com/y.git
    ref: v1
    commit: ` + commit + `
  - git: https://example.com/y.git
    ref: v1
    commit: ` + commit + `
pins:
  - kind: pack
    name: a
    version: 1.0.0
    source: library
    path: a
    fingerprint: sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
  - kind: pack
    name: b
    version: 1.0.0
    source: git
    git: https://example.com/z.git
    ref: v1
    fingerprint: sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
`,
	})
	got := strings.Join(said(diags), "\n")
	for _, want := range []string{
		":2:10: pins hold no user name or password in a URL",
		":8:3: the file of pins holds the source https://example.com/y.git@v1 twice",
		`unknown key "path" in entry 1 of pins`,
		":18:3: the pack b is pinned from https://example.com/z.git@v1, which no entry of sources pins",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if len(diags) != 4 || strings.Contains(got, "s3cret") || m.PinsRead {
		t.Errorf("%d diagnostics\n%s", len(diags), got)
	}
}
