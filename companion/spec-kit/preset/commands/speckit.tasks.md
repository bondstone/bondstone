## Bondstone: the documents phase

When `.bondstone/profile.yaml` exists, tasks.md ends with the Documents phase of the template, after the Polish phase, also when the other sample phases are replaced. Its tasks come from the frontmatter of spec.md, one for each node:

- each requirement under `delivers`: tag the code that implements it, with the id that `bondstone context` gives for a requirement that is added, unless an earlier task does; then activate it once its code is tagged, so that `bondstone check --base` reports no `code.uncovered` for it, or mark it removed when its code goes, together with its capability if that is still a draft; `bondstone check --base` also reports a status that does not move along the steps of its lifecycle;
- each capability under `modifies`: update its text so that it says what was built; `bondstone check --base` reports a living spec whose tagged code changed and that the change did not update, and a capability that a finished change names under `modifies` and that did not change;
- each command under `delivers-commands`: update its reference to match the code, and move it from planned to experimental; `bondstone check --base` reports a reference whose tagged code changed and that the change did not update.

How a status moves and how code is tagged is in `.specify/extensions/bondstone/by-hand.md`. A status moves with `bondstone status <id> <status>`, which writes the views that the step made stale. Decisions are accepted by `__SPECKIT_COMMAND_BONDSTONE_FINISH__` once the user agrees, and finish is no task: it runs after the last task is ticked.
