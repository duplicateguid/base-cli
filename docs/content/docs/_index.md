---
title: "Overview"
description: "What base-cli gives a Go CLI, and where to go next."
icon: "home"
weight: 1
---

`base-cli` is shared cobra/updater scaffolding for Go CLIs. It
holds the wiring every CLI would otherwise hand-copy — root construction, the
auto-update `PersistentPreRunE` hook, the `version` / `completion` / `update` /
`commands` commands (plus a hidden `man`), the build-time version variables, the `updater` adapter,
and [fang](https://github.com/charmbracelet/fang)-styled help and errors —
behind two calls:

```go
root := basecli.New(basecli.Options{
    Use:   "mytool",
    Short: "…",
    Update: basecli.UpdateOptions{Repo: "owner/mytool"}, // required for self-update
})
if err := basecli.Execute(context.Background(), root); err != nil {
    os.Exit(1) // the error has already been printed; see "Exit codes"
}
```

## What it gives you

- `basecli.New` builds the root command from `Options`. `basecli.Execute` runs it with fang-styled help
  and errors and returns the error, which your `main` turns into an [exit code](root-command/exit-codes.md).
- [Self-update](root-command/self-update.md) checks GitHub releases through `gh`, replaces the binary and re-executes it.
- [Sub-packages](packages/_index.md) give strict typed config, table and `--json` output, pickers, preflight
  checks and a shared palette.
- Styles and spinners turn plain off a terminal or under `NO_COLOR`, and confirmation prompts refuse to
  run without a terminal.

## Where to go next

| Page | Read it to |
| --- | --- |
| [Getting started](getting-started.md) | add base-cli to a CLI and run it with styled help and errors |
| [The Options surface](root-command/options.md) | see every field of `Options`, the setup hook and exemptions |
| [Self-update](root-command/self-update.md) | configure release checks and publish the right assets |
| [The commands command](root-command/commands-command.md) | print the whole command tree |
| [Sub-packages](packages/_index.md) | find configuration, output, pickers, preflight and the UI helpers |
| [Exit codes](root-command/exit-codes.md) | map errors to exit codes |
| [Contributing](project/contributing.md) | build and test base-cli |
