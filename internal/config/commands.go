package config

import (
	"slices"
	"strings"
)

// Commands names every command a fix may name, of one or two words, such as check or profile
// check, in the order the format gives them. This engine has every one of them.
var Commands = []string{
	"check", "gen", "profile check", "init", "new", "status", "supersede", "context", "rules",
	"explain", "graph", "packs", "pack test", "report",
}

// CommandOf gives the command that a fix names, of one or two words, or "" when it names none
// of the list. update is a command of the engine that no fix may name.
func CommandOf(fix string) string {
	words := strings.Fields(fix)
	if len(words) < 2 || words[0] != "bondstone" {
		return ""
	}
	if len(words) >= 3 {
		two := words[1] + " " + words[2]
		if slices.Contains(Commands, two) {
			return two
		}
	}
	if slices.Contains(Commands, words[1]) {
		return words[1]
	}
	return ""
}

// HasCommand tells whether this engine has the command that a fix names.
func HasCommand(fix string) bool { return CommandOf(fix) != "" }

// CommandNames lists the commands that a fix may name, as a message says them.
func CommandNames() []string { return slices.Clone(Commands) }
