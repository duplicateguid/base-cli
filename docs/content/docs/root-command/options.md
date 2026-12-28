---
title: "The Options surface"
description: "Every field of Options, the setup hook and exempt commands."
icon: "tune"
weight: 10
---

| Field | Type | Default | Purpose |
|---|---|---|---|
| `Use` | `string` | — | Binary name (cobra `Use`). |
| `Short`, `Long` | `string` | — | Root help text. |
| `Build` | `BuildInfo` | ldflag vars | Version identity; empty fields fall back to the package-level ldflag variables. |
| `Setup` | `Hook` | zero (no-op) | Extension point for config loading / credential resolution. |
| `Update` | `UpdateOptions` | see below | Self-update behaviour and the `updater` adapter. |
| `Commands` | `[]*cobra.Command` | `nil` | The CLI's own commands. |
| `PersistentFlags` | `func(*pflag.FlagSet)` | `nil` | Registers global flags on the root. |
| `Out`, `Err` | `io.Writer` | `os.Stdout` / `os.Stderr` | Output streams. |
| `VersionLine` | `func(name string, b BuildInfo) string` | `"<name> <version> (commit: <sha>, built: <date>)"` | Renders the `version` output. |
| `OmitVersionCommand` | `bool` | `false` | Suppress the built-in `version`. |
| `OmitCompletionCommand` | `bool` | `false` | Suppress the built-in `completion`. |
| `OmitUpdateCommand` | `bool` | `false` | Suppress the built-in `update`. |
| `OmitCommandsCommand` | `bool` | `false` | Suppress the built-in [`commands`](commands-command.md). |
| `EnableVersionFlag` | `bool` | `false` | Also set cobra's root `Version`, which adds `--version`. |
| `Configure` | `func(root *cobra.Command)` | `nil` | Final escape hatch over the assembled root. |

## `Hook` — the setup extension point

Not every CLI has a config-load step, so this is an extension point rather than
an assumption. A nil `Run` is a no-op.

| Field | Type | Purpose |
|---|---|---|
| `Run` | `func(cmd *cobra.Command, args []string) error` | Startup work, invoked from `PersistentPreRunE`. |
| `Exempt` | `Exemption` | Commands that must work without it (`init`, `config`, …). A zero `Exemption` runs the hook for every command. |
| `BeforeUpdate` | `bool` | Run the hook ahead of the auto-update check. Default is after, so a CLI with missing config still self-updates. |

## `Exemption`

The exempt-command sets differ between CLIs, so they
are data rather than a constant.

```go
type Exemption struct {
    Commands []string                 // exempt command names
    AnyDepth bool                     // match at any depth, not just top level
    Func     func(*cobra.Command) bool // replaces the above entirely
}
```

The default match is by **top-level** command name: the tree is walked upward
and only direct children of the root count, so a nested `item update` does not
inherit the exemption of the top-level self-`update`. `Func` is the escape hatch
for order-dependent rules a flat name set cannot express.
