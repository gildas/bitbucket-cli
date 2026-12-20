package workspace

import (
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-flags"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var currentCmd = &cobra.Command{
	Use:     "current",
	Aliases: []string{"active", "me", "which"},
	Short:   "display the current workspace",
	Args:    cobra.NoArgs,
	PreRunE: disableUnsupportedFlags,
	RunE:    currentProcess,
}

var currentOptions struct {
	Columns *flags.EnumSliceFlag
}

func init() {
	Command.AddCommand(currentCmd)

	currentOptions.Columns = flags.NewEnumSliceFlagWithAllAllowed(columns.Columns()...)
	currentCmd.Flags().Var(currentOptions.Columns, "columns", "Comma-separated list of columns to display")
	_ = currentCmd.RegisterFlagCompletionFunc(currentOptions.Columns.CompletionFunc("columns"))
	currentCmd.SetHelpFunc(hideUnsupportedFlags)
}

func currentProcess(cmd *cobra.Command, args []string) (err error) {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "current")
	ctx := log.ToContext(cmd.Context())

	profile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	workspace, err := GetWorkspace(cmd.Context(), cmd)
	if err != nil {
		return errors.Join(
			errors.Errorf("Failed to get current workspace"),
			err,
		)
	}

	return profile.Print(ctx, cmd, workspace)
}
