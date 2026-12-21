## Bondstone: a feature starts from a design

In this project behaviour is written once, as requirements in the capabilities, and a feature names the requirements it delivers. Where the core instructions below conflict with this section, this section wins: it replaces step 6, the content of step 7, the checklist items of step 8 and the Quick Guidelines. Everything else, such as the feature folder, `.specify/feature.json`, the hooks and the completion report, holds as written.

1. **Before anything else**, also before the Pre-Execution Checks, read `.specify/extensions/bondstone/by-hand.md`. If `.specify/extensions/bondstone/` or `.bondstone/profile.yaml` does not exist, or the profile does not use the `capability` pack, skip this section.
2. **Find the design.** The requirements the input names, or the planned ones it describes; the active requirements whose behaviour this feature changes, edited in place in this same change by `__SPECKIT_COMMAND_BONDSTONE_DESIGN__`; their capabilities; the command references and the decisions they need. When the behaviour is not designed yet, create nothing: say to run `__SPECKIT_COMMAND_BONDSTONE_DESIGN__` first, and stop.
3. **Write the spec** from the template, instead of step 6: before it, where the profile names the adapter `speckit`, `bondstone explain feature` says which links the spec may have. Then the links in the frontmatter, why, one user story per slice with the requirement ids it delivers, what is out of scope and when it is done. Never repeat a requirement's text or scenarios. Remove a frontmatter key that stays empty or whose link the profile does not use. Ask at most three questions, as `[NEEDS CLARIFICATION: …]`, only about what the design leaves open for this feature.
4. **Validate** with these checklist items, instead of those of step 8:
   - Every id in the frontmatter names a node that exists, of the type its link allows; `bondstone check` checks this item, and reports a link to no node or to a type the link does not allow.
   - Every requirement under `delivers` is planned, or active and changed in this change, and is in exactly one user story; no story names another.
   - No requirement's text or scenario is repeated in the spec.
   - Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left.
5. The next step is `__SPECKIT_COMMAND_PLAN__`, which reads the requirements in their capabilities.

{CORE_TEMPLATE}
