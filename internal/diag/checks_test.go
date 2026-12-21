package diag

import (
	"regexp"
	"strings"
	"testing"
)

// Every built-in check is explained, the default severity of the two that depend on the node is
// marked as varying, and each check of history, that on malformed trailers and that on added
// entries of the list of known violations say that only a check against a base runs them.
func TestEveryCheckIsExplained(t *testing.T) {
	want := map[string]Severity{
		ConfigInvalid: Error, ConfigUnconnected: Warn, "supersession.dangling": Warn,
		WaiverInvalid: Error, WaiverExpired: Error, WaiverUnused: Warn,
		"code.unknown-node": Error, "code.not-traceable": Error,
		"code.retired": Warn, "code.empty-region": Warn, "code.uncovered": Warn,
		"history.new-status": Error, "history.step": Error, "history.immutable": Error,
		"history.deleted": Warn, "history.unreadable-base": Info,
		"exemption.malformed":     Error,
		"history.adoption-commit": Error, "known.added": Error, "known.unmatched": Warn,
		"view.missing": Error, "view.stale": Error, "view.orphan": Error, "view.blocked": Error,
	}
	for _, id := range []string{
		"document.unreadable", "document.no-frontmatter", "document.no-type", "document.unknown-type",
		"document.misplaced", "document.ambiguous-type", "document.untyped", "document.item-heading",
		"document.placeholder", "id.missing", "id.format", "id.place", "id.duplicate", "field.missing",
		"field.unknown", "field.invalid", "section.missing", "link.broken", "link.target-type",
		"link.self", "link.count", "link.ambiguous", "supersession.status", "supersession.multiple",
		"supersession.final", "supersession.cycle",
	} {
		want[id] = Error
	}
	for id, sev := range want {
		c, ok := LookupCheck(id)
		if !ok {
			t.Errorf("the registry has no check %s", id)
			continue
		}
		if c.Default != sev {
			t.Errorf("%s: default severity %s, want %s", id, c.Default, sev)
		}
	}
	if c, _ := LookupCheck("document.placeholder"); !strings.Contains(c.Fires, "a warning while the document is in the first status of its lifecycle") {
		t.Errorf("document.placeholder does not say when it is a warning: %q", c.Fires)
	}
	if c, _ := LookupCheck(WaiverUnused); !strings.Contains(c.Fires, "waiver of a diff rule is not reported for dropping nothing") {
		t.Errorf("waiver.unused does not say that a diff rule is not reported: %q", c.Fires)
	}
	if c, _ := LookupCheck(WaiverUnused); !strings.Contains(c.Fires, "waiver of a check of history") {
		t.Errorf("waiver.unused does not say that a check of history is not reported: %q", c.Fires)
	}
	history := 0
	for _, c := range Checks {
		if !strings.HasPrefix(c.ID, "history.") {
			continue
		}
		history++
		if !strings.HasPrefix(c.Fires, "In a check against a base, ") {
			t.Errorf("%s does not say that it runs only in a check against a base: %q", c.ID, c.Fires)
		}
	}
	if history != 6 {
		t.Errorf("%d checks of history, want 6", history)
	}
	if c, _ := LookupCheck(KnownAdded); !strings.HasPrefix(c.Fires, "In a check against a base, ") ||
		!strings.Contains(c.Fires, "It runs only in a check against a base") {
		t.Errorf("known.added does not say that it runs only in a check against a base: %q", c.Fires)
	}
	if c, _ := LookupCheck(KnownAdded); !strings.Contains(c.Fix, "Known-Violations-Reset that the user agreed to exempts it") {
		t.Errorf("known.added does not say that a trailer the user agreed to exempts it: %q", c.Fix)
	}
	if c, _ := LookupCheck(KnownUnmatched); !strings.Contains(c.Fix, "bondstone baseline --prune, which resolves it") {
		t.Errorf("known.unmatched does not say that bondstone baseline --prune resolves it: %q", c.Fix)
	}
	if c, _ := LookupCheck("exemption.malformed"); !strings.HasPrefix(c.Fires, "In a check against a base, ") ||
		!strings.Contains(c.Fires, "It runs only in a check against a base") {
		t.Errorf("exemption.malformed does not say that it runs only in a check against a base: %q", c.Fires)
	}
	if c, _ := LookupCheck(SupersessionStatus); !strings.Contains(c.Fix, "bondstone status <id> <status>") ||
		!strings.Contains(c.Fix, "where the lifecycle allows the step") {
		t.Errorf("supersession.status does not say that bondstone status resolves it where the lifecycle allows the step: %q", c.Fix)
	}
	if c, _ := LookupCheck(HistoryImmutable); !strings.Contains(c.Fix, "bondstone supersede <id> <title>") ||
		!strings.Contains(c.Fix, "where its type is supersedable") {
		t.Errorf("history.immutable does not say that bondstone supersede replaces a document whose type allows it: %q", c.Fix)
	}
	for _, id := range []string{"view.missing", "view.stale", "view.orphan"} {
		if c, _ := LookupCheck(id); !strings.Contains(c.Fix, "bondstone gen, which resolves it") {
			t.Errorf("%s does not say that bondstone gen resolves it: %q", id, c.Fix)
		}
	}
	if c, _ := LookupCheck("view.stale"); !strings.Contains(c.Fires, "Line endings, a byte-order mark and the LF at the end of a view do not count") {
		t.Errorf("view.stale does not say what does not count: %q", c.Fires)
	}
	for _, id := range []string{"view.missing", "view.stale", "view.orphan", "view.blocked"} {
		if c, _ := LookupCheck(id); c.Varies {
			t.Errorf("%s is marked as varying", id)
		}
	}
	if c, _ := LookupCheck(CodeUncovered); !strings.Contains(c.Fires, "default severity is the one that the node's type gives under code-traceable, and warn when the type gives none") {
		t.Errorf("code.uncovered does not say where its default severity comes from: %q", c.Fires)
	}
	idRe := regexp.MustCompile(`^[a-z]+\.[a-z]+(-[a-z]+)*$`)
	seen := map[string]bool{}
	for _, c := range Checks {
		if !idRe.MatchString(c.ID) {
			t.Errorf("%q is not of the form area.check", c.ID)
		}
		if seen[c.ID] {
			t.Errorf("%s is listed twice", c.ID)
		}
		seen[c.ID] = true
		if wantVaries := c.ID == DocumentPlaceholder || c.ID == CodeUncovered; c.Varies != wantVaries {
			t.Errorf("%s: Varies is %v, want %v: only document.placeholder and code.uncovered have a default that depends on the node", c.ID, c.Varies, wantVaries)
		}
		switch c.Default {
		case Error, Warn, Info, Ignore:
		default:
			t.Errorf("%s: default severity %q is none of error, warn, info, ignore", c.ID, c.Default)
		}
		for name, text := range map[string]string{"when it fires": c.Fires, "why it exists": c.Why, "how to fix it": c.Fix} {
			if strings.TrimSpace(text) == "" {
				t.Errorf("%s does not say %s", c.ID, name)
			}
		}
	}
}

// Every kind of problem has a hint that ends with a full stop.
func TestEveryProblemHasAHint(t *testing.T) {
	for p := ProblemSyntax; p <= ProblemWaiverValue; p++ {
		h, ok := hints[p]
		if !ok || strings.TrimSpace(h) == "" {
			t.Errorf("problem %d has no hint", p)
			continue
		}
		if !strings.HasSuffix(h, ".") {
			t.Errorf("the hint of problem %d does not end with a full stop: %q", p, h)
		}
	}
}
