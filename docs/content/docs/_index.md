---
title: "Overview"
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
  and errors, and maps the result to an [exit code](exit-codes.md).
- [Self-update](self-update.md) checks GitHub releases through `gh`, replaces the binary and re-executes it.
- [Sub-packages](packages.md) give strict typed config, table and `--json` output, pickers, preflight
  checks and a shared palette.
- Styles, spinners and prompts degrade to plain text off a terminal, under `NO_COLOR`, in CI, or when
  `--json` is asked for.

## Where to go next

| Page | Read it to |
| --- | --- |
| [Getting started](getting-started.md) | add base-cli to a CLI and run it with styled help and errors |
| [The Options surface](options.md) | see every field of `Options`, the setup hook and exemptions |
| [Self-update](self-update.md) | configure release checks and publish the right assets |
| [The commands command](commands-command.md) | print the whole command tree |
| [Sub-packages](packages.md) | find configuration, output, pickers, preflight and the UI helpers |
| [Exit codes](exit-codes.md) | map errors to exit codes |
| [Contributing](contributing.md) | build and test base-cli |
