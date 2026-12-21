package sources

import (
	"strings"
	"testing"
)

func TestURLWithoutUserInfo(t *testing.T) {
	for url, want := range map[string]string{
		"https://sam:s3cret@example.com/team.git": "https://example.com/team.git",
		"https://sam@example.com/team.git":        "https://example.com/team.git",
		"https://example.com/team.git":            "https://example.com/team.git",
		"https://sam:p@ss@example.com/team.git":   "https://example.com/team.git",
		"https://example.com/a@b.git":             "https://example.com/a@b.git",
		"ssh://sam@host/x.git":                    "ssh://host/x.git",
		"sam@host:team.git":                       "host:team.git",
		"host:dir/a@b":                            "host:dir/a@b",
		"file:///tmp/team.git":                    "file:///tmp/team.git",
	} {
		if got := New(url, "v1", "").URL; got != want {
			t.Errorf("%s: %s, want %s", url, got, want)
		}
	}
}

func TestIdentityAndNames(t *testing.T) {
	a := New("https://sam:s3cret@example.com/team.git", "v1", "")
	b := New("https://example.com/team.git", "v1", "")
	if a.ID() != b.ID() {
		t.Error("two URLs that differ only by user info give two IDs")
	}
	sub := New(b.Git, "v1", "bondstone")
	if b.ID() == sub.ID() || b.ID() == New(b.Git, "v2", "").ID() {
		t.Error("another ref or path gives the same ID")
	}
	for got, want := range map[string]string{
		a.Name():     "https://example.com/team.git@v1",
		sub.Name():   "https://example.com/team.git@v1:bondstone",
		a.Prefix():   "<https://example.com/team.git@v1>/",
		sub.Prefix(): "<https://example.com/team.git@v1>/bondstone/",
	} {
		if got != want {
			t.Errorf("%s, want %s", got, want)
		}
	}
}

func TestIsCommit(t *testing.T) {
	for ref, want := range map[string]bool{
		strings.Repeat("a", 40): true,
		strings.Repeat("0", 64): true,
		strings.Repeat("a", 39): false,
		strings.Repeat("A", 40): false,
		strings.Repeat("g", 40): false,
		"v1":                    false,
	} {
		if IsCommit(ref) != want {
			t.Errorf("IsCommit(%q) is not %v", ref, want)
		}
	}
}
