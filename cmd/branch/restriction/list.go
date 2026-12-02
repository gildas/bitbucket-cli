package restriction

import (
	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/go-core"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-flags"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "list all branch restrictions",
	Args:  cobra.NoArgs,
	RunE:  listProcess,
}

var listOptions struct {
	Kind       *flags.EnumFlag
	Columns    *flags.EnumSliceFlag
	SortBy     *flags.EnumFlag
	PageLength int
}

func init() {
	Command.AddCommand(listCmd)

	listOptions.Kind = flags.NewEnumFlag(BranchKinds...)
	listOptions.Columns = flags.NewEnumSliceFlagWithAllAllowed(columns.Columns()...)
	listOptions.SortBy = flags.NewEnumFlag(columns.Sorters()...)
	listCmd.Flags().Var(listOptions.Kind, "kind", "Filter restrictions by kind")
	listCmd.Flags().Var(listOptions.Columns, "columns", "Comma-separated list of columns to display")
	listCmd.Flags().Var(listOptions.SortBy, "sort", "Column to sort by")
	listCmd.Flags().IntVar(&listOptions.PageLength, "page-length", 0, "Number of items per page to retrieve from Bitbucket. Default is the profile's default page length")

	_ = listCmd.RegisterFlagCompletionFunc(listOptions.Kind.CompletionFunc("kind"))
	_ = listCmd.RegisterFlagCompletionFunc(listOptions.Columns.CompletionFunc("columns"))
	_ = listCmd.RegisterFlagCompletionFunc(listOptions.SortBy.CompletionFunc("sort"))
}

func listProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "list")

	currentProfile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	log.Infof("Listing all branch restrictions")
	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, "Showing branch restrictions") {
		return nil
	}

	restrictions, err := GetRestrictions(log.ToContext(cmd.Context()), cmd)
	if err != nil {
		return errors.Join(errors.Errorf("Failed to list branch restrictions"), err)
	}
	if len(restrictions) == 0 {
		log.Infof("No branch restriction found")
		return nil
	}
	core.Sort(restrictions, columns.SortBy(listOptions.SortBy.Value))
	return currentProfile.Print(cmd.Context(), cmd, Restrictions(restrictions))
}
