package group

import (
	"fmt"

	"github.com/gildas/bitbucket-cli/cmd/common"
	grcommon "github.com/gildas/bitbucket-cli/cmd/group/common"
	"github.com/gildas/bitbucket-cli/cmd/group/member"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-flags"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:               "get [flags] <group-slug>",
	Aliases:           []string{"show", "info", "display"},
	Short:             "get a group by its <group-slug>. With the --members flag, it will display the members of the group.",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: getValidArgs,
	PreRunE:           disableUnsupportedFlags,
	RunE:              getProcess,
}

var getOptions struct {
	Columns     *flags.EnumSliceFlag
	WithMembers bool
}

func init() {
	Command.AddCommand(getCmd)

	getOptions.Columns = flags.NewEnumSliceFlag(columns.Columns()...)
	getCmd.Flags().Var(getOptions.Columns, "columns", "Comma-separated list of columns to display")
	getCmd.Flags().BoolVar(&getOptions.WithMembers, "members", false, "List the group members")
	getCmd.MarkFlagsMutuallyExclusive("columns", "members")
	_ = getCmd.RegisterFlagCompletionFunc(getOptions.Columns.CompletionFunc("columns"))
	getCmd.SetHelpFunc(hideUnsupportedFlags)
}

func getValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) != 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	slugs, err := GetGroupSlugs(cmd.Context(), cmd, args, toComplete)
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveNoFileComp
	}
	return common.FilterValidArgs(slugs, args, toComplete), cobra.ShellCompDirectiveNoFileComp
}

func getProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "get")

	profile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	workspace, err := grcommon.GetWorkspaceSlug(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	log.Infof("Displaying group %s", args[0])
	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, fmt.Sprintf("Showing group %s", args[0])) {
		return nil
	}

	group, err := GetGroup(log.ToContext(cmd.Context()), cmd, workspace, args[0])
	if err != nil {
		return errors.Join(errors.Errorf("Failed to get group %s", args[0]), err)
	}
	if getOptions.WithMembers {
		if len(group.Members) == 0 {
			log.Infof("No member found in group %s", group.Slug)
			return nil
		}
		return profile.Print(cmd.Context(), cmd, member.Members(group.Members))
	}
	return profile.Print(cmd.Context(), cmd, *group)
}
