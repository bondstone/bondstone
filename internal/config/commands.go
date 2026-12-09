package config

import "strings"

// Command is a command of bondstone that a fix may name, and whether this engine has it.
type Command struct {
	Name  string // one or two words, such as check or profile check
	Built bool
}

// Commands lists every command a fix may name, in the order the format gives them. A fix that
// names one that this engine does not have is no problem: it is not offered until the engine
// has it.
var Commands = []Command{
	{"check", true}, {"gen", false}, {"profile check", true}, {"init", false}, {"new", false},
	{"status", false}, {"supersede", false}, {"context", false}, {"rules", true},
	{"explain", true}, {"graph", false}, {"packs", true}, {"pack test", true}, {"report", false},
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
		for _, c := range Commands {
			if c.Name == two {
				return two
			}
		}
	}
	for _, c := range Commands {
		if c.Name == words[1] {
			return c.Name
		}
	}
	return ""
}

// HasCommand tells whether this engine has the command that a fix names.
func HasCommand(fix string) bool {
	name := CommandOf(fix)
	for _, c := range Commands {
		if c.Name == name {
			return c.Built
		}
	}
	return false
}

// CommandNames lists the commands that a fix may name, as a message says them.
func CommandNames() []string {
	var out []string
	for _, c := range Commands {
		out = append(out, c.Name)
	}
	return out
}
