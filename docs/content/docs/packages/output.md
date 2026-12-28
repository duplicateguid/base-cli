---
title: "Output"
description: "Table and JSON output with field selection."
icon: "table_chart"
weight: 20
---

A command declares its result plus the columns a table shows by default, and
the renderer applies `--fields`, `--wide` and `--json` uniformly:

```go
var columns = []output.Column{
    {Field: "id", Kind: output.KindID},
    {Field: "name"},
    {Field: "status", Classify: classifyStatus}, // func(string) ui.OutcomeClass
    {Field: "created", Kind: output.KindTime},
}
return output.NewRenderer(cmd).Render(items, columns) // or RenderItem for one record
```

- **Table** (default): one row per item, headings derived from the field name
  (`displayName` → `DISPLAY NAME`) unless `Header` is set. `Kind` compacts a
  cell — `KindID` keeps the id's tail, `KindTime` shows an age (`3d ago`),
  `KindList` elides after three, `KindBool` is `yes`/`no`, `KindText` is capped
  at 48 runes (`MaxWidth` overrides). `--wide` disables all of that.
  `RenderItem` prints a single record as a vertical `LABEL  value` list.
- **`--json`**: the value's own JSON, one line, never reshaped by `Kind`; a
  collection stays an array.
- **`--fields a,b`**: projects both the table and the JSON down to those
  fields, in that order. A field is known when it appears in the result's
  records **or** is a JSON key of the result's element type (the struct a
  `[]T` or `*T` encodes each record from, following `encoding/json`'s tag,
  `-` and embedded-struct rules), so a valid field is accepted even on an
  empty result or when an `omitempty` key is absent from every row. A
  map-typed result has no static schema, so it is checked against its records
  plus `Renderer.KnownFields`: set that to the resource's field names to make
  `--fields` independent of which keys a response happened to carry. An
  unknown field is a usage error listing every known one (or saying there are
  none); an empty entry (a trailing comma) is ignored.
- **Colour**: headers, `Accent` columns and `Classify` outcomes are coloured
  through `ui.PaletteFor`, so a table is plain under `--json`, `NO_COLOR`, or a
  redirected stdout. Coloured and plain tables have the same layout.
- `Renderer.Now` is the clock `KindTime` ages are measured against (nil =
  `time.Now`); `output.RelativeAge` is exported for commands that want the same
  wording elsewhere.
