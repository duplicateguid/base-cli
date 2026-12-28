---
title: "Getting started"
description: "Install base-cli and run a CLI with styled help and errors."
icon: "rocket_launch"
weight: 10
---

## Install

```sh
go get udit.ca/base-cli
```

The module lives in `projects/base-cli` and requires the Go version declared in
its `go.mod`. Its version tags carry that directory as a prefix
(`projects/base-cli/vX.Y.Z`); `go get` takes the plain version, as in
`...@vX.Y.Z`.

The import path is served by https://udit.ca/base-cli/. Versions up to v0.1.2 have
the old path, `github.com/duplicateguid/base-cli/projects/base-cli`; to move to
v0.2.0, replace it in your imports, your `go.mod` and your `-X` flags. The new path
needs Go 1.25 or newer.

## `Execute` — styled help and errors with `fang`

`basecli.Execute(ctx, root, opts...)` runs a root built by `New` through
[`charm.land/fang/v2`](https://pkg.go.dev/charm.land/fang/v2) (v2.0.1, which
shares base-cli's `charm.land/lipgloss/v2`, so a build carries a single lipgloss
major). fang restyles help and usage; base-cli keeps everything else:

| Concern | Who owns it |
|---|---|
| Help / usage layout | fang |
| `version` command and its output format | base-cli (fang's `--version` flag is disabled; `EnableVersionFlag` still opts in to cobra's) |
| `completion` command | base-cli (cobra's default is suppressed by it, as before) |
| `commands` command | base-cli — added by `New`, visible; see [The commands command](root-command/commands-command.md) |
| `man` command | base-cli — added by `Execute` (not `New`) unless the CLI has its own; hidden, writes a roff page to the command's output stream, and bypasses the Setup hook and auto-update (fang's own is disabled) |
| Error printing | base-cli's `ErrorHandler`, called exactly once |
| Exit code | the caller — `Execute` returns the command tree's error unchanged and never calls `os.Exit` |

The default error handler prints fang's styled error block on a colour
terminal, and the plain `error: <message>` line otherwise: when the error
stream is not a terminal (or `TERM=dumb`), when `NO_COLOR` is set to any value,
or when a `WithPlainFlag` flag is set. Help follows the same rules — plain
layout off a terminal and no colour under `NO_COLOR` or a plain flag.

| Option | Purpose |
|---|---|
| `WithPlainFlag(name)` | Name a boolean flag — e.g. `json` — that forces plain help and errors when set. |
| `WithoutManCommand()` | Do not add the hidden `man` command — for a CLI that ships its own man page tooling. |
| `WithErrorHandler(h)` | For a CLI that owns its error format: replace the error printer (`func(w io.Writer, styles fang.Styles, err error)`); `w` is a colour-profile writer over the root's error stream. |

A CLI with an exit-code contract maps the returned error itself and must not
print it again — see [Exit codes](root-command/exit-codes.md):

```go
os.Exit(basecli.ExitStatus(cmd.Execute, basecli.ExitUsage)) // 0 for nil
```

Shell completion (`__complete` / `__completeNoDesc`) is untouched: its output is
byte-identical to cobra's and never contains escape sequences.
