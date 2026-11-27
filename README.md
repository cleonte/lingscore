# lingscore

Shared building blocks of [golings](https://github.com/cleonte/golings),
[tflings](https://github.com/cleonte/tflings) and k8slings. Each of them used to carry its own
copy; this module holds the parts that were the same.

| Package | What it does |
|---|---|
| `watcher` | debounced file watching for `watch`; each project passes the filter for its exercise files |

Status: `v0.x`, the API may change until all three projects use it. Licensed under Apache-2.0.
