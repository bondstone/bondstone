package config

import "slices"

// Vocabulary gives the names that this engine reads, for the test that compares the format
// reference with it: the keys of each file and part of the configuration, the traits, the keys of
// a selector, the requirements of each kind of rule, the placeholders of hints and fixes, and the
// commands that a fix may name.
func Vocabulary() map[string][]string {
	rule := slices.Clone(commonRuleKeys)
	for _, kind := range ruleKinds {
		rule = append(rule, kindRuleKeys[kind]...)
	}
	view := slices.Clone(commonViewKeys)
	for _, keys := range layoutKeys {
		view = append(view, keys...)
	}
	// The keys that only an item type has.
	var item []string
	for _, k := range itemTypeKeys {
		if !slices.Contains(documentTypeKeys, k) {
			item = append(item, k)
		}
	}
	out := map[string][]string{
		"pack":    slices.Clone(packKeys),
		"type":    slices.Clone(allTypeKeys),
		"item":    item,
		"field":   slices.Clone(fieldKeys),
		"link":    slices.Clone(linkKeys),
		"bridge":  slices.Clone(bridgeKeys),
		"adapter": slices.Clone(adapterKeys),
		// The keys that readAdapterType reads.
		"adapter type": {"description", "path", "id", "title", "status", "links", "traits"},
		"preset":       slices.Clone(presetKeys),
		"rule":         rule,
		"view":         view,
		"profile":      slices.Clone(profileKeys),
		"traits":       slices.Clone(traitNames),
		"selector":     slices.Clone(selectorKeys),
		"placeholders": slices.Clone(hintPlaceholders),
		"commands":     slices.Clone(Commands),
	}
	for _, kind := range ruleKinds {
		out[kind+" requirements"] = slices.Clone(asksOrder[kind])
	}
	return out
}
