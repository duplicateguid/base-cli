package basecli

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestForceUpdate_NonFatalFailure(t *testing.T) {
	tests := []struct {
		name            string
		nonFatalFailure bool
		forceErr        error
		wantErr         bool
		wantOut         string
		wantErrOut      string
	}{
		{
			name:            "success, non-fatal unset",
			nonFatalFailure: false,
			forceErr:        nil,
			wantErr:         false,
			wantOut:         upToDateMessage + "\n",
		},
		{
			name:            "success, non-fatal set",
			nonFatalFailure: true,
			forceErr:        nil,
			wantErr:         false,
			wantOut:         upToDateMessage + "\n",
		},
		{
			name:            "failure, non-fatal unset returns the error",
			nonFatalFailure: false,
			forceErr:        errors.New("boom"),
			wantErr:         true,
		},
		{
			name:            "failure, non-fatal set reports on stderr and succeeds",
			nonFatalFailure: true,
			forceErr:        errors.New("boom"),
			wantErr:         false,
			wantErrOut:      "update failed: boom\n",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			opts := Options{
				Use:   "mycli",
				Build: BuildInfo{Version: "1.0.0"},
				Update: UpdateOptions{
					Updater:         &fakeUpdater{forceErrVal: tt.forceErr},
					NonFatalFailure: tt.nonFatalFailure,
				},
			}
			root := New(opts)

			var out, errOut bytes.Buffer
			root.SetOut(&out)
			root.SetErr(&errOut)
			root.SetArgs([]string{CommandUpdate})

			err := root.Execute()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "update failed: boom") {
					t.Errorf("error = %v, want it to contain %q", err, "update failed: boom")
				}
				return
			}
			if got := out.String(); got != tt.wantOut {
				t.Errorf("stdout = %q, want %q", got, tt.wantOut)
			}
			if got := errOut.String(); got != tt.wantErrOut {
				t.Errorf("stderr = %q, want %q", got, tt.wantErrOut)
			}
		})
	}
}

func TestForceUpdate_NothingInstalledMessage(t *testing.T) {
	tests := []struct {
		name  string
		build BuildInfo
		useRV bool
		want  string
	}{
		{"released build", BuildInfo{Version: "1.0.0"}, false, upToDateMessage},
		{"unstamped build", BuildInfo{}, false, devBuildMessage},
		{"dev release version", BuildInfo{Version: "1.0.0", ReleaseVersion: DefaultVersion}, true, devBuildMessage},
		{"released multi-CLI build", BuildInfo{ReleaseVersion: "1.0.0"}, true, upToDateMessage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := New(Options{
				Use:   "mycli",
				Build: tt.build,
				Update: UpdateOptions{
					Updater:           &fakeUpdater{},
					UseReleaseVersion: tt.useRV,
				},
			})
			var out bytes.Buffer
			root.SetOut(&out)
			root.SetArgs([]string{CommandUpdate})

			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != tt.want+"\n" {
				t.Errorf("stdout = %q, want %q", got, tt.want+"\n")
			}
		})
	}
}
