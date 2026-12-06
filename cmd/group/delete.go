package group

import (
	"fmt"
	"os"

	"github.com/gildas/bitbucket-cli/cmd/common"
	grcommon "github.com/gildas/bitbucket-cli/cmd/group/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:               "delete [flags] <group-slug...>",
	Aliases:           []string{"remove", "rm"},
	Short:             "delete groups by their <group-slug>.",
	Args:              cobra.MinimumNArgs(1),
	ValidArgsFunction: common.WithArgsFileCompletion(deleteValidArgs),
	PreRunE:           disableUnsupportedFlags,
	RunE:              common.WithExpandedArgs(deleteProcess),
}

func init() {
	Command.AddCommand(deleteCmd)

	deleteCmd.SetHelpFunc(hideUnsupportedFlags)
}

func deleteValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	// Several groups can be deleted at once, FilterValidArgs removes the ones already given
	slugs, err := GetGroupSlugs(cmd.Context(), cmd, args, toComplete)
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveNoFileComp
	}
	return common.FilterValidArgs(slugs, args, toComplete), cobra.ShellCompDirectiveNoFileComp
}

func deleteProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "delete")

	profile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	workspace, err := grcommon.GetWorkspaceSlug(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	var merr errors.MultiError
	deleted := 0
	for _, groupSlug := range args {
		if !common.WhatIf(log.ToContext(cmd.Context()), cmd, "Deleting group %s from workspace %s", groupSlug, workspace) {
			continue
		}
		err := profile.Delete(
			log.ToContext(cmd.Context()),
			cmd,
			fmt.Sprintf("/1.0/groups/%s/%s/", workspace, groupSlug),
			nil,
		)
		if err != nil {
			if profile.ShouldStopOnError(cmd) {
				if deleted > 0 {
					grcommon.InvalidateCachedGroups(log.ToContext(cmd.Context()), profile.Name, workspace)
				}
				return errors.Join(errors.Errorf("Failed to delete group %s", groupSlug), err)
			}
			merr.Append(errors.Join(errors.Errorf("Failed to delete group %s", groupSlug), err))
			continue
		}
		deleted++
		log.Infof("Group %s deleted from workspace %s", groupSlug, workspace)
	}
	if deleted > 0 {
		grcommon.InvalidateCachedGroups(log.ToContext(cmd.Context()), profile.Name, workspace)
	}

	if !merr.IsEmpty() && profile.ShouldWarnOnError(cmd) {
		fmt.Fprintf(os.Stderr, "Failed to delete these groups: %s\n", merr)
		return nil
	}
	if profile.ShouldIgnoreErrors(cmd) {
		log.Warnf("Failed to delete these groups, but ignoring errors: %s", merr)
		return nil
	}
	return merr.AsError()
}
