package member

import (
	"github.com/gildas/bitbucket-cli/cmd/common"
	grcommon "github.com/gildas/bitbucket-cli/cmd/group/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/user"
	"github.com/gildas/go-core"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:               "add [flags] <group-slug> <user>",
	Aliases:           []string{"new"},
	Short:             "add a workspace member to a group. The <user> can be the user Account ID, UUID, nickname, or display name.",
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: addValidArgs,
	PreRunE:           disableUnsupportedFlags,
	RunE:              addProcess,
}

func init() {
	Command.AddCommand(addCmd)

	addCmd.SetHelpFunc(hideUnsupportedFlags)
}

func addValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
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
		users, err := getWorkspaceMembers(cmd.Context(), cmd)
		if err != nil {
			cobra.CompErrorln(err.Error())
			return []string{}, cobra.ShellCompDirectiveNoFileComp
		}
		if group, err := getGroup(cmd.Context(), cmd, workspace, args[0]); err == nil {
			users = core.Filter(users, func(candidate user.User) bool {
				_, err := findUser(group.Members, candidate.ID.String())
				return err != nil
			})
		}
		return common.FilterValidArgsCaseInsensitive(getNicknames(users), args, toComplete), cobra.ShellCompDirectiveNoFileComp
	default:
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
}

func addProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "add")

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

	users, err := getWorkspaceMembers(log.ToContext(cmd.Context()), cmd)
	if err != nil {
		return errors.Join(errors.Errorf("Failed to get the members of workspace %s", workspace), err)
	}
	member, err := findUser(users, args[1])
	if err != nil {
		return errors.Join(errors.Errorf("User %s is not a member of workspace %s", args[1], workspace), err)
	}
	if _, err := findUser(group.Members, member.ID.String()); err == nil {
		log.Infof("User %s is already a member of group %s", member.Name, group.Slug)
		return nil
	}

	log.Infof("Adding user %s (%s) to group %s", member.Name, member.ID, group.Slug)
	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, "Adding user %s to group %s in workspace %s", member.Name, group.Slug, workspace) {
		return nil
	}

	var added user.User

	// The 1.0 API requires an empty JSON object as payload
	err = profile.Put(
		log.ToContext(cmd.Context()),
		cmd,
		memberPath(workspace, group.Slug, *member),
		struct{}{},
		&added,
	)
	if err != nil {
		return errors.Join(errors.Errorf("Failed to add user %s to group %s", member.Name, group.Slug), err)
	}
	grcommon.InvalidateCachedGroups(log.ToContext(cmd.Context()), profile.Name, workspace)
	return profile.Print(cmd.Context(), cmd, added)
}
