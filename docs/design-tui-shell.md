# Design: the full-screen view (TUI) shell

Status: proposal, nothing built. The five styles are already shared (`style`, v0.4.1). This note
is about the rest of the `tui` packages of golings, tflings and k8slings.

## What the three have in common

All three are one Bubble Tea v2 `Model` with the same parts:

- `Config`: `InfoFile`, `Changes <-chan []string`, `Run`, `Source`, `Root`, `Solutions`, `Editor`,
  `NewExercises`.
- `status` (starting, running, finished, all done, nothing to run, error) and `mode`
  (result, hint, solution, confirm solution, confirm reset, check, list; golings also has full).
- The same fields: `width`, `height`, `scroll`, `notice`, `done`, `total`, `skipped`, `topic`,
  `exercise`, `pinned`, a `list.Model`, the check-all state (`checkID`, `checkCtx`, `checkCancel`,
  `checkItems`, `checkNext`, `checkActive`), and the run state (`runID`, `cancel`, `result`, `runErr`).
- The same keys: `h` hint, `s` solution, `r` reset, `e` edit, `n` next, `c` check all, `g` run
  again, `l` list, `f` full output, scrolling, `q` quit. A run that was cancelled by a newer save
  is ignored through the run id.
- The same screen: header (title, `done/total (%)`, topic, "N new exercises: run update"), a rule,
  a body of lines cut to the screen and scrolled, and a one-line footer of key help.

## How alike the copies are (after normalising the project names)

| File | tflings vs k8slings | golings |
|---|---|---|
| `list.go` (golings: `jump.go`) | 2 of 119 lines differ | about 60 differ |
| `check.go` | 4 of 177 | differs more (has `next`, `skipReason`) |
| `view.go` | 60 of 231 | the view is inside `tui.go` |
| `tui.go` | 150 of 550 | about 520 differ |

So tflings and k8slings are one program with different nouns; golings has drifted more.

## What differs, and must stay in each project

- Exercise, result and "can this machine run it" types; how a run, a hint and a solution are
  produced; how a failure is drawn (Go compiler diagnostics vs `terraform plan` output vs `kubectl`).
- golings: three hint levels, the `full` mode for shortened race reports and panics.
- tflings: `tflings tf` stamp polling, the "skipped (see doctor)" header, the reset warning.
- k8slings: `scheduleFixRecheck`, add-on and cluster skips, the reset warning.

## Proposal

A new package `tui` in lingscore, written in steps that each leave the three projects working.
It would be generic over the project's types and take what differs through one interface, so that
lingscore never imports a project:

```go
// Exercise is what the view needs to know about one exercise.
type Exercise interface {
    Name() string
    Topic() string
    File() string // what the learner edits
    Done() bool
}

// Backend is everything that differs between the projects.
type Backend[E Exercise, R any] interface {
    List() ([]E, error)                       // in course order
    SkipReason(E) string                      // "" when this machine can run it
    Run(ctx context.Context, e E) (R, error)  // must give up when ctx is cancelled
    Passed(R, error) bool
    ResultLines(R, error, width int) []string // how a run or failure is drawn
    HintLines(E, level int) []string
    SolutionLines(E) ([]string, error)
    Reset(E) (file string, err error)
}
```

The projects' exercise structs have fields (`ex.Name`), not methods, so each project needs a
small wrapper type (about 15 lines) that implements `Exercise`.

### Steps, smallest and safest first

1. `tui/jumplist`: the list of exercises with its marks (`·`, `•`, `✔`), the filter, and the
   delegate. Generic over `Exercise`. tflings and k8slings are identical here, so this step
   proves the approach before anything bigger moves.
2. `tui/checkall`: the "check every exercise" runner (concurrency limit, ids that make stale results
   harmless, the summary lines). Same story: almost identical in tflings and k8slings.
3. `tui/screen`: the pure parts of `view.go`: `available`, `maxScroll`, cutting lines to the
   screen, `wrap`, the footer builder (a list of keys that drops "↑↓ scroll" when too wide).
4. `tui/shell`: the `Model` itself, the key handling, the run loop (start, cancel, ignore stale
   results, wait for changes), driven by a `Backend`. Hooks for the extras (tflings' `tf` polling,
   k8slings' fix recheck, golings' full mode): an optional `Extension` with `OnKey`, `OnTick`,
   `ExtraMode`.

After step 4 each project's `tui` package shrinks to its `Backend`, its wrappers, its result and
failure drawing, and its extension.

## Risks and costs

- Generics in a Bubble Tea model make errors harder to read, and `Update` has to type-switch on
  message types owned by lingscore plus the extension's own.
- The tests of the three projects (`keys_test.go`, `tui_test.go`, `check_test.go`, `jump_test.go`)
  are triplicated and drive the model with messages. They should move with the code, so that
  lingscore holds them once, and each project keeps only tests of its backend.
- golings' drift is real: bringing it to the shared behavior changes its screen slightly (hint
  levels would become a backend feature, not a shell one).
- lingscore gains heavy dependencies (`bubbletea`, `bubbles`, `lipgloss`), which all three
  consumers already have at the same major version.
- Every step is a tag in lingscore and three PRs, as before. Steps 1 and 2 are cheap; step 4 is the
  large one and could take several sessions.

## Recommendation

Do steps 1 and 2 (tflings and k8slings first, then golings), look at how much code left each
project, and decide on steps 3 and 4 only then. If step 1 needs more than a thin wrapper per
project, stop: the shell is not worth sharing.

## Open questions

- Should golings move to the shared shell at all, or stay as it is? It has the most drift and
  the most extras. Sharing only with tflings and k8slings is possible: the module would then be
  `lingscore/tui` for two users.
- Do the three keep the same key bindings forever? A `Keys` struct in `Config` would let them
  differ without forking.
