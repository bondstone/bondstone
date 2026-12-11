---
id: BUG-001
type: bug
title: A second gen deletes a view that changed in case
status: fixed
date: 2026-12-11
cause: wrong
delivers: [REQ-VEW-009]
modifies: [CAP-views]
---

## Symptom

On a file system that ignores case, as on macOS and Windows, a view whose file changed only in case, such as `docs/adr/readme.md` that is now `docs/adr/README.md`, is written by `bondstone gen`, and then deleted by the next `bondstone gen`, which writes `deleted docs/adr/readme.md` while the rename is not committed yet. `bondstone check` reports the old name as `view.orphan` in the meantime. The view was expected to stay, with nothing to delete.

## Reproduction

In a repository that commits a generated `docs/adr/readme.md` naming the view `adr/decision-log` of the pack `adr`, on a file system that ignores case, run `bondstone gen` twice. The first deletes `docs/adr/readme.md` and writes `docs/adr/README.md`; the second writes `deleted docs/adr/readme.md (view adr/decision-log)` and leaves `docs/adr/` empty. git still lists `docs/adr/readme.md`, which names the view's new file there, whose first line names a view. The scenario *The old name of a file that changed in case* of REQ-VEW-009 reproduces it on macOS and Windows, and on NTFS under WSL.
