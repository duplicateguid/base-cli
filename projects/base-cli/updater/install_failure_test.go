package updater

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// realFSUpdater returns an updater that performs real file operations on a
// per-test install directory, with GitHub faked.
func realFSUpdater(t *testing.T) (u *Updater, execPath string) {
	t.Helper()
	root := t.TempDir()
	execPath = filepath.Join(root, "testbin")
	writeTestBinary(t, execPath, installedContent)

	u = New("owner/repo", "testbin",
		func() string { return filepath.Join(root, "state") },
		func() string { return filepath.Join(root, "completion.bash") })
	u.LookPath = func(string) (string, error) { return "gh", nil }
	u.ResolveExec = func() (string, error) { return execPath, nil }
	u.MkdirTemp = func(dir, pattern string) (string, error) {
		if dir == "" {
			dir = root
		}
		return os.MkdirTemp(dir, pattern)
	}
	u.RunCmd = func(string, ...string) (string, error) { return "v2.0.0", nil }
	return u, execPath
}

const installedContent = "installed binary"

// downloadDir returns the -D operand of a gh release download.
func downloadDir(t *testing.T, args []string) string {
	t.Helper()
	for i, arg := range args {
		if arg == "-D" && i+1 < len(args) {
			return args[i+1]
		}
	}
	t.Fatalf("no -D in %q", args)
	return ""
}

func TestForceUpdate_FailedDownloadLeavesBinaryAlone(t *testing.T) {
	errNoAsset := errors.New("no assets match the file pattern")
	tests := []struct {
		name     string
		download func(t *testing.T, u *Updater, args []string) error
	}{
		{
			name:     "no asset for this platform",
			download: func(*testing.T, *Updater, []string) error { return errNoAsset },
		},
		{
			name: "partial download",
			download: func(t *testing.T, u *Updater, args []string) error {
				writeTestBinary(t, filepath.Join(downloadDir(t, args), u.binaryPattern()), "trunc")
				return errNoAsset
			},
		},
		{
			name:     "download reports success but writes nothing",
			download: func(*testing.T, *Updater, []string) error { return nil },
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, execPath := realFSUpdater(t)
			u.RunCmdPT = func(_ string, args ...string) error { return tc.download(t, u, args) }

			_, err := u.ForceUpdate("v1.0.0")
			if err == nil || errors.Is(err, ErrUpdateApplied) {
				t.Fatalf("ForceUpdate() error = %v, want an install failure", err)
			}
			got, readErr := os.ReadFile(execPath)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if string(got) != installedContent {
				t.Errorf("installed binary = %q, want %q", got, installedContent)
			}
		})
	}
}
