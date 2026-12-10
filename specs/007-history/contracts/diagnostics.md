# Contract: the checks of history

The texts of the five checks that this build adds. The requirements fix when each fires, its severity and its place; this file fixes the words they leave open. No text names a methodology: statuses, types, fields and ids come from the configuration and the documents. `<id>` is the node's id, `<type>` its type's name as a document may state it.

## Explanations (REQ-OUT-005)

Every `Fires` text starts with `In a check against a base, …`, so that `explain` and `rules` say that only such a check runs it.

| Check | Severity | Fires | Fix |
| --- | --- | --- | --- |
| `history.new-status` | error | In a check against a base, when a node that the base does not have is in a status that its lifecycle does not allow for new ones. | Give the node one of the statuses allowed for new ones, and let it reach its status through the steps of its lifecycle. |
| `history.step` | error | In a check against a base, when a node's status moved in a way that no chain of steps of its lifecycle allows. | Restore the status it had at the base, or move it only along the steps of its lifecycle. |
| `history.immutable` | error | In a check against a base, when a document that was immutable in its status at the base changed, beyond the fields its type allows, was deleted, or got another id. | Restore the document as it was at the base, and replace it with a new one that supersedes it where its type allows that. |
| `history.deleted` | warn | In a check against a base, when a node is deleted whose lifecycle has steps and whose status at the base still has a next step. A lifecycle without steps names no step that retires a node, so deleting one of its nodes is not reported. | Restore the node and move it along a step of its lifecycle instead, or leave the warning when it should go without a trace. |
| `history.unreadable-base` | info | In a check against a base, when the current configuration cannot read a node's version at the base, so its status steps and immutability are not checked. | Nothing, when the change renamed a status or a type on purpose; otherwise, correct the change. |

## Diagnostics

### `history.new-status`

- Message: `<id> is new and <status>, and a new <type> may only be <allowed>` — `<allowed>` the allowed statuses joined by `, ` and ` or `.
- Hint: `Give <id> one of the statuses <allowed>; it reaches <status> through the steps of its lifecycle in a later change.`

### `history.step`

- Message: `<id> was <base> at the base and is <status> now, which no steps of its lifecycle lead to; from <base> it may move to <next>` — `<next>` the statuses of `steps` from `<base>`, or, when there are none, `…; <base> is final` instead of the clause after the semicolon.
- Hint: `Restore the status <base> of <id>, or move it only along the steps of its lifecycle.`

### `history.immutable`

- Message: `<id> was <base status> at the base and <what>; only <allowed fields> may change in that status`, where `<what>` is one of:
  - `its <key> changed`, `its <key> was added`, `its <key> was removed`;
  - `it had the id <base id> at the base` (the key is `id`);
  - `its body changed`;
  - `<companion path> changed`, `<companion path> was added`, `<companion path> was deleted`;
  - `it is deleted` (the place is the base file; the clause after the semicolon is left out).
- Hint, for a supersedable type: `Restore <id> as it was at the base, and record the new choice as a new <type> that supersedes it.` For any other type: `Restore <id> as it was at the base.`

### `history.deleted`

- Message: `<id> was <status> at the base and is deleted, which skips the step that would retire it`.
- Hint: `Restore <id> and move it to <next> instead of deleting it, or leave the warning if it should go without a trace.` — `<next>` the statuses of `steps` from `<status>`, joined with ` or `.

### `history.unreadable-base`

- Message: `<id> is not compared with its base: <reason>` — `<reason>` the message of the base read's first `document.*` diagnostic at that file, such as `the file is not UTF-8`, or `the status <raw> at the base is no status of <type>`.
- Hint: `Nothing to do when the change renamed a status or a type of <type> on purpose; the steps and immutability of <id> are checked again from the next change on.`

## In the references

The examples of `docs/cli/CMD-check.md` are written with these texts: the hint of `history.immutable` names no command, since no command that supersedes a document exists yet, and that of `history.deleted` names the next statuses of the lifecycle.
