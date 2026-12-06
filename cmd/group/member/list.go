package member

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
	Use:               "list [flags] <group-slug>",
	Aliases:           []string{"ls"},
	Short:             "list all members of a group",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: listValidArgs,
	PreRunE:           disableUnsupportedFlags,
	RunE:              listProcess,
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

func listValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) != 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	slugs, err := grcommon.GetGroupSlugs(cmd.Context(), cmd, args, toComplete)
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveNoFileComp
	}
	return common.FilterValidArgs(slugs, args, toComplete), cobra.ShellCompDirectiveNoFileComp
}

func listProcess(cmd *cobra.Command, args []string) (err error) {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "list")

	profile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	workspace, err := grcommon.GetWorkspaceSlug(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	log.Infof("Listing all members of group %s from workspace %s with profile %s", args[0], workspace, profile)
	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, fmt.Sprintf("Showing members of group %s from workspace %s", args[0], workspace)) {
		return nil
	}

	group, err := getGroup(log.ToContext(cmd.Context()), cmd, workspace, args[0])
	if err != nil {
		return errors.Join(errors.Errorf("Failed to get group %s", args[0]), err)
	}
	if len(group.Members) == 0 {
		log.Infof("No member found in group %s", group.Slug)
		return nil
	}
	core.Sort(group.Members, columns.SortBy(listOptions.SortBy.Value))
	return profile.Print(cmd.Context(), cmd, Members(group.Members))
}
