---
title: "Sub-packages"
description: "What each package beside the root package is for."
icon: "inventory_2"
weight: 30
---

Each one is a separate Go package, so a CLI imports the ones it uses.

- **`base-cli/ui`** — the shared presentation layer. `Styles` (lipgloss v2) that
  degrade to plain text off a TTY or when `NO_COLOR` is set, `Confirm` (huh v2)
  that refuses to prompt in CI and drops to huh's base theme under `NO_COLOR`,
  and `RunWithSpinner` (bubbletea/bubbles v2) that skips the animation when
  output is redirected or `NO_COLOR` is set. The `NO_COLOR` check is `base-cli`'s
  own (`ui.NoColor`/`ui.Plain`): lipgloss renders escape sequences from a
  `lipgloss.Style` regardless of the environment, and strips them only when
  output goes through one of its colour-profile writers. `ui`'s `--json` signal
  is an explicit argument — `PaletteFor(w, machineOutput)` and
  `ProgressLineFor(w, quiet)`, normally fed by `output.JSONRequested(cmd)`;
  `Execute`'s `WithPlainFlag` covers [help and errors](../getting-started.md#execute--styled-help-and-errors-with-fang). `ui` also holds the
  [colour palette](ui.md#the-colour-palette--uipalette) and the
  [progress line](ui.md#progress--uiprogressline).
- **`base-cli/output`** — [table / `--json` / `--fields` / `--wide`
  rendering](output.md).
- **`base-cli/picker`** — [filterable huh pickers and `--no-input`](picker.md).
- **`base-cli/preflight`** — [dependency checks](preflight.md):
  per-command tool requirements, version ranges, OS-specific fix hints.
- **`base-cli/flagval`** — `flagval.Bool(cmd, name)` / `flagval.String(cmd, name)`
  read a flag, treating an unregistered one as its zero value, so a helper can
  read a global flag without caring which command it runs under.
- **`base-cli/updater`** — release checks, binary replacement and re-exec.
- **`base-cli/config`** — the optional [strict typed config
  loader](configuration.md) behind `Setup`.
- **`base-cli/schema`** — `schema.For[T]()` derives the JSON Schema of a
  [config file](configuration.md) from its Go type.
