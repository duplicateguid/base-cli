---
title: "Contributing"
description: "Run the checks, release and edit the documentation."
icon: "handshake"
weight: 20
---

The Go version is pinned in `mise.toml`. [Task](https://taskfile.dev/), run from
the repository root, runs the checks in `projects/base-cli`:

| Task | Does |
|---|---|
| `task test` | `gofmt` check, `go vet`, race tests, and an 85% statement coverage gate |
| `task build` | Compiles every package for Linux, macOS and Windows |
| `task fmt` | Formats the sources |
| `gol build projects` | `task test`, then `task build`, as CI runs them; needs [golem](https://github.com/duplicateguid/golem) |

To release, raise the root `version.yaml` and merge. CI then tags the module
`projects/base-cli/vX.Y.Z`; there are no GitHub releases.

`ui` has the lowest coverage (about 80%): the uncovered statements are the
`bubbletea` program loop and the `huh` confirm run, which need a real TTY. The
decision logic around them is covered.

## Documentation

This site is a [Hugo](https://gohugo.io) site in `docs/`, using the
[arcane-docs](https://github.com/duplicateguid/arcane-docs) theme. Go, Hugo and Dart Sass are pinned in `mise.toml`.

```sh
task docs:serve     # live-reloading site at http://localhost:1313
task docs:build     # build to docs/public; fails on any warning
```

Pages are Markdown files under `docs/content/docs/`. The sidebar follows the folders there, and each page's
`weight` sets its place. See `docs/README.md` for the details.
