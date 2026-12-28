---
title: "Self-update"
description: "UpdateOptions and the release asset names to publish."
icon: "system_update_alt"
weight: 20
---

`base-cli/updater` is about binary replacement. Folding cobra into it would force
every consumer to depend on cobra just to self-update. The root package depends on
`updater`; the reverse must never be true. It shells out to `gh` to query and
download GitHub releases, naming the host on every call.

## `UpdateOptions`

| Field | Type | Default | Purpose |
|---|---|---|---|
| `Disabled` | `bool` | `false` | Turn off auto-update and omit the `update` command. |
| `Repo` | `string` | none (required) | Release source repository, `owner/repo`. Required unless `Disabled` is set or `Updater` is substituted; otherwise every command that runs the root's `PersistentPreRunE` fails with `ErrRepoRequired` (one that overrides that hook, and help, do not). |
| `Host` | `string` | `github.com` | GitHub host that serves `Repo`; set it for GitHub Enterprise. `GH_HOST` and the hosts `gh` is logged in to do not change it. Ignored when `Updater` is substituted. |
| `BinaryName` | `string` | `Options.Use` | Release asset / state-dir name. |
| `StateDirEnv` | `string` | `""` | Env var consulted before `XDG_CONFIG_HOME`. |
| `StateDirEnvIsFilePath` | `bool` | `false` | Treat that env var's value as a file and use its parent directory. |
| `StateDir` | `func() string` | derived | Replaces the derivation outright. |
| `CompletionDest` | `func() string` | `~/.config/<binary>.completion` | Where generated bash completion is written. |
| `Exempt` | `Exemption` | `DefaultUpdateExempt` | Commands that must not trigger an update check. |
| `UseReleaseVersion` | `bool` | `false` | Compare `BuildInfo.ReleaseVersion` rather than `Version`. |
| `Updater` | `Updater` | `updater`-backed | Substitute implementation (tests, custom transport). |
| `Executable`, `Reexec` | funcs | `os.Executable`, `updater.Reexec` | Process-replacement seams. |
| `NonFatalFailure` | `bool` | `false` | When set, a failed on-demand `update` is reported as `update failed: <reason>` on stderr and the command exits `0` instead of returning the error. For CLIs whose exit contract predates base-cli. |

A build whose compared version is `dev` (nothing stamped) never self-updates:
`update` says so without querying GitHub.

## Release assets

An update downloads one asset from the release, chosen by the running binary's
`GOOS` and `GOARCH`. `<name>` is `UpdateOptions.BinaryName`.

| OS / arch | Asset name |
|---|---|
| linux/amd64 | `<name>` |
| linux, any other arch (`arm64`, `arm`, `386`, …) | `<name>-linux-<arch>` |
| darwin, every arch (`amd64`, `arm64`) | `<name>-darwin-<arch>` |
| windows/amd64 | `<name>.exe` |
| windows, any other arch (`arm64`, `386`, …) | `<name>-windows-<arch>.exe` |
| any other OS, every arch | `<name>-<os>-<arch>` |

Publish an asset for each platform you support. When the release has none for a
platform, the download fails and the installed binary is left as it is.
