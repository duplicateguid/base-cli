---
title: "Pickers"
description: "Filterable selection prompts for choosing one or several items."
icon: "checklist"
weight: 40
---

`picker.Select(title, items)` and `picker.MultiSelect(title, items)` show huh
v2 pickers over `[]picker.Item{Label, Description, Value}` with type-to-filter,
returning the chosen `Value`(s). Esc/Ctrl-C returns `picker.ErrCancelled` and
an empty item list `picker.ErrNoCandidates`; confirming an empty
multi-selection is not an error (an empty slice), so the caller decides what
"chose none" means. `NO_COLOR` drops to huh's base theme, as `ui.Confirm` does. Guard every picker with
`picker.AvailableFor(cmd, stdinIsTerminal)` — false under `--no-input` or when
stdin or stdout is not a terminal — and fall back to a usage error that names
the missing argument. Pass nil for `stdinIsTerminal` to check `os.Stdin`, or
the CLI's own seam so its tests can fake a terminal.
