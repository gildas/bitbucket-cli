package member

import (
	"github.com/gildas/bitbucket-cli/cmd/common"
	grcommon "github.com/gildas/bitbucket-cli/cmd/group/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:               "remove [flags] <group-slug> <user>",
	Aliases:           []string{"delete", "del", "rm"},
	Short:             "remove a member from a group. The <user> can be the user Account ID, UUID, nickname, or display name.",
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: removeValidArgs,
	PreRunE:           disableUnsupportedFlags,
	RunE:              removeProcess,
}

func init() {
	Command.AddCommand(removeCmd)

	removeCmd.SetHelpFunc(hideUnsupportedFlags)
}

func removeValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	switch len(args) {
	case 0:
		slugs, err := grcommon.GetGroupSlugs(cmd.Context(), cmd, args, toComplete)
		if err != nil {
			cobra.CompErrorln(err.Error())
			return []string{}, cobra.ShellCompDirectiveNoFileComp
		}
		return common.FilterValidArgs(slugs, args, toComplete), cobra.ShellCompDirectiveNoFileComp
	case 1:
		workspace, err := grcommon.GetWorkspaceSlug(cmd.Context(), cmd)
		if err != nil {
			cobra.CompErrorln(err.Error())
			return []string{}, cobra.ShellCompDirectiveNoFileComp
		}
		group, err := getGroup(cmd.Context(), cmd, workspace, args[0])
		if err != nil {
			cobra.CompErrorln(err.Error())
			return []string{}, cobra.ShellCompDirectiveNoFileComp
		}
		return common.FilterValidArgsCaseInsensitive(getNicknames(group.Members), args, toComplete), cobra.ShellCompDirectiveNoFileComp
	default:
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
}

func removeProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "remove")

	profile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	workspace, err := grcommon.GetWorkspaceSlug(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	group, err := getGroup(log.ToContext(cmd.Context()), cmd, workspace, args[0])
	if err != nil {
		return errors.Join(errors.Errorf("Failed to get group %s", args[0]), err)
	}
	member, err := findUser(group.Members, args[1])
	if err != nil {
		return errors.Join(errors.Errorf("User %s is not a member of group %s", args[1], group.Slug), err)
	}

	log.Infof("Removing user %s (%s) from group %s", member.Name, member.ID, group.Slug)
	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, "Removing user %s from group %s in workspace %s", member.Name, group.Slug, workspace) {
		return nil
	}

	err = profile.Delete(
		log.ToContext(cmd.Context()),
		cmd,
		memberPath(workspace, group.Slug, *member),
		nil,
	)
	if err != nil {
		return errors.Join(errors.Errorf("Failed to remove user %s from group %s", member.Name, group.Slug), err)
	}
	grcommon.InvalidateCachedGroups(log.ToContext(cmd.Context()), profile.Name, workspace)
	log.Infof("User %s removed from group %s", member.Name, group.Slug)
	return nil
}
