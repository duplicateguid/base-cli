---
title: "Shell completion helpers"
description: "Dynamic and fixed completion candidates."
icon: "keyboard_tab"
weight: 50
---

For dynamic completion (candidates fetched from an API or a cache), wrap the
function with `basecli.SilentCompletion(timeout, fn)`: `fn` gets a context
bounded by `timeout` (`DefaultCompletionTimeout`, 2s, when zero) and derived
from the command's, and a panic resolves to "no candidates". The function
itself must return nil on any error and never write to stdout/stderr — a
completion that prints corrupts the user's shell line.

`basecli.StaticCompletion(values...)` completes a fixed enum by prefix.
`basecli.RegisterCompletions(root, regs)` wires a table of
`CompletionRegistration{Path, Flags, ValidArgs}` onto the assembled tree —
call it from `Options.Configure` — skipping any path or flag that no longer
exists rather than panicking. `basecli.FindCommand(root, path)` is the lookup it
uses.

```go
Configure: func(root *cobra.Command) {
    basecli.RegisterCompletions(root, []basecli.CompletionRegistration{
        {Path: []string{"items", "get"}, ValidArgs: basecli.SilentCompletion(0, completeItemID)},
        {Path: []string{"items", "list"}, Flags: []basecli.FlagCompletion{
            {Flag: "status", Func: basecli.StaticCompletion("healthy", "degraded", "failed")},
        }},
    })
},
```
