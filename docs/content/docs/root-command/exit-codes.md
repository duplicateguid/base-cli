---
title: "Exit codes"
description: "Map errors to exit codes."
icon: "logout"
weight: 60
---

A CLI whose exit status is a contract declares its own code type and returns
errors that carry one:

```go
type ExitCode int // 0 OK, 1 usage, 2 HTTP, …

type CodedError interface { // the shape of basecli.CodedError[ExitCode]
    error
    ExitCode() ExitCode
}

func main() {
    os.Exit(basecli.ExitStatus(cmd.Execute, ExitUsage))
}
```

`basecli.ExitCodeFor(err, fallback)` returns 0 for nil, the code of the first
`CodedError[C]` in `err`'s chain (via `errors.As`), and `fallback` otherwise —
`fallback` is normally the usage code, matching cobra's own flag-parsing
failures. `basecli.ExitStatus(execute, fallback)` runs `execute` and returns the
`int` to pass to `os.Exit`. A CLI without its own contract uses
`basecli.ExitCode` (`ExitOK` = 0, `ExitUsage` = 1).
