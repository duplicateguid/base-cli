package basecli

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"

	"github.com/duplicateguid/base-cli/projects/base-cli/updater"
)

func TestStateDirFunc(t *testing.T) {
	home := t.TempDir()

	tests := []struct {
		name          string
		binary        string
		envVar        string
		envIsFilePath bool
		setEnv        map[string]string
		want          func(home string) string
	}{
		{
			name:   "falls back to home config dir when nothing else is set",
			binary: "mycli",
			setEnv: map[string]string{"XDG_CONFIG_HOME": ""},
			want: func(home string) string {
				return filepath.Join(home, ".config", "mycli")
			},
		},
		{
			name:   "XDG_CONFIG_HOME takes precedence over the home fallback",
			binary: "mycli",
			setEnv: map[string]string{"XDG_CONFIG_HOME": "/xdg/base"},
			want: func(home string) string {
				return filepath.Join("/xdg/base", "mycli")
			},
		},
		{
			name:   "named env var takes precedence over XDG_CONFIG_HOME",
			binary: "mycli",
			envVar: "MYCLI_CONFIG",
			setEnv: map[string]string{"XDG_CONFIG_HOME": "/xdg/base", "MYCLI_CONFIG": "/custom/dir"},
			want: func(home string) string {
				return "/custom/dir"
			},
		},
		{
			name:          "envIsFilePath uses the parent directory of the named env var",
			binary:        "mycli",
			envVar:        "MYCLI_CONFIG",
			envIsFilePath: true,
			setEnv:        map[string]string{"MYCLI_CONFIG": "/custom/dir/file.yaml"},
			want: func(home string) string {
				return "/custom/dir"
			},
		},
		{
			name:   "empty named env var falls through to XDG_CONFIG_HOME",
			binary: "mycli",
			envVar: "MYCLI_CONFIG",
			setEnv: map[string]string{"XDG_CONFIG_HOME": "/xdg/base", "MYCLI_CONFIG": ""},
			want: func(home string) string {
				return filepath.Join("/xdg/base", "mycli")
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", "")
			for k, v := range tt.setEnv {
				t.Setenv(k, v)
			}
			got := StateDirFunc(tt.binary, tt.envVar, tt.envIsFilePath)()
			want := tt.want(home)
			if got != want {
				t.Errorf("StateDirFunc() = %q, want %q", got, want)
			}
		})
	}
}

func TestCompletionDestFunc(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	got := CompletionDestFunc("mycli")()
	want := filepath.Join(home, ".config", "mycli.completion")
	if got != want {
		t.Errorf("CompletionDestFunc() = %q, want %q", got, want)
	}
}

// fakeUpdater is a test double for Updater; every method records its
// invocation and returns canned values so tests never touch the network or
// perform a real re-exec.
type fakeUpdater struct {
	checkTag, checkErr string
	checkErrVal        error
	forceTag           string
	forceErrVal        error
	bodyByTag          map[string]string
	bodyErr            error
	checkCalledWith    string
	forceCalledWith    string
}

func (f *fakeUpdater) CheckAndUpdate(currentVersion string) (string, error) {
	f.checkCalledWith = currentVersion
	return f.checkTag, f.checkErrVal
}

func (f *fakeUpdater) ForceUpdate(currentVersion string) (string, error) {
	f.forceCalledWith = currentVersion
	return f.forceTag, f.forceErrVal
}

func (f *fakeUpdater) FetchReleaseBody(tag string) (string, error) {
	if f.bodyErr != nil {
		return "", f.bodyErr
	}
	return f.bodyByTag[tag], nil
}

func TestNewUpdater_UsesSuppliedUpdater(t *testing.T) {
	fake := &fakeUpdater{}
	got := NewUpdater(UpdateOptions{Updater: fake})
	if got != Updater(fake) {
		t.Errorf("NewUpdater() did not return the supplied Updater")
	}
}

func TestNewUpdater_BuildsAutoUpdaterBackedWhenNoneSupplied(t *testing.T) {
	got := NewUpdater(UpdateOptions{
		Repo:           "owner/repo",
		BinaryName:     "mycli",
		StateDir:       func() string { return "/tmp" },
		CompletionDest: func() string { return "/tmp/x" },
	})
	if got == nil {
		t.Fatal("NewUpdater() returned nil")
	}
}

func TestNew_MissingRepoSkipsOverriddenPreRunHook(t *testing.T) {
	var out bytes.Buffer
	ran := false
	own := &cobra.Command{
		Use:               "own",
		PersistentPreRunE: func(*cobra.Command, []string) error { return nil },
		Run:               func(*cobra.Command, []string) { ran = true },
	}
	root := New(Options{Use: "mycli", Out: &out, Err: &out, Commands: []*cobra.Command{own},
		Update: UpdateOptions{StateDir: func() string { return t.TempDir() }}})
	root.SetArgs([]string{own.Use})
	if err := root.Execute(); err != nil || !ran {
		t.Errorf("Execute() error = %v, ran = %v; want the command to run", err, ran)
	}
}

func TestNew_RequiresUpdateRepo(t *testing.T) {
	tests := []struct {
		name    string
		update  UpdateOptions
		args    []string
		wantErr bool
	}{
		{name: "no repo fails a built-in command", args: []string{CommandVersion}, wantErr: true},
		{name: "no repo fails update", args: []string{CommandUpdate}, wantErr: true},
		{name: "disabled needs no repo", update: UpdateOptions{Disabled: true}, args: []string{CommandVersion}},
		{name: "substituted updater needs no repo", update: UpdateOptions{Updater: &fakeUpdater{}}, args: []string{CommandVersion}},
		{name: "repo is enough", update: UpdateOptions{Repo: "owner/repo"}, args: []string{CommandVersion}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Keep the real updater of the "repo is enough" case offline.
			t.Setenv("MYCLI_NO_UPDATE_CHECK", "1")
			update := tt.update
			update.StateDir = func() string { return t.TempDir() }
			var out bytes.Buffer
			root := New(Options{Use: "mycli", Out: &out, Err: &out, Update: update})
			root.SetOut(&out)
			root.SetArgs(tt.args)

			err := root.Execute()
			if got := errors.Is(err, ErrRepoRequired); got != tt.wantErr {
				t.Errorf("Execute() error = %v, want ErrRepoRequired: %v", err, tt.wantErr)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Execute() error = %v", err)
			}
		})
	}
}

func TestNewUpdater_PassesHost(t *testing.T) {
	const host = "github.example.com"
	got, ok := NewUpdater(UpdateOptions{Repo: "owner/repo", Host: host}).(*updater.Updater)
	if !ok || got.Host != host {
		t.Errorf("NewUpdater() = %+v, want an updater for host %q", got, host)
	}
}
