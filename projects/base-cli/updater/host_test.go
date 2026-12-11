package updater

import (
	"slices"
	"strings"
	"testing"
)

func TestGhCallsNameTheHost(t *testing.T) {
	t.Setenv("GH_HOST", "elsewhere.example.com")
	tests := []struct {
		name string
		host string
		want string
	}{
		{"default", "", DefaultHost},
		{"configured", "github.example.com", "github.example.com"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := testUpdater(t)
			u.Host = tc.host
			var calls []string
			record := func(_ string, args ...string) { calls = append(calls, strings.Join(args, " ")) }
			u.RunCmd = func(name string, args ...string) (string, error) {
				record(name, args...)
				return "v2.0.0", nil
			}
			u.RunCmdPT = func(name string, args ...string) error {
				record(name, args...)
				return nil
			}

			if _, err := u.latestReleaseTag(); err != nil {
				t.Fatal(err)
			}
			if _, err := u.FetchReleaseBody("v2.0.0"); err != nil {
				t.Fatal(err)
			}
			_, cleanup, err := u.downloadAsset("v2.0.0", "testbin")
			if err != nil {
				t.Fatal(err)
			}
			cleanup()

			wants := []string{
				"api --hostname " + tc.want + " repos/owner/repo/releases/latest ",
				"api --hostname " + tc.want + " repos/owner/repo/releases/tags/v2.0.0 ",
				"release download v2.0.0 --repo " + tc.want + "/owner/repo ",
			}
			if !slices.EqualFunc(calls, wants, strings.HasPrefix) {
				t.Errorf("gh calls = %q, want prefixes %q", calls, wants)
			}
		})
	}
}
