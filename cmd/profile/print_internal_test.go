package profile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gildas/go-flags"
	"github.com/spf13/cobra"
)

// printTestCommand creates a command that displays the given columns
func printTestCommand(t *testing.T, names string) *cobra.Command {
	t.Helper()
	cmd := &cobra.Command{Use: "test"}
	cmd.Flags().Var(flags.NewEnumSliceFlagWithAllAllowed(columns.Columns()...), "columns", "")
	if err := cmd.Flags().Set("columns", names); err != nil {
		t.Fatal(err)
	}
	return cmd
}

func TestPrintValueIsRaw(t *testing.T) {
	quoted := &Profile{Name: "first", Description: `my "best" profile`}
	tests := []struct {
		name     string
		columns  string
		payload  any
		expected string
	}{
		{"plain", "name", quoted, "first\n"},
		{"spaces and quotes", "description", quoted, "my \"best\" profile\n"},
		{"multiple columns", "name,description", quoted, "first my \"best\" profile\n"},
		{"multiple rows", "description", profiles{quoted, {Name: "second", Description: "a, b"}}, "my \"best\" profile\na, b\n"},
		{"no rows", "name", profiles{}, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "stdout")
			output, err := os.Create(filename)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = output.Close() }()
			oldStdout := os.Stdout
			defer func() { os.Stdout = oldStdout }()
			os.Stdout = output

			if err := (Profile{}).PrintValue(tokenTestContext(), printTestCommand(t, test.columns), test.payload); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != test.expected {
				t.Errorf("Expected %q, got %q", test.expected, data)
			}
		})
	}
}

func TestPrintDelimited(t *testing.T) {
	first := &Profile{Name: "first", Description: `my "best", profile`}
	second := &Profile{Name: "second", Description: "plain"}
	tests := []struct {
		name     string
		format   string
		payload  any
		expected string
	}{
		{"csv", "csv", first, "name,description\nfirst,\"my \"\"best\"\", profile\"\n"},
		{"csv rows", "csv", profiles{first, second}, "name,description\nfirst,\"my \"\"best\"\", profile\"\nsecond,plain\n"},
		{"csv no rows", "csv", profiles{}, ""},
		{"tsv", "tsv", second, "name\tdescription\nsecond\tplain\n"},
		{"tsv rows", "tsv", profiles{second, second}, "name\tdescription\nsecond\tplain\nsecond\tplain\n"},
		{"tsv no rows", "tsv", profiles{}, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "stdout")
			output, err := os.Create(filename)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = output.Close() }()
			oldStdout := os.Stdout
			defer func() { os.Stdout = oldStdout }()
			os.Stdout = output

			if err := (Profile{OutputFormat: test.format}).Print(tokenTestContext(), printTestCommand(t, "name,description"), test.payload); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != test.expected {
				t.Errorf("Expected %q, got %q", test.expected, data)
			}
		})
	}
}

func TestPrintReportsWriteErrors(t *testing.T) {
	for _, format := range []string{"csv", "tsv", "value"} {
		t.Run(format, func(t *testing.T) {
			output, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
			if err != nil {
				t.Fatal(err)
			}
			if err := output.Close(); err != nil { // writing to a closed file always fails
				t.Fatal(err)
			}
			oldStdout := os.Stdout
			defer func() { os.Stdout = oldStdout }()
			os.Stdout = output

			err = (Profile{OutputFormat: format}).Print(tokenTestContext(), printTestCommand(t, "name"), &Profile{Name: "test"})
			if err == nil {
				t.Error("A write failure should be reported")
			}
		})
	}
}
