---
title: "The commands command"
description: "Print the whole visible command tree in one call, as text or JSON."
icon: "account_tree"
weight: 30
---

`<cli> commands` prints the whole visible command tree in one call, so a user
or an agent does not have to run `-h` on each subcommand in turn:

```
$ examplectl commands rooms --flags   # abridged
examplectl rooms  Manage rooms
│       --fields string              comma-separated fields to show, … [persistent]
│       --json                       emit machine-readable JSON instead of a table [persistent]
├── create      Create a room
│           --title string           the room's title (required) [required]
└── list        List rooms
            --type string            only rooms of this type: group or direct
```

- Each line is a command name and its `Short`, aligned and box-drawn; the
  colours come from `ui.PaletteFor`, so output is plain off a terminal or under
  `NO_COLOR`.
- `--flags` lists each command's own flags beneath it. Persistent flags in
  effect at the top of the tree — its own and every inherited global flag —
  are listed once, under the top command.
- A command path (`examplectl commands rooms leave`, aliases accepted) narrows
  the output to that subtree; an unknown path is a plain error, so it maps to
  the usage exit code. The path completes in the shell.
- Hidden commands and hidden flags are left out, as are cobra's `help`
  command, `help` flag and `__complete` plumbing. `commands` bypasses the
  Setup hook and the auto-update check, like `man`.
- `--json` (declared on the command itself, so it works whether or not the CLI
  registers the standard output flags) emits one compact JSON line.

The tree is built by `basecli.BuildCommandTree(cmd)`, a pure walk that returns
a `CommandTree`; `basecli.RenderCommandTree(w, palette, tree, withFlags)` is the
text renderer. The JSON schema is a stable contract — `schemaVersion`
(`basecli.CommandsSchemaVersion`, currently `1`) changes only on an
incompatible change, never for an added field. Every key is always present;
lists are `[]`, never `null`.

| Object | Key | Meaning |
|---|---|---|
| top | `schemaVersion` | Schema version of the document. |
| top | `persistentFlags` | Every persistent flag in effect at the top command (its own and inherited), sorted by name, each with `persistent: true`. |
| command | `name`, `path` | Command name and full command path (`examplectl rooms leave`). |
| command | `aliases` | cobra aliases. |
| command | `short`, `long`, `example` | Help text as declared. |
| command | `usage` | cobra's use line (`examplectl rooms leave [room] [flags]`). |
| command | `args` | The part of `Use` after the name (`[room]`). |
| command | `deprecated` | cobra's deprecation message, or `""`. |
| command | `dynamicCompletion` | `true` when the command has a `ValidArgsFunction`. |
| command | `flags` | The command's own flags. On the top command, only its non-persistent ones. |
| command | `subcommands` | Visible child commands, recursively. |
| flag | `name`, `shorthand`, `type`, `default`, `usage` | As declared on the pflag (`default` is its string form). |
| flag | `required` | Marked with `MarkFlagRequired`. |
| flag | `persistent` | Inherited by subcommands. |
| flag | `dynamicCompletion` | `true` when a completion function is registered for the flag. |
