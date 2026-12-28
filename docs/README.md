# Documentation site

This folder is a [Hugo](https://gohugo.io) site using the
[arcane-docs](https://github.com/duplicateguid/arcane-docs) theme, imported as a Hugo module. Go, Hugo and Dart Sass
are pinned in the repository's `mise.toml`. The `docs:*` tasks run Hugo through `mise exec`, which installs the pinned
versions on first use, so mise needs to be installed but not activated in your shell.

| Task | Does |
|---|---|
| `task docs:serve` | Live-reloading site, with search, at http://localhost:1313. |
| `task docs:build` | Builds into `docs/public`. Any Hugo warning fails the build. |

The `Docs` workflow (`.github/workflows/docs.yaml`) builds the site on every pull request that touches `docs/`.
It deploys to GitHub Pages on a push to `main` only when the repository is public; then set
Settings > Pages > Source to "GitHub Actions".

## A build changes go.mod

`go.mod` names no dependency, so that each build takes the theme's newest release. Hugo adds a `require` line to it
on every build and writes `go.sum` (which is ignored). Do not commit that change.

## Layout

| Path | Contents |
|---|---|
| `hugo.toml` | Site config: title, description, menu, footer, theme module import |
| `go.mod` | Module name and Go version |
| `content/_index.md` | Home page; the theme redirects it to `docs/` |
| `content/docs/` | Documentation pages, in Markdown |

## Writing pages

- Start each page with front matter holding its `title`; the theme renders the title as the page heading, so the
  Markdown starts at `##`.
- The sidebar follows the folders under `content/docs/`. A page's `weight` sets its place among its neighbours, and
  a folder becomes a sidebar section through its `_index.md`.
- Link to another page by its file, relative to the current one: `[config](config.md#targets)`.
- Link to files outside `docs/` with a full GitHub URL.

The [theme's README](https://github.com/duplicateguid/arcane-docs#readme) covers the rest: settings, shortcodes and
changing the look in one site.
