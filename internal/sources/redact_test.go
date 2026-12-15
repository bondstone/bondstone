package sources

import "testing"

func TestRedact(t *testing.T) {
	src := New("https://sam:s3cr%40t@example.com/team.git", "v1", "")
	for in, want := range map[string]string{
		"fatal: unable to access 'https://sam:s3cr%40t@example.com/team.git/': no": "fatal: unable to access 'https://example.com/team.git/': no",
		"remote: user sam with s3cr@t refused":                                     "remote: user  with  refused",
		"sent sam%3As3cr%40t and s3cr%40t, then sam:s3cr%40t@host":                 "sent  and , then host",
		"nothing of it here, and samples stay":                                     "nothing of it here, and samples stay",
	} {
		if got := Redact(src, in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	github := New("git@github.com:team/x.git", "v1", "")
	got := Redact(github, "git@github.com: Permission denied (publickey).")
	if got != "github.com: Permission denied (publickey)." {
		t.Errorf("%q", got)
	}
	plain := New("https://example.com/team.git", "v1", "")
	if text := "fatal: sam"; Redact(plain, text) != text {
		t.Error("a URL without user info changes the text")
	}
}

func TestSaid(t *testing.T) {
	got := said(New("file:///x", "v1", ""), "fatal: '/x' does not appear to be a git repository\nfatal: Could not read from remote repository.\n\nPlease make sure you have the correct access rights\nand the repository exists.\n")
	want := "fatal: '/x' does not appear to be a git repository fatal: Could not read from remote repository"
	if got != want {
		t.Errorf("%q", got)
	}
}
