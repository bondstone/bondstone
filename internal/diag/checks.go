package diag

// Check is a built-in check: what the engine itself reports, as opposed to a rule of the
// configuration. A repository reads its explanation through the tool.
type Check struct {
	ID      string // area.check
	Default Severity
	Varies  bool   // its default depends on the node, so that rules shows it as varies
	Fires   string // when it fires
	Why     string // why it exists
	Fix     string // how to fix what it reports
}

// The built-in checks of this engine.
const (
	CodeEmptyRegion       = "code.empty-region"
	CodeNotTraceable      = "code.not-traceable"
	CodeRetired           = "code.retired"
	CodeUncovered         = "code.uncovered"
	CodeUnknownNode       = "code.unknown-node"
	ConfigInvalid         = "config.invalid"
	ConfigUnconnected     = "config.unconnected"
	DocumentAmbiguousType = "document.ambiguous-type"
	DocumentItemHeading   = "document.item-heading"
	DocumentMisplaced     = "document.misplaced"
	DocumentNoFrontmatter = "document.no-frontmatter"
	DocumentNoType        = "document.no-type"
	DocumentPlaceholder   = "document.placeholder"
	DocumentUnknownType   = "document.unknown-type"
	DocumentUnreadable    = "document.unreadable"
	DocumentUntyped       = "document.untyped"
	ExemptionMalformed    = "exemption.malformed"
	FieldInvalid          = "field.invalid"
	FieldMissing          = "field.missing"
	FieldUnknown          = "field.unknown"
	HistoryAdoptionCommit = "history.adoption-commit"
	HistoryDeleted        = "history.deleted"
	HistoryImmutable      = "history.immutable"
	HistoryNewStatus      = "history.new-status"
	HistoryStep           = "history.step"
	HistoryUnreadableBase = "history.unreadable-base"
	IDDuplicate           = "id.duplicate"
	IDFormat              = "id.format"
	IDMissing             = "id.missing"
	IDPlace               = "id.place"
	KnownAdded            = "known.added"
	KnownUnmatched        = "known.unmatched"
	LinkAmbiguous         = "link.ambiguous"
	LinkBroken            = "link.broken"
	LinkCount             = "link.count"
	LinkSelf              = "link.self"
	LinkTargetType        = "link.target-type"
	SectionMissing        = "section.missing"
	SupersessionCycle     = "supersession.cycle"
	SupersessionDangling  = "supersession.dangling"
	SupersessionFinal     = "supersession.final"
	SupersessionMultiple  = "supersession.multiple"
	SupersessionStatus    = "supersession.status"
	ViewBlocked           = "view.blocked"
	ViewMissing           = "view.missing"
	ViewOrphan            = "view.orphan"
	ViewStale             = "view.stale"
	WaiverExpired         = "waiver.expired"
	WaiverInvalid         = "waiver.invalid"
	WaiverUnused          = "waiver.unused"
)

