package sources

import (
	"strings"
	"testing"
)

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

// A command that may reach a URL can ask for no credential.
func TestReachingEnvironment(t *testing.T) {
	t.Setenv("GIT_DIR", "/elsewhere")
	t.Setenv("SSH_ASKPASS", "/ask")
	t.Setenv("GIT_ASKPASS", "/ask")
	cmd := reaching("/bare", "ls-remote", "x")
	env := map[string]string{}
	for _, v := range cmd.Env {
		name, value, _ := strings.Cut(v, "=")
		if _, twice := env[name]; twice {
			t.Errorf("%s is set twice", name)
		}
		env[name] = value
	}
	for name, want := range map[string]string{
		"GIT_TERMINAL_PROMPT": "0", "GIT_ASKPASS": "", "SSH_ASKPASS_REQUIRE": "never",
		"GIT_ALLOW_PROTOCOL": "https:http:ssh:git:file", "LC_ALL": "C",
	} {
		if got, ok := env[name]; !ok || got != want {
			t.Errorf("%s is %q, %v, want %q", name, got, ok, want)
		}
	}
	for _, name := range []string{"SSH_ASKPASS", "GIT_DIR"} {
		if _, ok := env[name]; ok {
			t.Errorf("%s is set", name)
		}
	}
	if cmd.Stdin != nil {
		t.Error("standard input is not empty")
	}
}
