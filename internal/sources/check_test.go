package sources

import (
	"strings"
	"testing"
)

func TestCheckURL(t *testing.T) {
	for _, s := range []string{
		"https://example.com/team.git", "http://127.0.0.1:8080/team.git", "ssh://host/x.git", "git://host/x.git",
		"file:///tmp/team.git", "file:///C:/Users/Sam Smith/team.git", "sam@host:team.git", "host:dir/team",
		"ssh://[::1]/x.git", "ssh://[::1]:22/x.git",
	} {
		if _, problem := CheckURL(s); problem != "" {
			t.Errorf("%s: %s", s, problem)
		}
	}
	for _, s := range []string{
		"C:team", "../team", "/srv/team", "ext::sh -c touch% x", "fd::1", "-u", "ftp://host/x", "https://",
		"", "team", "host:", "https://host:pa/ss@example.com/x", "ssh://-oProxyCommand=x/y", "a\nb:c",
	} {
		if _, problem := CheckURL(s); problem == "" {
			t.Errorf("%q is taken", s)
		}
	}
	url, problem := CheckURL("https://sam:s3cret@example.com/team.git")
	if url != "https://example.com/team.git" || problem != "" {
		t.Errorf("%s %s", url, problem)
	}
	for _, s := range []string{"ftp://sam:s3cret@example.com/x", "https://sam:s3cret/x@example.com"} {
		if _, problem := CheckURL(s); strings.Contains(problem, "s3cret") || problem == "" {
			t.Errorf("%s: %q", s, problem)
		}
	}
}

func TestCheckRef(t *testing.T) {
	for _, ref := range []string{strings.Repeat("a", 40), strings.Repeat("1", 64), "v1", "main", "refs/heads/x", "release/1.0", "HEAD"} {
		if problem := CheckRef(ref); problem != "" {
			t.Errorf("%s: %s", ref, problem)
		}
	}
	for _, ref := range []string{
		"--upload-pack=x", "a..b", "x.lock", "x.lock/y", "@{", "a@{1}", "a b", "x~1", "x^", "x:y", "x?", "x*",
		"x[", `x\y`, "x/", "x.", "/x", "", "@", ".x", "a/.x", "a//b", "a\tb",
	} {
		if CheckRef(ref) == "" {
			t.Errorf("%q is taken", ref)
		}
	}
}

func TestCheckPath(t *testing.T) {
	for _, path := range []string{"bondstone", "bondstone/x", "a b/c", "a..b"} {
		if problem := CheckPath(path); problem != "" {
			t.Errorf("%s: %s", path, problem)
		}
	}
	for _, path := range []string{"../x", "./x", "x/..", "/x", "x/", `a\b`, "a//b", "-x", "", ".", "C:/x"} {
		if CheckPath(path) == "" {
			t.Errorf("%q is taken", path)
		}
	}
}
