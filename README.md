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

The projects keep what is theirs: how exercises are parsed, run and tracked. This module knows
nothing of that, so it takes names and bytes, not exercise types.

Status: `v0.x`, the API may change until the projects settle. Licensed under Apache-2.0.
