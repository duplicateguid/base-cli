---
title: "Palette and progress"
description: "The shared colour palette and the progress line."
icon: "palette"
weight: 30
---

## The colour palette — `ui.Palette`

`ui.PaletteFor(w, machineOutput)` returns the shared palette — `Header`, `Dim`,
`Success`, `Warn`, `Fail`, `Notice`, `Accent` — or a plain, no-op one when
`machineOutput` is set (`--json`), `NO_COLOR` is set, `w` is not a terminal, or
the terminal has no colour. `Palette.Enabled()` says which you got, and
`Palette.Outcome(class)` maps an `OutcomeClass` (`OutcomeNeutral`,
`OutcomeSuccess`, `OutcomeWarn`, `OutcomeFail`) to its style. Use the palette
rather than ad-hoc lipgloss colours so every CLI shares one colour language.

## Progress — `ui.ProgressLine`

`ui.ProgressLineFor(cmd.ErrOrStderr(), output.JSONRequested(cmd))` reports a
long-running step on stderr: on a terminal `Update` rewrites a single line in
place; otherwise each update is its own line. Under `--json` off a terminal it
returns nil — every method is nil-safe — so a captured stderr stays clean.
`Done(msg)` replaces the line with a final summary; `Clear()` erases it before
an error is printed. `TTY()` lets a caller throttle its updates when they are
not rewritten in place. Write errors are ignored: progress is advisory.
