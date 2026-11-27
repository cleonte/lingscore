# Design: the manifest and progress core

Status: proposal, nothing built. Goal: stop carrying three copies of the `exercises` plumbing
without forcing the projects into one `Exercise` type.

## What is the same in golings, tflings and k8slings

| Piece | Same? |
|---|---|
| `MarkDone` and `MarkerGone`/`State` marker handling | Identical logic. Only the regex differs: `// I AM NOT DONE` (golings) vs `# I AM NOT DONE` (tflings, k8slings). |
| Progress file: write whole file atomically (temp + rename), a process-wide mutex, a damaged file reads as empty | Identical in tflings and k8slings. golings has no progress file (done = marker gone). |
| Progress file fields `done`, `originals`, `new` | Identical JSON keys in tflings and k8slings. |
| `ParseInfo`: unmarshal `[[exercises]]`, reject empty or duplicate names | Same skeleton; each project validates its own fields (modes, objective, requires, Go version). |
| `List`, `Find`, `NextPending`, `Progress`, `ProgressByTopic`, `Skipped` | Same shape, written against each project's `Exercise`. |

## What is different, and stays in each project

- Fields of an exercise: golings (`Mode`, `Nudge`, `Stronger`, `GoVersion`, `Race`, `Module`),
  tflings (`Topic`, `Objective`, `Engines`, `Requires`, `Timeout`, `Docs`), k8slings (addons, cluster).
- Progress extras: tflings `resets` and `salt`, k8slings `seeds` and `format`.
- "Done" rules: tflings and k8slings need a recorded pass plus the marker gone, and a fix exercise
  needs only the pass; golings needs only the marker gone.
- Runners, checks, availability and skip reasons.

## Proposed packages (all in lingscore, none knows a project's types)

1. `marker`: `Present(data, re)`, `Remove(path, re)` (the `MarkDone` loop, keeps file mode,
   returns `ErrNotMarked`), and the two regexes as `marker.Hash` and `marker.Slashes`.
2. `progress`: a `Store` for one folder and one file name.
   - `Update(func(*Data)) error` takes the mutex, reads, applies, writes atomically.
   - `Data` has `Done`, `Originals`, `New`, plus `Extra map[string]json.RawMessage`, so a project's
     own keys (`resets`, `salt`, `seeds`, `format`) survive a round trip and are read through typed
     helpers in that project. The JSON on disk does not change, so existing folders keep working.
3. `manifest`: `Parse[E any](data []byte, name func(E) string, validate func(E) error) ([]E, error)`
   (TOML decode, empty and duplicate names, then the project's `validate`), and `Core` with
   `Name`, `Path`, `Topic`, `Hint` that projects embed. Go-toml v2 decodes an embedded struct inline,
   so `info.toml` does not change.
4. `topics`: `ByTopic` and `Count` over a list and a `done` predicate.

## Order, one tag each, one repo at a time

1. `marker` + `progress`. Port tflings first (it has the most fields), then k8slings. golings
   needs no progress file for this step, only `marker`.
2. `manifest.Parse`, then `topics`.
3. Only if it still looks worth it: a shared `State` and `List/Find/NextPending`.

## Rules for the move

- No change to the JSON of `.golings.json`, `.tflings.json`, `.k8slings.json` or to `info.toml`.
- Each repo's existing `exercises` tests pass unchanged; add a round-trip test that a file with the
  old fields and some unknown ones is rewritten without losing any.
- k8slings' `Format` migration (`StampFormat`) stays in k8slings.
- One PR per repo per step.

## Open questions

- Is it worth giving golings a progress file (so a pass is recorded, as in the other two)? That
  changes behavior and is its own feature.
- `Extra` keeps unknown keys; is a typed generic `Store[T]` simpler? It would repeat the mutex and
  atomic write per project type unless the shared part is a function, so `Extra` is the safer start.
