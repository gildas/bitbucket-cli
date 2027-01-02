package profile

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/gildas/go-flags"
	"github.com/spf13/cobra"
)

// secretsTestRun runs the given process with a current profile that has inline secrets and returns what was printed
func secretsTestRun(t *testing.T, process func(*cobra.Command, []string) error, format string, allColumns bool) string {
	t.Helper()
	oldCurrent, oldProfiles, oldStdout := Current, Profiles, os.Stdout
	t.Cleanup(func() { Current, Profiles, os.Stdout = oldCurrent, oldProfiles, oldStdout })

	Current = &Profile{
		Name:         "test",
		OutputFormat: format,
		User:         "jdoe",
		Password:     "my-password",
		ClientID:     "my-client",
		ClientSecret: "my-client-secret",
		AccessToken:  "my-access-token",
	}
	Profiles = profiles{Current}

	parent := &cobra.Command{Use: "profile"}
	cmd := &cobra.Command{Use: "test"}
	parent.AddCommand(cmd)
	cmd.SetContext(tokenTestContext())
	cmd.Flags().Var(flags.NewEnumSliceFlagWithAllAllowed(columns.Columns()...), "columns", "")
	if allColumns {
		if err := cmd.Flags().Set("columns", "all"); err != nil {
			t.Fatal(err)
		}
	}

	output, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = output.Close() }()
	os.Stdout = output
	err = process(cmd, nil)
	os.Stdout = oldStdout
	if err != nil {
		t.Fatal(err)
	}
	if _, err = output.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	if Current.Password != "my-password" || Current.ClientSecret != "my-client-secret" || Current.AccessToken != "my-access-token" {
		t.Error("The current profile should keep its secrets")
	}
	return string(data)
}

func TestCurrentProfileSecrets(t *testing.T) {
	oldOptions := getOptions
	t.Cleanup(func() { getOptions = oldOptions })
	getOptions.Current = true

	tests := []struct {
		name        string
		process     func(*cobra.Command, []string) error
		showSecrets bool
	}{
		{"which", whichProcess, false},
		{"get --current", getProcess, false},
		{"get --current --show-secrets", getProcess, true},
	}
	for _, test := range tests {
		for _, format := range []string{"json", "yaml", "csv", "tsv", "table", "value"} {
			t.Run(test.name+" "+format, func(t *testing.T) {
				getOptions.ShowSecrets = test.showSecrets
				output := secretsTestRun(t, test.process, format, true)
				if !strings.Contains(output, "jdoe") {
					t.Errorf("The user should be displayed, got: %s", output)
				}
				for _, secret := range []string{"my-password", "my-client-secret", "my-access-token"} {
					if strings.Contains(output, secret) != test.showSecrets {
						t.Errorf("Secret %s displayed: %t, expected: %t", secret, !test.showSecrets, test.showSecrets)
					}
				}
			})
		}
	}
}
