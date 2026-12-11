package basecli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

const (
	upToDateMessage = "Already up to date."
	devBuildMessage = "Development builds do not self-update."
)

const updateLongTemplate = `Check GitHub for a newer %[1]s release and, if one is available, download
and install it. This runs regardless of the auto-update setting.

Requires the GitHub CLI (gh) to be installed and authenticated.`

func (a *app) newUpdateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   CommandUpdate,
		Short: "Check for and install CLI updates",
		Long:  fmt.Sprintf(updateLongTemplate, a.opts.Use),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.forceUpdate(cmd)
		},
	}
}

func (a *app) forceUpdate(cmd *cobra.Command) error {
	tag, err := a.updater.ForceUpdate(a.updateVersion())
	if errors.Is(err, ErrUpdateApplied) {
		a.printReleaseNotes(tag)
		return nil
	}
	if err != nil {
		return a.reportUpdateFailure(cmd, err)
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), a.noUpdateMessage())
	return err
}

// noUpdateMessage explains why `update` installed nothing. A development build
// is never compared with a release, so it is not reported as up to date.
func (a *app) noUpdateMessage() string {
	if a.updateVersion() == DefaultVersion {
		return devBuildMessage
	}
	return upToDateMessage
}

// reportUpdateFailure wraps an update failure as "update failed: <reason>".
// When UpdateOptions.NonFatalFailure is set, it prints that text to stderr
// and returns nil instead, for a CLI whose exit contract
// requires it.
func (a *app) reportUpdateFailure(cmd *cobra.Command, err error) error {
	wrapped := fmt.Errorf("update failed: %w", err)
	if !a.opts.Update.NonFatalFailure {
		return wrapped
	}
	_, _ = fmt.Fprintln(cmd.ErrOrStderr(), wrapped)
	return nil
}
