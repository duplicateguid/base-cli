---
title: "Standard global flags"
description: "The output and interaction flags every CLI registers on its root."
icon: "flag"
weight: 40
---

Every base-cli-based CLI registers the same output and interaction flags on its
root, so `--json` means the same thing everywhere:

```go
root := basecli.New(basecli.Options{
    // …
    PersistentFlags: func(flags *pflag.FlagSet) {
        output.RegisterFlags(flags)      // --json, --fields, --wide
        picker.RegisterNoInputFlag(flags) // --no-input
    },
})
err := basecli.Execute(ctx, root, basecli.WithPlainFlag(output.FlagJSON))
```

| Flag | Constant | Read back with |
|---|---|---|
| `--json` | `output.FlagJSON` | `output.NewRenderer(cmd)`, `output.JSONRequested(cmd)` |
| `--fields a,b` | `output.FlagFields` | `output.NewRenderer(cmd)` (`output.ParseFields` for the raw value) |
| `--wide` | `output.FlagWide` | `output.NewRenderer(cmd)` |
| `--no-input` | `picker.FlagNoInput` | `picker.NoInput(cmd)`, `picker.AvailableFor(cmd, stdinIsTerminal)` |
