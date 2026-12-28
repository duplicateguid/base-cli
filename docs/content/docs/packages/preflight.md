---
title: "Preflight"
description: "Check the external tools a command needs before it runs."
icon: "fact_check"
weight: 50
---

Checks that the external tools a command shells out to (`gh`, `kubectl`, …) are
installed and within a supported version range **before** the command runs. It is
self-contained and has no dependency on any CLI built on it.

```go
// 1. A table of tools — probe, version regexp, semver range, per-OS fix hints.
var tools = []preflight.Tool{{
    Name: "gh", Version: []string{"--version"}, Pattern: `gh version (\d+\.\d+\.\d+)`,
    Range: ">=2.40.0", Health: []string{"auth", "status"}, HealthHint: "gh auth login",
    Hints: preflight.Hints{Windows: "winget install GitHub.cli", Darwin: "brew install gh", Linux: "see https://cli.github.com"},
}, {Name: "flux", Optional: true /* … */}}

// 2. Declare what each command needs (inherited by its subcommands).
preflight.Require(clusterCmd, "gh", "kubectl")

// 3. Check from base-cli's Setup hook.
Setup: basecli.Hook{
    Run: func(cmd *cobra.Command, _ []string) error {
        return preflight.Check(cmd.Context(), cmd, preflight.Options{
            Checker: &preflight.Checker{Tools: tools, CacheDir: cacheDir},
            Exempt:  func(c *cobra.Command) bool { return c.Name() == "version" },
            SkipEnv: "MYTOOL_SKIP_PREFLIGHT",
        })
    },
}
```

- **Statuses** (`Result.Status`): `InRange`, `OutOfRange`, `Missing`,
  `Unrecognized` (ran, output had no parsable version — only when a `Range` is set; a range-less tool just needs to be present), `Unverifiable` (found, but
  the probe could not run). Only `Missing` and `OutOfRange` of a non-`Optional`
  tool are *blocking*; the other two only warn.
- **Local** runs print `⚠️  preflight: <tool> not found` followed by
  `   → <fix hint for runtime.GOOS>` and continue.
- **`CI` set** (any value other than empty/`0`/`false`/`no`/`off`): `Check`
  returns a `*preflight.Error` listing every blocking tool and its hint. The CLI
  maps it to its own exit code with `errors.As` (for example, exit code 3). Warnings are
  still printed.
- `Tool.Health` is an optional argv run once the version is in range (e.g.
  `gh auth status`); a failure is a warning on an otherwise in-range tool.
- **24 h pass cache**: a clean pass is stored in `<CacheDir>/preflight-pass.json`
  keyed by tool + resolved path + binary mtime + range, so upgrading or moving the
  binary re-probes. An empty `CacheDir` disables caching; a cache that cannot be
  written is ignored.
- `Checker.CheckAll(ctx, names...)` returns the raw `[]Result` (all tools when no
  names are given) — what a `doctor` command renders.
- Everything environmental is injectable on `Checker`/`Options` for hermetic
  tests: `LookPath`, `Runner`, `GOOS`, `Now`, `Mtime`, `Getenv`, `Out`.
- Exempt `version`, `help`, `completion`, `config` and `doctor` through
  `Options.Exempt`; `Options.SkipEnv` names an escape-hatch environment variable.
