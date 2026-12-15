package sources

import (
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Redact removes from a text of git the user info that the URL of a source carries: the URL as
// written is replaced by the URL without it, and then each occurrence left of the user info, of
// the user name and of the password is removed, also as a URL encodes it.
// bondstone: REQ-CMP-017
func Redact(src Source, text string) string {
	info := userInfo(src.Git)
	if info == "" {
		return text
	}
	text = strings.ReplaceAll(text, src.Git, src.URL)
	user, password, _ := strings.Cut(info, ":")
	for _, v := range variants(info) {
		text = strings.ReplaceAll(text, v+"@", "")
		// Without a password the user info is the user name, which is removed as a word.
		if password != "" {
			text = strings.ReplaceAll(text, v, "")
		}
	}
	for _, v := range variants(password) {
		text = strings.ReplaceAll(text, v, "")
	}
	// A user name such as git is a part of many words, such as github, which it leaves whole.
	for _, v := range variants(user) {
		text = removeWord(text, v)
	}
	return text
}

// userInfo gives the user info of a URL as written, or "".
func userInfo(git string) string {
	rest := git
	if _, after, ok := strings.Cut(git, "://"); ok {
		rest, _, _ = strings.Cut(after, "/")
	} else if before, _, ok := strings.Cut(git, ":"); ok {
		rest = before
	}
	if at := strings.LastIndexByte(rest, '@'); at >= 0 {
		return rest[:at]
	}
	return ""
}

// variants gives a part of the user info as written, decoded and encoded, longest first, each
// once and none empty.
func variants(s string) []string {
	out := []string{s}
	decoded, err := url.PathUnescape(s)
	if err == nil {
		out = append(out, decoded)
	} else {
		decoded = s
	}
	out = append(out, url.QueryEscape(decoded), url.PathEscape(decoded))
	out = slices.DeleteFunc(out, func(v string) bool { return v == "" })
	slices.SortFunc(out, func(a, b string) int {
		if len(a) != len(b) {
			return len(b) - len(a)
		}
		return strings.Compare(a, b)
	})
	return slices.Compact(out)
}

// removeWord removes each occurrence of a word that no letter or digit touches.
func removeWord(text, word string) string {
	inWord := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	var b strings.Builder
	for {
		i := strings.Index(text, word)
		if i < 0 {
			return b.String() + text
		}
		before, _ := utf8.DecodeLastRuneInString(b.String() + text[:i])
		after, _ := utf8.DecodeRuneInString(text[i+len(word):])
		b.WriteString(text[:i])
		if inWord(before) || inWord(after) {
			b.WriteString(word)
		}
		text = text[i+len(word):]
	}
}
