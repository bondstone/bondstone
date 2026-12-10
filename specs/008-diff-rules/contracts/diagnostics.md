# Contract: the texts of diff rules

The requirements fix when a diff rule reports, where, at which severity and with which `files`; the references show some texts. This file fixes the words they leave open. No text names a methodology: rules, selectors, links and ids come from the configuration and the documents. `<sel>` is a selector as written, in flow YAML, such as `{role: change}`.

## The files of a violation on the change

`<set-off>` names the first three set-off files, in the order of their paths, and how many others did:

| Files | `<set-off>` |
| --- | --- |
| 1 | `src/a.py set the rule off` |
| 2 | `src/a.py and src/b.py set the rule off` |
| 3 | `src/a.py, src/b.py and src/c.py set the rule off` |
| 4 | `src/a.py, src/b.py, src/c.py and 1 more file set the rule off` |
| n > 4 | `src/a.py, src/b.py, src/c.py and <n-3> more files set the rule off` |

`files` in JSON always lists every one.

## Messages

Each message ends without a full stop, as every message does.

| Requirement | Place | Message |
| --- | --- | --- |
| `changed`, none | change | `<set-off>, and no node that matches <sel> changed, where at least <min> must` |
| `changed`, too few | change | `<set-off>, and <k> nodes that match <sel> changed, where at least <min> must` (`1 node that matches` for one) |
| `changed`, too many | change | `<set-off>, and <k> nodes that match <sel> changed, where at most <max> may` |
| `exists`, none | change | `<set-off>, and no node that matches <sel> exists, where at least <min> must` |
| `exists`, too few | change | `<set-off>, and <k> nodes that match <sel> exist, where at least <min> must` (`1 node that matches <sel> exists` for one) |
| `exists`, too many | change | `<set-off>, and <k> nodes that match <sel> exist, where at most <max> may` |
| `traced`, on a document | the document | `<id> is traced from code that changed in <files>, and did not change` |
| `traced`, with `min` | change | `<set-off>, and <k> documents that are traced from the changed code and match <sel> changed, where at least <min> must` (`no document that is traced … changed`, `1 document that is traced … changed`) |
| `linked` | the named node | `<id> is named under <link> by <ids>, which changed, and did not change` |
| `any` | change | `<set-off>, and none of the <n> requirements under any holds` |

`<files>` in a `traced` message lists the code files that trace to the document as `<set-off>` lists files, without ` set the rule off`: `src/a.py`, `src/a.py and src/b.py`, `src/a.py, src/b.py, src/c.py and 2 more files`. `<ids>` lists the ids of the changed nodes that name it, sorted, joined with `, ` and ` and `; a deleted one is named as the base had it. `<link>` is the name the requirement wrote, a link or an inverse.

## Hints

The rule's `hint`, filled in as REQ-RUL-018 says. Without one, the default hint of every rule, with the subject `the change` for a violation on the change:

```text
Make the change satisfy <rule>: <description> Run bondstone explain <rule> to see what it asks.
```

and the id of the node for a violation on a node. No diff rule's violation has a fix unless the rule has one, and then only on a node, since a placeholder needs a node (REQ-CFG-039).

## Text output

```text
change: <severity> <rule>: <message> Hint: <hint>
```

Before every line that has a file, sorted among themselves by rule, then message.

## Configuration errors

### REQ-CFG-039

Placeholders of a diff rule's hint or fix that a requirement does not give, at the hint or the fix:

| Case | Message |
| --- | --- |
| `changed`, `exists`, `any`, `traced` with `min` | `the <hint\|fix> of <rule> uses {<p>}, and a violation of <asks> can lie on the change as a whole, which gives no placeholder; expected no placeholders` |
| `traced` without `min`, `{link}` or another that only a node rule's requirement gives | `the <hint\|fix> of <rule> uses {<p>}, which <asks> does not give; expected no placeholders but <allowed>` |
| a list of requirements | as for node rules: `…, which the requirement <asks> does not give; expected no placeholders but <allowed>` |

`<asks>` is `changed`, `exists`, `any`, `traced with min`, `traced` or `linked`; `<allowed>` the placeholders every requirement gives, as `{node}, {document}, {file} and {status}`.

### REQ-CFG-040

| Case | Place | Message |
| --- | --- | --- |
| `changed` or `exists` with `max` and no `min` below 1 | `max` | as for `link` and `items` now: `<subject> has max <n> and no min, which is 1 unless given; expected max at least 1, or min: 0, which allows none` |
| `changed` or `exists` with `min` above `max` | `min` | `<subject> has min <n> above max <m>; expected min at most max` |
| `traced` of item types only | `traced` | `<subject> traces <types>, which are item types; expected a document type, since a traced item stands for its document` |
| `base` inside `base` | the inner `base` | `base in <subject> is inside a base; expected base only in a selector that is not itself under base` |

## Explanations

No built-in check is added, so `TestEveryCheckIsExplained` holds as it is. `TestEveryDiagnosticHasAHint` covers the new scripts as it does every script.
