package basecli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/duplicateguid/base-cli/projects/base-cli/updater"
)

// configDirName is the conventional per-user configuration directory.
const configDirName = ".config"

// completionSuffix is appended to the binary name for the generated bash
// completion file.
const completionSuffix = ".completion"

// ErrUpdateApplied is the sentinel returned once a newer binary is in place and
// the process should re-exec.
var ErrUpdateApplied = updater.ErrUpdateApplied

// ErrRepoRequired is returned, wrapped, by the root's PersistentPreRunE of a CLI
// that has
// self-update enabled but names no release repository.
var ErrRepoRequired = updater.ErrRepoRequired

// Reexec re-exports the updater package's platform-specific process replacement so that
// consumers do not need to import the updater package directly.
var Reexec = updater.Reexec

// autoUpdaterReexec is the default process-replacement seam used by app.
var autoUpdaterReexec = updater.Reexec

// Updater is the slice of the updater package that base-cli depends on. It is an interface
// so a consumer — or a test — can substitute its own implementation.
type Updater interface {
	CheckAndUpdate(currentVersion string) (string, error)
	ForceUpdate(currentVersion string) (string, error)
	FetchReleaseBody(tag string) (string, error)
}

// validate reports a configuration that cannot self-update: updates are enabled,
// no Updater is substituted and there is no repository to update from.
func (u UpdateOptions) validate() error {
	if u.Disabled || u.Updater != nil || u.Repo != "" {
		return nil
	}
	return fmt.Errorf(`%w: set UpdateOptions.Repo to "owner/repo", or set UpdateOptions.Disabled`, ErrRepoRequired)
}

// NewUpdater builds an updater-backed Updater from normalized options.
func NewUpdater(u UpdateOptions) Updater {
	if u.Updater != nil {
		return u.Updater
	}
	up := updater.New(u.Repo, u.BinaryName, u.StateDir, u.CompletionDest)
	up.Host = u.Host
	return up
}

// StateDirFunc derives the directory holding update state for binary.
//
// Resolution order: envVar (its parent directory when envIsFilePath),
// then $XDG_CONFIG_HOME/<binary>, then ~/.config/<binary>. When the home
// directory cannot be determined it falls back to ./.config/<binary> rather
// than to the filesystem root.
func StateDirFunc(binary, envVar string, envIsFilePath bool) func() string {
	return func() string {
		if v := envValue(envVar); v != "" {
			if envIsFilePath {
				return filepath.Dir(v)
			}
			return v
		}
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			return filepath.Join(xdg, binary)
		}
		return filepath.Join(configHome(), binary)
	}
}

// CompletionDestFunc returns the path the generated bash completion is written
// to: ~/.config/<binary>.completion.
func CompletionDestFunc(binary string) func() string {
	return func() string {
		return filepath.Join(configHome(), binary+completionSuffix)
	}
}

func envValue(name string) string {
	if name == "" {
		return ""
	}
	return os.Getenv(name)
}

func configHome() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", configDirName)
	}
	return filepath.Join(home, configDirName)
}
