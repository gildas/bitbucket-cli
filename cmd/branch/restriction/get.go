package restriction

import (
	"fmt"
	"strconv"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/go-core"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-flags"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:               "get [flags] <restriction-id>",
	Aliases:           []string{"show", "info", "display"},
	Short:             "get a branch restriction by its <restriction-id>.",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: getValidArgs,
	RunE:              getProcess,
}

var getOptions struct {
	Columns *flags.EnumSliceFlag
}

func init() {
	Command.AddCommand(getCmd)

	getOptions.Columns = flags.NewEnumSliceFlag(columns.Columns()...)
	getCmd.Flags().Var(getOptions.Columns, "columns", "Comma-separated list of columns to display")

	_ = getCmd.RegisterFlagCompletionFunc(getOptions.Columns.CompletionFunc("columns"))
}

func getValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) != 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	restrictions, err := GetRestrictions(cmd.Context(), cmd)
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveNoFileComp
	}
	ids := core.Map(restrictions, func(restriction Restriction) string { return strconv.FormatUint(restriction.ID, 10) })
	return common.FilterValidArgs(ids, args, toComplete), cobra.ShellCompDirectiveNoFileComp
}

func getProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "get")

	prof, err := profile.GetProfileFromCommand(log.ToContext(cmd.Context()), cmd)
	if err != nil {
		return err
	}

	log.Infof("Displaying branch restriction %s", args[0])
	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, fmt.Sprintf("Showing branch restriction %s", args[0])) {
		return nil
	}

	restriction, err := GetRestrictionByID(log.ToContext(cmd.Context()), cmd, args[0])
	if err != nil {
		return errors.Join(errors.Errorf("Failed to get branch restriction %s", args[0]), err)
	}
	return prof.Print(cmd.Context(), cmd, restriction)
}
