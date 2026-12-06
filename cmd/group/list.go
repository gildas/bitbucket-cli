package group

import (
	"fmt"

	"github.com/gildas/bitbucket-cli/cmd/common"
	grcommon "github.com/gildas/bitbucket-cli/cmd/group/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/go-core"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-flags"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Short:   "list all groups of a workspace",
	Args:    cobra.NoArgs,
	PreRunE: disableUnsupportedFlags,
	RunE:    listProcess,
}

var listOptions struct {
	Columns *flags.EnumSliceFlag
	SortBy  *flags.EnumFlag
}

func init() {
	Command.AddCommand(listCmd)

	listOptions.Columns = flags.NewEnumSliceFlagWithAllAllowed(columns.Columns()...)
	listOptions.SortBy = flags.NewEnumFlag(columns.Sorters()...)
	listCmd.Flags().Var(listOptions.Columns, "columns", "Comma-separated list of columns to display")
	listCmd.Flags().Var(listOptions.SortBy, "sort", "Column to sort by")
	_ = listCmd.RegisterFlagCompletionFunc(listOptions.Columns.CompletionFunc("columns"))
	_ = listCmd.RegisterFlagCompletionFunc(listOptions.SortBy.CompletionFunc("sort"))
	listCmd.SetHelpFunc(hideUnsupportedFlags)
}

func listProcess(cmd *cobra.Command, args []string) (err error) {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "list")

	currentProfile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	workspace, err := grcommon.GetWorkspaceSlug(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	log.Infof("Listing all groups from workspace %s with profile %s", workspace, currentProfile)
	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, fmt.Sprintf("Showing groups from workspace %s", workspace)) {
		return nil
	}

	groups, err := GetGroups(log.ToContext(cmd.Context()), cmd, workspace)
	if err != nil {
		return errors.Join(errors.Errorf("Failed to list groups from workspace %s", workspace), err)
	}
	if len(groups) == 0 {
		log.Infof("No group found")
		return nil
	}
	core.Sort(groups, columns.SortBy(listOptions.SortBy.Value))
	return currentProfile.Print(cmd.Context(), cmd, Groups(groups))
}
