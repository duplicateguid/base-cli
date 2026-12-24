---
title: "Contributing"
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

This site is a [Hugo](https://gohugo.io) site in `docs/`, using the [E25DX](https://github.com/dumindu/E25DX) theme.
Hugo and [Pagefind](https://pagefind.app) are pinned in `mise.toml`.

```sh
task docs:serve     # live-reloading site at http://localhost:1313 (no search)
task docs:build     # build to docs/public and index it for search; fails on any warning
task docs:preview   # build, then serve docs/public with search at http://localhost:1414
```

Pages are Markdown files under `docs/content/docs/`. A page appears in the sidebar once it is listed in
`docs/data/en/docs/sidebar.yml`. See `docs/README.md` for the details.