// Checks lists every built-in check, ordered by id.
// bondstone: REQ-OUT-005
var Checks = []Check{
	{
		ID:      CodeEmptyRegion,
		Default: Warn,
		Fires: "A tag covers no code: a blank line stands directly below it and the tag does not cover " +
			"the whole file, or nothing but blank lines follow it, as when it is on the last line of the file.",
		Why: "A tag that covers no code traces nothing, so it counts for no node; it usually is a " +
			"tag that slipped away from its code.",
		Fix: "Put the tag directly above the code it names, with no blank line between them, or, to " +
			"cover the whole file, above everything but comments, followed by a blank line.",
	},
	{
		ID:      CodeNotTraceable,
		Default: Error,
		Fires:   "A tag names a node whose type is not code-traceable.",
		Why: "Only nodes of a code-traceable type are meant to be implemented by code, so a tag for " +
			"another is a mistake in the tag or in the type.",
		Fix: "Tag code only for nodes of a code-traceable type: remove the id from the tag.",
	},
	{
		ID:      CodeRetired,
		Default: Warn,
		Fires:   "A tag names a node whose status is one that its type lists under retired in code-traceable.",
		Why:     "A retired node no longer needs code, so code that still carries its tag is left over.",
		Fix:     "Remove the id from the tag, and remove the code it covers if nothing else needs it.",
	},
	{
		ID:      CodeUncovered,
		Default: Warn,
		Varies:  true,
		Fires: "A node of a code-traceable type has a status that needs code, and no tag that covers " +
			"code names it. Its default severity is the one that the node's type gives under " +
			"code-traceable, and warn when the type gives none; the profile and presets may set " +
			"another for all of them.",
		Why: "A node that needs code and has none, or whose code is not tagged, cannot be traced " +
			"from the code to the requirement it implements.",
		Fix: "Tag the code that implements the node with a comment line \"bondstone: <id>\" directly " +
			"above it; a file is read for tags only when code.include in the profile names it. " +
			"If the node is not built yet, give it a status that needs no code.",
	},
	{
		ID:      CodeUnknownNode,
		Default: Error,
		Fires:   "A tag names an id that is no node of the repository.",
		Why:     "A tag that names nothing traces nothing; it is usually a typo or a node that was renamed.",
		Fix:     "Write the id of an existing node in the tag, or remove the id from it.",
	},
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
	{
		ID:      DocumentAmbiguousType,
		Default: Error,
		Fires: "A document states a short type name that more than one component in use declares, " +
			"or a file lies in the places of types of more than one adapter.",
		Why: "The type says what is asked of a document; without it nothing can be checked.",
		Fix: "Write the type with its component, as <component>/<type>; for a file of another " +
			"tool, change the path of one of the adapters' types, or use only one of the adapters.",
	},
	{
		ID:      DocumentItemHeading,
		Default: Error,
		Fires: "A heading at the level of an item type, in the section that holds its items, does not " +
			"fit the heading pattern of the type.",
		Why: "Such a heading looks like an item but is none, so it would escape every check.",
		Fix: "Write the heading as the pattern says, or move it to another level or section.",
	},
	{
		ID:      DocumentMisplaced,
		Default: Error,
		Fires:   "A document is not in the place of the type it states.",
		Why:     "Documents of a type are found where its path says, by people and by tools alike.",
		Fix:     "Move the file to the type's path, or correct its type.",
	},
	{
		ID:      DocumentNoFrontmatter,
		Default: Error,
		Fires:   "A document does not start with frontmatter: a line that holds only ---.",
		Why: "A document that cannot be loaded has no node, so none of its content is checked and " +
			"nothing can link to it as it is.",
		Fix: "Start the file with frontmatter, or list it under not-documents in the profile.",
	},
	{
		ID:      DocumentNoType,
		Default: Error,
		Fires:   "A document states no type, and its place is that of one type or more.",
		Why:     "The type says what is asked of a document; without it nothing can be checked.",
		Fix:     "Add type to the frontmatter.",
	},
	{
		ID:      DocumentPlaceholder,
		Default: Error,
		Varies:  true,
		Fires: "The body of a document holds a placeholder, text from {{ to the next }} outside code. " +
			"It is a warning while the document is in the first status of its lifecycle, and an " +
			"error in any other status and in a type without a lifecycle.",
		Why: "A placeholder left from scaffolding shows that the document is not written yet.",
		Fix: "Replace the placeholder with the text it asks for.",
	},
	{
		ID:      DocumentUnknownType,
		Default: Error,
		Fires:   "A document states a type that no component in use declares, or an item type.",
		Why:     "The type says what is asked of a document; without it nothing can be checked.",
		Fix:     "Set type to a document type in use.",
	},
	{
		ID:      DocumentUnreadable,
		Default: Error,
		Fires: "A document is a symbolic link, is not UTF-8, cannot be read, or has frontmatter that " +
			"is not closed, is not valid YAML, is not a mapping, or holds a duplicate key, an " +
			"anchor, an alias, a merge key or a tag; or a file whose tasks a derived status counts " +
			"exists but is a symbolic link, is not UTF-8 or cannot be read.",
		Why: "A document that cannot be loaded has no node, so none of its content is checked and " +
			"nothing can link to it as it is.",
		Fix: "Correct the file at the place given: UTF-8 text that starts with one YAML mapping " +
			"between two lines ---.",
	},
	{
		ID:      DocumentUntyped,
		Default: Error,
		Fires:   "A Markdown file in a managed folder states no type and is in no type's place.",
		Why:     "Everything in a managed folder is checked, so that nothing there goes unnoticed.",
		Fix: "Give the file a type and move it to that type's place, or list it under not-documents " +
			"in the profile.",
	},
	{
		ID:      ExemptionMalformed,
		Default: Error,
		Fires: "In a check against a base, a trailer of a commit of the change, or one given with " +
			"--trailer, has a key that a diff rule names under exempt and a value that is neither " +
			"<reason> nor [<ids>] <reason>: a [ without ], no id or an empty one in its brackets, an id " +
			"that names no node, no reason, or bytes that are not UTF-8. It runs only in a check " +
			"against a base, and not with --no-exemptions.",
		Why: "A typo must neither exempt a change silently nor fail to exempt it silently, so a " +
			"malformed trailer exempts nothing and is an error. No waiver covers it, since a waiver " +
			"would let a typo exempt a change.",
		Fix: "Write the trailer as <key>: <reason>, or as <key>: [<ids>] <reason> with the ids of " +
			"existing nodes, and reword the commit's message, such as with git commit --amend for the " +
			"last commit; a trailer given with --trailer is given again.",
	},
	{
		ID:      FieldInvalid,
		Default: Error,
		Fires: "A value of a field or a link does not fit: it is not of the field's type, not one of " +
			"its values, does not match its pattern, is a list where one value is expected or the " +
			"reverse, a line of a field block is not key: value, or an id is named twice under one " +
			"link.",
		Why: "Rules, links and views read the fields, so each must be there and mean what its type " +
			"says.",
		Fix: "Write the value as the diagnostic says is expected.",
	},
	{
		ID:      FieldMissing,
		Default: Error,
		Fires: "A node lacks a field that its type asks for: title, status, owner or a required " +
			"field.",
		Why: "Rules, links and views read the fields, so each must be there and mean what its type " +
			"says.",
		Fix: "Add the field with a value.",
	},
	{
		ID:      FieldUnknown,
		Default: Error,
		Fires:   "A key is no field of the node's type and no link from it.",
		Why: "An unknown key is usually a mistyped field or link, whose meaning would be lost " +
			"without a word.",
		Fix: "Correct the key to a field or link of the type, or remove it.",
	},
	{
		ID:      HistoryAdoptionCommit,
		Default: Error,
		Fires: "In a check against a base, when the profile's adopted names a commit that the repository does not have. " +
			"The change is then checked as if the profile recorded no adoption commit.",
		Why: "Older branches are compared with what the adoption commit held, which needs that commit.",
		Fix: "Fetch the history of the target branch, such as with git fetch --unshallow, or record the adoption commit " +
			"again with bondstone baseline --adopted=<rev>.",
	},
	{
		ID:      HistoryDeleted,
		Default: Warn,
		Fires: "In a check against a base, when a node is deleted whose lifecycle has steps and whose status at the base " +
			"still has a next step. A lifecycle without steps names no step that retires a node, so deleting one of its " +
			"nodes is not reported.",
		Why: "A node that disappears before its lifecycle ends leaves no trace of what became of it.",
		Fix: "Restore the node and move it along a step of its lifecycle instead, or leave the warning when it should go " +
			"without a trace.",
	},
	{
		ID:      HistoryImmutable,
		Default: Error,
		Fires: "In a check against a base, when a document that was immutable in its status at the base " +
			"changed, beyond the fields its type allows, was deleted, or got another id.",
		Why: "Others rest on what such a document said, so it is replaced rather than rewritten.",
		Fix: "Revert the edit; to change what the document says, replace it with bondstone supersede <id> <title>, " +
			"where its type is supersedable.",
	},
	{
		ID:      HistoryNewStatus,
		Default: Error,
		Fires:   "In a check against a base, when a node that the base does not have is in a status that its lifecycle does not allow for new ones.",
		Why:     "A node that starts late in its lifecycle skips what its earlier statuses ask for, such as a review.",
		Fix:     "Give the node one of the statuses allowed for new ones, and let it reach its status through the steps of its lifecycle.",
	},
	{
		ID:      HistoryStep,
		Default: Error,
		Fires:   "In a check against a base, when a node's status moved in a way that no chain of steps of its lifecycle allows.",
		Why:     "A status is trusted only if a node can reach it in the ways its lifecycle names and no others.",
		Fix:     "Restore the status it had at the base, or move it only along the steps of its lifecycle.",
	},
	{
		ID:      HistoryUnreadableBase,
		Default: Info,
		Fires: "In a check against a base, when the current configuration cannot read a node's version " +
			"at the base, so its status steps and immutability are not checked.",
		Why: "A change that renames a status or a type must be able to pass, and a reviewer must still see what was not compared.",
		Fix: "Nothing, when the change renamed a status or a type on purpose; otherwise, correct the change.",
	},
	{
		ID:      IDDuplicate,
		Default: Error,
		Fires:   "Two or more nodes, documents or items, have the same id.",
		Why:     "Ids are how nodes are found and linked, in documents, in code and in commit messages.",
		Fix:     "Give each node an id of its own, and correct the links to the ones renamed.",
	},
	{
		ID:      IDFormat,
		Default: Error,
		Fires:   "The id of a node does not fit the id pattern of its type.",
		Why:     "Ids are how nodes are found and linked, in documents, in code and in commit messages.",
		Fix:     "Give the node an id that fits the pattern, and correct the links to it.",
	},
	{
		ID:      IDMissing,
		Default: Error,
		Fires:   "A document has no id.",
		Why:     "Ids are how nodes are found and linked, in documents, in code and in commit messages.",
		Fix:     "Add id to the frontmatter.",
	},
	{
		ID:      IDPlace,
		Default: Error,
		Fires:   "The path of a document does not fit its type's path with its id filled in.",
		Why:     "A file that is named after an id must be named after its own.",
		Fix:     "Rename the file after its id, or correct the id.",
	},
	{
		ID:      KnownAdded,
		Default: Error,
		Fires: "In a check against a base, when the list of known violations holds an entry that the list at the base did not " +
			"hold, unless the change adopts bondstone, newly adopts the rule of the entry, or a commit resets the list. " +
			"It runs only in a check against a base.",
		Why: "The list may only shrink, except for what a change newly adopts, so that a new problem is never recorded away.",
		Fix: "Fix the violation that the entry records and run bondstone baseline --prune. If the list must grow, a trailer " +
			"Known-Violations-Reset that the user agreed to exempts it.",
	},
	{
		ID:      KnownUnmatched,
		Default: Warn,
		Fires: "An entry of .bondstone/known.yaml matches no violation: no such violation is reported any more, a waiver drops " +
			"it, its rule is no rule in use and no built-in check or may never be known, or it repeats an earlier entry.",
		Why: "An entry that stays after its problem is fixed would let the problem come back unnoticed.",
		Fix: "Run bondstone baseline --prune, which resolves it by removing the entries that match nothing.",
	},
	{
		ID:      LinkAmbiguous,
		Default: Error,
		Fires: "A node writes a short link name that more than one component in use declares as a " +
			"link from its type.",
		Why: "Links join the nodes into one graph, which rules, views and code tags follow; a link " +
			"that leads nowhere or to the wrong node misleads.",
		Fix: "Write the link with its component, as <component>/<link>.",
	},
	{
		ID:      LinkBroken,
		Default: Error,
		Fires:   "A link names an id that no node has.",
		Why: "Links join the nodes into one graph, which rules, views and code tags follow; a link " +
			"that leads nowhere or to the wrong node misleads.",
		Fix: "Write the id of an existing node, never a path, or remove the target.",
	},
	{
		ID:      LinkCount,
		Default: Error,
		Fires:   "A node names fewer targets under a link than its min, or more than its max.",
		Why: "Links join the nodes into one graph, which rules, views and code tags follow; a link " +
			"that leads nowhere or to the wrong node misleads.",
		Fix: "Name as many targets as the link allows.",
	},
	{
		ID:      LinkSelf,
		Default: Error,
		Fires:   "A node names itself under a link.",
		Why: "Links join the nodes into one graph, which rules, views and code tags follow; a link " +
			"that leads nowhere or to the wrong node misleads.",
		Fix: "Remove the node's own id from the link.",
	},
	{
		ID:      LinkTargetType,
		Default: Error,
		Fires:   "A link names a node whose type the link does not allow, by type or by role.",
		Why: "Links join the nodes into one graph, which rules, views and code tags follow; a link " +
			"that leads nowhere or to the wrong node misleads.",
		Fix: "Name a node of a type that the link goes to.",
	},
	{
		ID:      SectionMissing,
		Default: Error,
		Fires: "A document lacks a section that its type lists, as a level-2 heading, or the section " +
			"holds only blank lines.",
		Why: "The sections of a type are what every document of it has to say.",
		Fix: "Add the level-2 heading with its text.",
	},
	{
		ID:      SupersessionCycle,
		Default: Error,
		Fires:   "Documents replace each other in a cycle.",
		Why: "Replacements form single chains, so that a reader always finds the one document that " +
			"holds today.",
		Fix: "Remove one of the links so that the replacements form a chain.",
	},
	{
		ID:      SupersessionDangling,
		Default: Warn,
		Fires: "A document has the status of a replaced one, and no document says that it replaces " +
			"it.",
		Why: "Replacements form single chains, so that a reader always finds the one document that " +
			"holds today.",
		Fix: "Name it under the link of the document that replaces it, or change its status.",
	},
	{
		ID:      SupersessionFinal,
		Default: Error,
		Fires:   "A document replaces another while its own status is final, such as rejected.",
		Why: "Replacements form single chains, so that a reader always finds the one document that " +
			"holds today.",
		Fix: "Remove the link; a document in a final status replaces nothing.",
	},
	{
		ID:      SupersessionMultiple,
		Default: Error,
		Fires:   "More than one document replaces the same one.",
		Why: "Replacements form single chains, so that a reader always finds the one document that " +
			"holds today.",
		Fix: "Keep the link in one successor only; a later one replaces that successor.",
	},
	{
		ID:      SupersessionStatus,
		Default: Error,
		Fires:   "A document that another replaces does not have the status of a replaced one.",
		Why: "Replacements form single chains, so that a reader always finds the one document that " +
			"holds today.",
		Fix: "Run bondstone status <id> <status>, which the check offers as the fix where the lifecycle allows " +
			"the step from the document's status and its status may still change; otherwise remove the document " +
			"from the successor's link.",
	},
	{
		ID:      ViewBlocked,
		Default: Error,
		Fires: "At the `file` of a view in use stands a file that bondstone did not generate, a symbolic " +
			"link or a folder, or the file lies below a symbolic link, below a file that bondstone gen does " +
			"not delete, or in another repository's folder.",
		Why: "A file there is someone's, so bondstone never writes over it, and the view cannot be written.",
		Fix: "Move or rename what stands there, or give the view another file in its configuration. " +
			"bondstone gen does not resolve it.",
	},
	{
		ID:      ViewMissing,
		Default: Error,
		Fires: "A view of a pack, bridge, adapter or the profile in use has no file at its `file`, or " +
			"one that the repository's own `.gitignore` files ignore and git does not track.",
		Why: "A view is committed so that readers need no tool; one that is not there shows them nothing.",
		Fix: "Run bondstone gen, which resolves it by writing the view. A view whose file `.gitignore` " +
			"ignores is not written: remove it from `.gitignore`, or give the view another file.",
	},
	{
		ID:      ViewOrphan,
		Default: Error,
		Fires: "A Markdown file anywhere in the repository but another repository's folder says in its " +
			"first line that a view generated it, and no view in use writes that file, as when a view " +
			"was removed or writes another file now.",
		Why: "A view that nothing makes any more would never change again, and would mislead.",
		Fix: "Run bondstone gen, which resolves it by deleting the file. To keep its text, remove its " +
			"first line, which makes it a file of your own.",
	},
	{
		ID:      ViewStale,
		Default: Error,
		Fires: "The file of a view is generated, and its text is not what the view makes of the " +
			"documents and the configuration now. Line endings, a byte-order mark and the LF at the " +
			"end of a view do not count; anything else that differs does, whether the documents " +
			"changed or someone edited the view.",
		Why: "A view that lags behind the documents misleads its readers, and an edit by hand would " +
			"be lost at the next bondstone gen.",
		Fix: "Run bondstone gen, which resolves it by writing the view again. Never edit a view by " +
			"hand; change the documents or the configuration it is made from.",
	},
	{
		ID:      WaiverExpired,
		Default: Error,
		Fires: "A valid waiver in the profile has an until date before the date of the run. It " +
			"drops nothing then.",
		Why: "A waiver is for a known problem, for a while. After its date the problem counts " +
			"again, and the waiver is reported so that it is not forgotten.",
		Fix: "Fix what the waiver covered and remove the waiver, or ask the user whether to extend " +
			"its until.",
	},
	{
		ID:      WaiverInvalid,
		Default: Error,
		Fires: "A waiver in the profile lacks a rule, an until date or a reason that is not " +
			"empty; names not exactly one of a node, a file and all: true; names a rule that is " +
			"no rule in use and no built-in check, a locked rule, config.invalid or a check on " +
			"waivers; names a node that no document has or a file that the repository does not " +
			"have; or repeats an earlier waiver. It drops nothing.",
		Why: "A waiver that cannot be applied would hide nothing, or something that was not meant.",
		Fix: "Correct the waiver as the message says, or remove it.",
	},
	{
		ID:      WaiverUnused,
		Default: Warn,
		Fires: "A valid waiver that has not expired drops no violation. A waiver of a diff rule " +
			"is not reported for dropping nothing, since most changes do not set such a rule off, " +
			"and neither is a waiver of a check of history, which only a check against a base runs.",
		Why: "A waiver that hides nothing still hides the next problem of its rule.",
		Fix: "Remove the waiver.",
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
	ProblemFixCommand
	ProblemPlaceholderGiven
	ProblemFit
	ProblemFixture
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
	ProblemPresetKey
	ProblemPresetCircle
	ProblemNoCopyFits
	ProblemNotPinned
	ProblemPinNotAccepted
	ProblemPinsUnreadable
	ProblemPinEntry
	ProblemSeverityName
	ProblemSeverityValue
	ProblemLockValue
	ProblemLockLowered
	ProblemWaiverValue
	ProblemAdapterKey
	ProblemAdapterTested
	ProblemAdapterTypes
	ProblemAdapterRole
	ProblemAdapterPath
	ProblemAdapterID
	ProblemAdapterTitle
	ProblemAdapterLevel
	ProblemAdapterGroup
	ProblemAdapterStatus
	ProblemAdapterLifecycle
	ProblemAdapterLifecycleKey
	ProblemAdapterLinks
	ProblemAdapterTypeKey
	ProblemAdapterTrait
	ProblemAdapterLink
	ProblemViewFit
	ProblemViewPlace
	ProblemSourceURL
	ProblemSourceEntry
	ProblemSourceTwice
	ProblemSourcePath
	ProblemPinnedElsewhere
	ProblemSubmodule
	ProblemSourceNotPinned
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
	ProblemFixCommand:       "Name a bondstone command in the fix, or remove the fix and say in the hint what to do.",
	ProblemPlaceholderGiven: "Remove the placeholder, or change the requirement to one that gives it.",
	ProblemFixture:          "Correct the fixture as the message says; none of the component's fixtures runs until then.",
	ProblemFit:              "Change the requirement so that a node or a file can satisfy it, as the message says.",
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
	ProblemViewFile:      "Give each view a file of its own, whose path differs from every other view's in more than case and lies neither below nor above another view's file.",
	ProblemUnconnected: "Add a bridge that connects these packs, or remove the packs that this " +
		"repository does not need.",
	ProblemPresetKey: "Remove the key: a preset only combines packs, bridges and adapters, and has " +
		"rules, severities and locks of its own.",
	ProblemPresetCircle: "Remove the entry that closes the circle, so that no preset extends " +
		"itself, directly or through others.",
	ProblemNoCopyFits: "Change the range so that it accepts one of the copies listed, or add or " +
		"install a copy of the component in a version that every range accepts.",
	ProblemNotPinned: "Run bondstone update to pin it, if the user agrees to take the component " +
		"from the installed library; bondstone never moves a pin by itself.",
	ProblemPinNotAccepted: "Change the range so that it accepts the pinned version, or, if the " +
		"user agrees to move the pin, run bondstone update.",
	ProblemPinsUnreadable: "Delete .bondstone/pins.yaml and run bondstone update, as after a " +
		"merge conflict in it.",
	ProblemPinEntry: "Write each pin with exactly kind (pack, bridge, adapter or preset), name, version, " +
		"source (library) and fingerprint (sha256: and 64 lowercase hexadecimal digits), or " +
		"delete .bondstone/pins.yaml and run bondstone update.",
	ProblemSeverityName: "Name a built-in check other than config.invalid, or a rule in use by " +
		"its full name, such as adr/alternatives or profile/specs-updated.",
	ProblemSeverityValue: "Use one of error, warn, info and ignore.",
	ProblemLockValue:     "Write the lock as {}, or as {known: false} for a rule that also refuses known violations.",
	ProblemLockLowered: "Remove the severity, or raise it to the severity that the rule is locked " +
		"at; a locked rule may be raised and never lowered.",
	ProblemWaiverValue: "Write the waiver with only the keys rule, node, file, all, until and reason, " +
		"and until as a date YYYY-MM-DD.",
	ProblemAdapterKey: "Remove the key, and declare the links and rules in a bridge, on the role that " +
		"the adapter gives its type.",
	ProblemAdapterTested: "List the tool's versions that the adapter was tried with, as ranges such as " +
		"=1.4.5 or ^1.4.",
	ProblemAdapterTypes: "Declare the type of the tool's files that the adapter reads.",
	ProblemAdapterRole: "Give the role only to a type of this adapter; a bridge or the profile gives " +
		"roles to other types.",
	ProblemAdapterPath: "Write {id} exactly once in the path, where the tool puts the part of the path " +
		"that names the file.",
	ProblemAdapterID: "Use only {n}, {n:K} and {slug} in the id of an adapter's type.",
	ProblemAdapterTitle: "Write title as {key: <key>}, the frontmatter key that holds it, or " +
		"{heading: <level>, pattern: <pattern>}.",
	ProblemAdapterLevel: "Give the level of the heading that holds the title, from 1 to 6.",
	ProblemAdapterGroup: "Put parentheses around the part of the heading that is the title.",
	ProblemAdapterStatus: "Add a lifecycle trait with the statuses that the tool writes, or remove " +
		"status.",
	ProblemAdapterLifecycle: "Add status with the frontmatter key that holds the status, or remove the " +
		"lifecycle.",
	ProblemAdapterLifecycleKey: "Remove the key; list only the statuses that the tool writes.",
	ProblemAdapterLinks: "Write links: frontmatter when the links are top-level keys, or links: " +
		"{key: <key>} when they are under one key.",
	ProblemAdapterTypeKey: "Remove the key: bondstone reads only the id, title, status and links of a " +
		"tool's file.",
	ProblemAdapterTrait: "Remove the trait.",
	ProblemAdapterLink:  "Remove the column or the name; show links in a view of the profile or a bridge.",
	ProblemViewFit: "Name only columns, links and inverses that the types the view selects have, or select " +
		"the types that have them; otherwise the view is always empty there.",
	ProblemViewPlace: "Give the view another file in its configuration, outside .bondstone/, which holds " +
		"configuration only, and outside every folder .git, which git never tracks.",
	ProblemSourceURL:       "Name the repository by one of these URLs; a local folder is named as file:// and its absolute path.",
	ProblemSourceEntry:     "Write the value as the message says.",
	ProblemSourceTwice:     "Remove one of the two entries.",
	ProblemSourcePath:      "Name a folder that the source holds at its ref, or run bondstone update once it holds one.",
	ProblemPinnedElsewhere: "Run bondstone update, if the user agrees to take the component from there.",
	ProblemSubmodule:       "Keep the component's files in the source's own repository.",
	ProblemSourceNotPinned: "Run bondstone update to pin it, if the user agrees to take what that git source holds; bondstone never moves a pin by itself.",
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
