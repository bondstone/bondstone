package diag

// Check is a built-in check: what the engine itself reports, as opposed to a rule of the
// configuration. A repository reads its explanation through the tool.
type Check struct {
	ID      string // area.check
	Default Severity
	Fires   string // when it fires
	Why     string // why it exists
	Fix     string // how to fix what it reports
}

// The built-in checks of this engine.
const (
	ConfigInvalid     = "config.invalid"
	ConfigUnconnected = "config.unconnected"
)

// Checks lists every built-in check, ordered by id.
// bondstone: REQ-OUT-005
var Checks = []Check{
	{
		ID:      ConfigInvalid,
		Default: Error,
		Fires: "The profile, or a pack or bridge it names, does not fit the format: a file is " +
			"missing, cannot be read or is not YAML, a key is unknown or missing, a value is not " +
			"what its key expects, or a name refers to nothing.",
		Why: "Every check rests on the model of the repository's rules; a check against a wrong " +
			"model would be wrong too, so the configuration must be right before anything else.",
		Fix: "Correct the configuration at the place given, as the diagnostic's hint says; " +
			"bondstone profile check reports every problem in one run.",
	},
	{
		ID:      ConfigUnconnected,
		Default: Warn,
		Fires: "The packs of the profile form more than one group, because no bridge connects " +
			"some of them with the others.",
		Why: "Packs know nothing of each other; only bridges connect them. Packs that nothing " +
			"connects are checked side by side, which is seldom what a repository wants.",
		Fix: "Add a bridge that connects the groups, or remove the packs that the repository " +
			"does not need.",
	},
}

// LookupCheck gives the built-in check with an id.
func LookupCheck(id string) (Check, bool) {
	for _, c := range Checks {
		if c.ID == id {
			return c, true
		}
	}
	return Check{}, false
}

// Problem is a kind of problem of the configuration. Each kind has its own hint, so that
// every diagnostic says how to fix it.
type Problem int

const (
	ProblemSyntax Problem = iota
	ProblemYAMLFeature
	ProblemSecondDocument
	ProblemDuplicateKey
	ProblemUnknownKey
	ProblemMissingKey
	ProblemWrongValue
	ProblemNotAllowed
	ProblemName
	ProblemReserved
	ProblemDuplicate
	ProblemReference
	ProblemMissingComponent
	ProblemVersionNotAccepted
	ProblemEngine
	ProblemSymlink
	ProblemNotUTF8
	ProblemUnreadable
	ProblemUnknownName
	ProblemAmbiguous
	ProblemNotInUse
	ProblemScope
	ProblemRole
	ProblemClash
	ProblemIDPattern
	ProblemPathPattern
	ProblemHeading
	ProblemPath
	ProblemRegex
	ProblemTemplateMissing
	ProblemTemplateExtra
	ProblemFrontmatter
	ProblemPlaceholder
	ProblemFix
	ProblemRequirement
	ProblemKeyOfKind
	ProblemKeyOfLayout
	ProblemOneOfTwo
	ProblemFinished
	ProblemMinMax
	ProblemItemOf
	ProblemItemTrait
	ProblemDefaultStatus
	ProblemViewFile
	ProblemUnconnected
)

