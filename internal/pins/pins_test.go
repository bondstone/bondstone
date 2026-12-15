package pins_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/semver"
)

var (
	one = semver.MustParseVersion("1.0.0")
	two = semver.MustParseVersion("1.1.0")
)

func all(string, string) bool { return true }

func TestEncode(t *testing.T) {
	ps := []pins.Pin{
		{Kind: "preset", Name: "team", Version: one, Source: pins.Git, URL: "file:///t/team.git", Ref: "v1", Path: "bondstone", Fingerprint: "sha256:b"},
		{Kind: "pack", Name: "adr", Version: one, Source: pins.Library, Fingerprint: "sha256:a"},
	}
	srcs := []pins.SourcePin{
		{URL: "https://example.com/x y.git", Ref: "null", Commit: "c2"},
		{URL: "file:///t/team.git", Ref: "v1", Path: "bondstone", Commit: "c1"},
	}
	want := pins.Header + `
pins:
  - kind: pack
    name: adr
    version: 1.0.0
    source: library
    fingerprint: sha256:a
  - kind: preset
    name: team
    version: 1.0.0
    source: git
    git: file:///t/team.git
    ref: v1
    path: bondstone
    fingerprint: sha256:b
sources:
  - git: file:///t/team.git
    ref: v1
    path: bondstone
    commit: c1
  - git: "https://example.com/x y.git"
    ref: "null"
    commit: c2
`
	if got := string(pins.Encode(ps, srcs, nil)); got != want {
		t.Errorf("%s", got)
	}
	crlf := "\xEF\xBB\xBF" + strings.ReplaceAll(want, "\n", "\r\n")
	if got := string(pins.Encode(ps, srcs, []byte("\xEF\xBB\xBFx\r\n"))); got != crlf {
		t.Errorf("%q", got)
	}
	if got := string(pins.Encode(nil, srcs[1:], nil)); strings.Contains(got, "pins:") || !strings.Contains(got, "sources:") {
		t.Errorf("%s", got)
	}
	if pins.Encode(nil, nil, []byte("x\n")) != nil {
		t.Error("nothing pinned gives a file")
	}
}

func TestPlanMovesAPlace(t *testing.T) {
	old := pins.Pin{Kind: "pack", Name: "adr", Version: one, Source: pins.Library, Fingerprint: "a"}
	now := pins.Pin{Kind: "pack", Name: "adr", Version: one, Source: pins.Git, URL: "file:///t", Ref: "main", Fingerprint: "a"}
	changes, unchanged, next := pins.Plan([]pins.Pin{old}, []pins.Pin{now}, all)
	if len(changes) != 1 || changes[0].Action != "moved" || changes[0].ContentOnly || changes[0].MovedFrom == nil ||
		*changes[0].MovedFrom != "library" || changes[0].Ref != "main" || unchanged != 0 || len(next) != 1 {
		t.Errorf("%+v %d %v", changes, unchanged, next)
	}
	back, _, _ := pins.Plan([]pins.Pin{now}, []pins.Pin{old}, all)
	if len(back) != 1 || *back[0].MovedFrom != "file:///t@main" {
		t.Errorf("%+v", back)
	}
	newer := now
	newer.Version = two
	untouched, unchanged, next := pins.Plan([]pins.Pin{now}, []pins.Pin{newer}, func(string, string) bool { return false })
	if len(untouched) != 0 || unchanged != 1 || next[0].Version != one {
		t.Errorf("%+v %d %v", untouched, unchanged, next)
	}
}

func TestPlanSources(t *testing.T) {
	current := []pins.SourcePin{{URL: "b", Ref: "v1", Commit: "1"}, {URL: "c", Ref: "v1", Commit: "1"}, {URL: "d", Ref: "v1", Commit: "1"}}
	wanted := []pins.SourcePin{{URL: "c", Ref: "v1", Commit: "2"}, {URL: "d", Ref: "v1", Commit: "1"}, {URL: "a", Ref: "v1", Commit: "3"}}
	always := func(string) bool { return true }
	changes, unchanged, next := pins.PlanSources(current, wanted, nil, always)
	var got []string
	for _, c := range changes {
		got = append(got, c.Action+" "+c.Name()+" "+c.Previous+">"+c.Commit)
	}
	want := []string{"pinned a@v1 >3", "unpinned b@v1 >", "moved c@v1 1>2"}
	if !slices.Equal(got, want) || unchanged != 1 || len(next) != 3 {
		t.Errorf("%v %d %v", got, unchanged, next)
	}
	// A source that a component is still pinned from keeps its pin.
	held := []pins.Pin{{Kind: "pack", Name: "x", Source: pins.Git, URL: "b", Ref: "v1"}}
	changes, _, next = pins.PlanSources(current, wanted, held, always)
	if len(changes) != 2 || len(next) != 4 {
		t.Errorf("%v %v", changes, next)
	}
	// Only the sources that may move do.
	changes, unchanged, next = pins.PlanSources(current, wanted, nil, func(id string) bool { return false })
	if len(changes) != 0 || unchanged != 3 || len(next) != 3 {
		t.Errorf("%v %d %v", changes, unchanged, next)
	}
}
