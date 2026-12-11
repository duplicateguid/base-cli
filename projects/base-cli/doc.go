// Package basecli holds the cobra/updater wiring that a Go CLI
// would otherwise hand-copy: root construction, the auto-update
// PersistentPreRunE hook, the built-in version/completion/update/commands commands, the
// build-time version variables, and the updater adapter. Execute runs the
// assembled root through charmbracelet/fang for styled help and errors, while
// leaving the exit code to the caller.
//
// The updater subpackage is separate from the root package. It is about binary
// replacement; folding cobra into it would force every consumer to depend on
// cobra just to self-update.
//
// A consumer builds its root command with a single call:
//
//	root := basecli.New(basecli.Options{
//		Use:   "mytool",
//		Short: "…",
//		Setup: basecli.Hook{Run: loadConfig, Exempt: basecli.Exemption{Commands: []string{"init"}}},
//		Update: basecli.UpdateOptions{Repo: "owner/mytool", StateDirEnv: "MYTOOL_CONFIG"},
//		Commands: []*cobra.Command{newFooCmd(), newBarCmd()},
//	})
//	err := basecli.Execute(ctx, root) // prints err once; the caller picks the exit code
//
// Every other field has a working default. Update.Repo is required unless
// self-update is disabled or Update.Updater is substituted. Releases come from
// github.com unless Update.Host names another host, and a development build
// never self-updates.
//
// Beyond root wiring, base-cli provides:
// SilentCompletion, StaticCompletion and RegisterCompletions for shell
// completion; ExitCodeFor and ExitStatus for exit-code contracts; and the
// sub-packages output (table/--json/--fields/--wide rendering), picker
// (filterable pickers and --no-input), ui (styles, the colour Palette and
// ProgressLine), flagval, config (strict typed YAML loading) and schema (JSON
// Schemas for config types).
package basecli