// hints gives the hint for each kind of problem.
// bondstone: REQ-OUT-005
var hints = map[Problem]string{
	ProblemSyntax: "Correct the YAML at that line; quote a value that starts with a special " +
		"character or holds \": \" or \" #\".",
	ProblemYAMLFeature: "Write the value out in full where it is used; bondstone reads no " +
		"anchors, aliases, merge keys or tags.",
	ProblemSecondDocument: "Remove the line --- and the document after it, or move that " +
		"document to a file of its own.",
	ProblemDuplicateKey: "Remove one of the two keys, or merge their values under the first.",
	ProblemUnknownKey:   "Correct the key to one of those expected, or remove it.",
	ProblemMissingKey:   "Add the key with a value.",
	ProblemWrongValue:   "Write the value as expected.",
	ProblemNotAllowed:   "Use one of the values expected.",
	ProblemName: "Rename it with lowercase ASCII letters, digits and -, starting with a " +
		"letter.",
	ProblemReserved:  "Choose another name.",
	ProblemDuplicate: "Remove the second one.",
	ProblemReference: "Write the entry as <name>@<range>, such as adr@^1.0, with a range " +
		"made of ^, ~, =, >, >=, <, <= or * and a version.",
	ProblemMissingComponent: "Add the component's folder with its manifest under " +
		".bondstone/, or remove the entry.",
	ProblemVersionNotAccepted: "Change the range so that it accepts the component's version, " +
		"or use a version of the component that the range accepts.",
	ProblemEngine: "Use a version of the component that is made for this engine, or widen its " +
		"engine range if it works with this engine.",
	ProblemSymlink: "Replace the symbolic link with the folder or file itself; bondstone never " +
		"follows a symbolic link.",
	ProblemNotUTF8:     "Save the file as UTF-8.",
	ProblemUnreadable:  "Make the file readable, or remove it from the repository.",
	ProblemUnknownName: "Name one of those expected, or declare the name where it is missing.",
	ProblemAmbiguous:   "Write the name with its component, as <component>/<name>.",
	ProblemNotInUse:    "Add the component to the profile, or name one that the profile uses.",
	ProblemScope:       "Name only what the component may name, or require the pack that declares it.",
	ProblemRole:        "Give the role to a type under roles in a bridge or the profile, or remove what needs it.",
	ProblemClash:       "Rename the link or the inverse, so that the fields, links and inverses of one type differ.",
	ProblemIDPattern:   "Use only {n}, {n:K}, {slug}, {<required field>} and, in an item type, {document.<required field>}, and close every brace.",
	ProblemPathPattern: "Write a path relative to the root of the repository, with / between folders, ending in .md, with no placeholders but {id} and {slug}.",
	ProblemHeading:     "Write the heading as 2 to 6 # and a space, with {id} and {title} once each, such as \"### {id}: {title}\".",
	ProblemPath:        "Write the path relative to the root of the repository, with / between folders, and without .., a backslash or a drive letter.",
	ProblemRegex:       "Write the pattern in the syntax that RE2, Go and Rust share, without lookaround and backreferences.",
	ProblemTemplateMissing: "Add the template with the body of a new document of the type, " +
		"without frontmatter.",
	ProblemTemplateExtra: "Remove the file, or rename it after a document type of the pack.",
	ProblemFrontmatter:   "Remove the frontmatter from the template; bondstone new writes it.",
	ProblemPlaceholder: "Use only the placeholders {node}, {document}, {file}, {target}, " +
		"{link}, {field}, {section} and {status}.",
	ProblemFix: "Write the fix as one bondstone command, such as bondstone status {node} " +
		"active, or remove it.",
	ProblemRequirement: "Write each requirement as a map with one key that says what it asks, " +
		"and only the settings of that key.",
	ProblemKeyOfKind:     "Remove the key, or change the rule's kind to one that has it.",
	ProblemKeyOfLayout:   "Remove the key, or change the view's layout to one that has it.",
	ProblemOneOfTwo:      "Keep only one of the two.",
	ProblemFinished:      "Give the type a lifecycle or a derived status, or remove finished.",
	ProblemMinMax:        "Make min at most max.",
	ProblemItemOf:        "Name under item-of a document type of the same pack.",
	ProblemItemTrait:     "Remove the trait: an item type has only lifecycle, finished, code-traceable and indexed.",
	ProblemDefaultStatus: "Remove default: a document always writes its status.",
	ProblemViewFile:      "Give each view a file of its own, whose path differs from every other view's in more than case.",
	ProblemUnconnected: "Add a bridge that connects these packs, or remove the packs that this " +
		"repository does not need.",
}

// HintFor gives the hint for a kind of problem. It is never empty.
// bondstone: REQ-OUT-005
func HintFor(p Problem) string {
	if h, ok := hints[p]; ok {
		return h
	}
	c, _ := LookupCheck(ConfigInvalid)
	return c.Fix
}
