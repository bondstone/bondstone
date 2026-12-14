package sources

import "testing"

func TestChoose(t *testing.T) {
	listed := []string{"HEAD", "refs/heads/v1", "refs/tags/v1", "refs/heads/main", "refs/remotes/origin/HEAD"}
	for ref, want := range map[string]string{
		"v1":            "refs/tags/v1",
		"refs/heads/v1": "refs/heads/v1",
		"heads/v1":      "refs/heads/v1",
		"main":          "refs/heads/main",
		"origin":        "refs/remotes/origin/HEAD",
		"HEAD":          "HEAD",
		"v9":            "",
	} {
		if got := choose(listed, ref); got != want {
			t.Errorf("%s: %q, want %q", ref, got, want)
		}
	}
}
