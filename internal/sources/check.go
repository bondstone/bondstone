package sources

import (
	"fmt"
	"strings"
	"unicode"
)

// schemes are those a source's URL may have: none that runs a command, and none that reads a
// path that depends on where the repository lies.
var schemes = map[string]bool{"https": true, "http": true, "ssh": true, "git": true, "file": true}

// CheckURL gives a source's URL without user info, and why it is no URL of a source, or "".
// The problem never holds the user info. It runs no git command.
// bondstone: REQ-CMP-014
func CheckURL(s string) (url, problem string) {
	url = withoutUserInfo(s)
	if strings.HasPrefix(s, "-") {
		return url, Option("git")
	}
	if !urlFits(s) {
		return url, fmt.Sprintf("%s is no URL of a git source; expected https, http, ssh, git or file, or <host>:<path>", shown(anyUserInfoRemoved(s)))
	}
	return url, ""
}

// bondstone: REQ-CMP-014
func urlFits(s string) bool {
	if s == "" || strings.ContainsFunc(s, unicode.IsControl) {
		return false
	}
	if scheme, rest, ok := strings.Cut(s, "://"); ok {
		if !schemes[scheme] || rest == "" {
			return false
		}
		if scheme == "file" {
			return true
		}
		authority, _, _ := strings.Cut(rest, "/")
		if at := strings.LastIndexByte(authority, '@'); at >= 0 {
			authority = authority[at+1:]
		}
		host, port := authority, ""
		// An IPv6 address lies in brackets, and its colons are no port.
		if i := strings.LastIndexByte(authority, ':'); i >= 0 && !strings.HasSuffix(authority, "]") {
			host, port = authority[:i], authority[i+1:]
		}
		// A port that is no number is what is left of a password with a / that is not encoded.
		return host != "" && !strings.HasPrefix(host, "-") && strings.Trim(port, "0123456789") == ""
	}
	// [<user>@]<host>:<path>, which git reads as ssh. A host of one character is a drive letter,
	// and <transport>::<address> runs a remote helper.
	before, path, ok := strings.Cut(s, ":")
	if !ok || strings.ContainsAny(before, `/\`) || path == "" || strings.HasPrefix(path, ":") {
		return false
	}
	host := before[strings.LastIndexByte(before, '@')+1:]
	return len([]rune(host)) > 1 && !strings.HasPrefix(host, "-") && !strings.ContainsFunc(host, unicode.IsSpace)
}

// Option says that a value of a source would be read by git as an option.
// bondstone: REQ-CMP-014
func Option(key string) string {
	return key + " starts with -, which git could read as an option"
}

// CheckRef says why a ref is neither the full id of a commit nor a name that git allows for a
// tag or a branch, refs/ included, or "".
// bondstone: REQ-CMP-014
func CheckRef(ref string) string {
	if strings.HasPrefix(ref, "-") {
		return Option("ref")
	}
	if IsCommit(ref) || nameFits(ref) {
		return ""
	}
	return fmt.Sprintf("%s is no tag, branch or commit; expected the full id of a commit or a name that git allows", shown(ref))
}

// nameFits tells whether git check-ref-format --allow-onelevel takes a name.
// bondstone: REQ-CMP-014
func nameFits(name string) bool {
	if name == "" || name == "@" || strings.HasSuffix(name, ".") || strings.Contains(name, "..") || strings.Contains(name, "@{") {
		return false
	}
	if strings.ContainsFunc(name, func(r rune) bool { return r <= ' ' || r == 0x7f || strings.ContainsRune(`~^:?*[\`, r) }) {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") {
			return false
		}
	}
	return true
}

// CheckPath says why a path is no folder of a source, relative with / between folders and no
// part . or .., or "".
// bondstone: REQ-CMP-014
func CheckPath(path string) string {
	if strings.HasPrefix(path, "-") {
		return Option("path")
	}
	fits := path != "" && !strings.ContainsRune(path, '\\') && !strings.ContainsFunc(path, unicode.IsControl) &&
		!(len(path) > 1 && path[1] == ':' && unicode.IsLetter(rune(path[0])))
	for _, part := range strings.Split(path, "/") {
		fits = fits && part != "" && part != "." && part != ".."
	}
	if fits {
		return ""
	}
	return fmt.Sprintf("%s is no folder of the source; expected a relative path with / and no . or ..", shown(path))
}

// shown writes a value in a message: as it is, or quoted when it would not stay on its line.
func shown(value string) string {
	if value == "" || strings.ContainsFunc(value, unicode.IsControl) {
		return fmt.Sprintf("%q", value)
	}
	return value
}

// anyUserInfoRemoved removes from a value that is no URL of a source whatever could be user
// info in it: everything up to the last @, after the scheme.
// bondstone: REQ-CMP-017
func anyUserInfoRemoved(s string) string {
	at := strings.LastIndexByte(s, '@')
	if at < 0 {
		return s
	}
	if scheme, _, ok := strings.Cut(s, "://"); ok {
		return scheme + "://" + s[at+1:]
	}
	return s[at+1:]
}
