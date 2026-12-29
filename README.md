# base-cli

<p align="center">
  <a href="https://github.com/duplicateguid/base-cli/tree/golem-stats"><img src="https://github.com/duplicateguid/base-cli/raw/golem-stats/stats.svg" alt="Builds of base-cli in the last 30 days"></a>
</p>

`base-cli` is shared [cobra](https://github.com/spf13/cobra) scaffolding for Go CLIs. It holds
the wiring every CLI would otherwise hand-copy, behind two calls: `basecli.New` builds the root
command and `basecli.Execute` runs it.

https://github.com/user-attachments/assets/b638c6ad-9e20-4a61-977c-e57f4b8c7af3

A CLI built on it gets:

- `version`, `completion`, `update` and `commands` commands, plus a hidden `man`
- self-update from GitHub releases
- styled help and errors that turn plain off a terminal or under `NO_COLOR`
- optional packages for config files, table and JSON output, pickers and dependency checks

**[Read the documentation](https://duplicateguid.github.io/base-cli/docs/)**

## Quick start

```sh
go get udit.ca/base-cli
```

```go
package main

import (
	"context"
	"os"

	basecli "udit.ca/base-cli"
)

func main() {
	root := basecli.New(basecli.Options{
		Use:    "mytool",
		Short:  "What mytool does",
		Update: basecli.UpdateOptions{Repo: "owner/mytool"}, // required for self-update
	})
	if err := basecli.Execute(context.Background(), root); err != nil {
		os.Exit(1) // the error has already been printed
	}
}
```

Go version requirements and moving from the old `github.com/duplicateguid/...` import path are in
[Getting started](https://duplicateguid.github.io/base-cli/docs/getting-started/#install).

## Documentation

### Start here

| Page | What it covers |
|---|---|
| [Getting started](https://duplicateguid.github.io/base-cli/docs/getting-started/) | Install, upgrade from the old import path, styled help and errors |

### The root command

| Page | What it covers |
|---|---|
| [The Options surface](https://duplicateguid.github.io/base-cli/docs/root-command/options/) | Every field of `Options`, the setup hook, exempt commands |
| [Self-update](https://duplicateguid.github.io/base-cli/docs/root-command/self-update/) | `UpdateOptions` and the release asset names to publish |
| [The commands command](https://duplicateguid.github.io/base-cli/docs/root-command/commands-command/) | Printing the whole command tree, and its JSON schema |
| [Standard global flags](https://duplicateguid.github.io/base-cli/docs/root-command/global-flags/) | `--json`, `--fields`, `--wide` and `--no-input` |
| [Shell completion helpers](https://duplicateguid.github.io/base-cli/docs/root-command/completion/) | Dynamic and fixed completion candidates |
| [Exit codes](https://duplicateguid.github.io/base-cli/docs/root-command/exit-codes/) | Mapping errors to exit codes |

### Sub-packages

| Page | What it covers |
|---|---|
| [Overview](https://duplicateguid.github.io/base-cli/docs/packages/) | What each package is for |
| [Configuration](https://duplicateguid.github.io/base-cli/docs/packages/configuration/) | `config` and `schema`: strict YAML config files and their JSON Schema |
| [Output](https://duplicateguid.github.io/base-cli/docs/packages/output/) | `output`: tables, JSON and field selection |
| [Palette and progress](https://duplicateguid.github.io/base-cli/docs/packages/ui/) | `ui`: shared colours and the progress line |
| [Pickers](https://duplicateguid.github.io/base-cli/docs/packages/picker/) | `picker`: filterable selection prompts |
| [Preflight](https://duplicateguid.github.io/base-cli/docs/packages/preflight/) | `preflight`: checks for the external tools a command needs |

### Project

| Page | What it covers |
|---|---|
| [Building and dependencies](https://duplicateguid.github.io/base-cli/docs/project/building/) | Build-time version variables, charm v2 import paths |
| [Contributing](https://duplicateguid.github.io/base-cli/docs/project/contributing/) | Running the checks, releasing, editing the documentation |

## Contributing

Run `task test` and `task build` from the repository root before opening a pull request. The
documentation source is in [`docs/`](docs/README.md). See
[Contributing](https://duplicateguid.github.io/base-cli/docs/project/contributing/) for the rest.

## License

base-cli is licensed under the [Apache License 2.0](LICENSE).
