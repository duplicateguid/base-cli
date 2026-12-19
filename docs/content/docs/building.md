---
title: "Building and dependencies"
---

## Build-time variables

Stamp either the package-level variables or `Options.Build`:

```
-X github.com/duplicateguid/base-cli/projects/base-cli.Version=<semver>
-X github.com/duplicateguid/base-cli/projects/base-cli.GitCommit=<short-sha>
-X github.com/duplicateguid/base-cli/projects/base-cli.BuildDate=<YYYY-MM-DD>
-X github.com/duplicateguid/base-cli/projects/base-cli.ReleaseVersion=<release-semver>
```

`ReleaseVersion` is the containing multi-CLI release, which may differ from the
per-CLI `Version`. It is optional and falls back to `Version`.

## Dependency note — the charm v2 module paths

The charm v2 modules are **not** at `github.com/charmbracelet/...`. At v2 they
declare themselves as `charm.land/<name>/v2`, and the old path resolves to the
v1.1.0 line from March 2025 while reporting itself current. Import
`charm.land/lipgloss/v2`, `charm.land/bubbletea/v2`, `charm.land/bubbles/v2` and
`charm.land/huh/v2`.
