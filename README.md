# lingscore

Shared building blocks of [golings](https://github.com/cleonte/golings),
[tflings](https://github.com/cleonte/tflings) and [k8slings](https://github.com/cleonte/k8slings).
Each of them used to carry its own copy; this module holds the parts that were the same.

```
go get github.com/cleonte/lingscore@latest
```

| Package | What it does |
|---|---|
| `watcher` | Debounced file watching for `watch`. Each project passes the filter that says which files count as exercise files. |
| `workspace` | The parts of `init` and `update` that do not depend on a project's types: splitting and merging the text of `info.toml`, deciding what to do with an exercise file the binary has a newer version of, writing files. |
| `marker` | The `I AM NOT DONE` line: find it, check it is gone, remove it. |
| `progress` | The progress file next to `info.toml` (passes, hashes of the files as written, exercises `update` added). A project's own keys are kept through every write. |
| `style` | The terminal styles of the full-screen views (title, dim, ok, warn, error, rule). |
| `tui/checkall` | The runner behind "check every exercise": runs a function over all the exercises a few at a time, keeps the state of each for the view, and cancels. |
| `tui/resume` | Tells the terminal how to restart the full-screen view after the terminal restarts (OSC 7577, Bubble Tea v2.2.0): the same command, in the same folder. |

The projects keep what is theirs: how exercises are parsed, run and tracked. This module knows
nothing of that, so it takes names and bytes, not exercise types.

Status: `v0.x`, the API may change until the projects settle. Licensed under Apache-2.0.
