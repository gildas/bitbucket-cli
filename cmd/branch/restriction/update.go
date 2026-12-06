package restriction

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/group"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/repository"
	"github.com/gildas/bitbucket-cli/cmd/user"
	"github.com/gildas/bitbucket-cli/cmd/workspace"
	"github.com/gildas/go-core"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-flags"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:               "update [flags] <restriction-id>",
	Aliases:           []string{"edit"},
	Short:             "update a branch restriction",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: updateValidArgs,
	RunE:              updateProcess,
}

var updateOptions struct {
	AddUsers     *flags.EnumSliceFlag
	RemoveUsers  *flags.EnumSliceFlag
	ClearUsers   bool
	AddGroups    *flags.EnumSliceFlag
	RemoveGroups *flags.EnumSliceFlag
	ClearGroups  bool
}

func init() {
	Command.AddCommand(updateCmd)

	updateOptions.AddUsers = flags.NewEnumSliceFlagWithAllAllowedAndFunc(updateCmd, GetUserNicknames)
	updateOptions.RemoveUsers = flags.NewEnumSliceFlagWithAllAllowedAndFunc(updateCmd, GetUserNicknames)
	updateOptions.AddGroups = flags.NewEnumSliceFlagWithFunc(updateCmd, group.GetGroupSlugs)
	updateOptions.RemoveGroups = flags.NewEnumSliceFlagWithFunc(updateCmd, group.GetGroupSlugs)

	updateCmd.Flags().Var(updateOptions.AddUsers, "add-user", "User(s) to add to the restriction. Can be specified multiple times, or as a comma-separated list. Can be the user Account ID, UUID, name, or nickname.")
	updateCmd.Flags().Var(updateOptions.RemoveUsers, "remove-user", "User(s) to remove from the restriction. Can be specified multiple times, or as a comma-separated list. Can be the user Account ID, UUID, name, or nickname.")
	updateCmd.Flags().BoolVar(&updateOptions.ClearUsers, "clear-users", false, "Remove all users from the restriction")
	updateCmd.Flags().Var(updateOptions.AddGroups, "add-group", "Group(s) to add to the restriction. Can be specified multiple times, or as a comma-separated list of group slugs.")
	updateCmd.Flags().Var(updateOptions.RemoveGroups, "remove-group", "Group(s) to remove from the restriction. Can be specified multiple times, or as a comma-separated list of group slugs.")
	updateCmd.Flags().BoolVar(&updateOptions.ClearGroups, "clear-groups", false, "Remove all groups from the restriction")

	_ = updateCmd.RegisterFlagCompletionFunc(updateOptions.AddUsers.CompletionFunc("add-user"))
	_ = updateCmd.RegisterFlagCompletionFunc(updateOptions.RemoveUsers.CompletionFunc("remove-user"))
	_ = updateCmd.RegisterFlagCompletionFunc(updateOptions.AddGroups.CompletionFunc("add-group"))
	_ = updateCmd.RegisterFlagCompletionFunc(updateOptions.RemoveGroups.CompletionFunc("remove-group"))
}

func updateValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) != 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	ids, err := GetRestrictionIDs(cmd.Context(), cmd, args, toComplete)
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveError
	}
	return common.FilterValidArgs(ids, args, toComplete), cobra.ShellCompDirectiveNoFileComp
}

func updateProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "update")

	prof, err := profile.GetProfileFromCommand(log.ToContext(cmd.Context()), cmd)
	if err != nil {
		return err
	}

	repo, err := repository.GetRepository(log.ToContext(cmd.Context()), cmd)
	if err != nil {
		return err
	}

	restrictionID := args[0]
	var restriction Restriction

	log.Infof("Fetching restriction %s", restrictionID)
	err = prof.Get(
		log.ToContext(cmd.Context()),
		cmd,
		repo.GetPath("branch-restrictions", restrictionID),
		&restriction,
	)
	if err != nil {
		return errors.Join(errors.Errorf("Failed to get restriction %s", restrictionID), err)
	}
	log = log.Record("restriction", restriction.ID)
	log.Debugf("Restriction %s details: %+v", restrictionID, restriction)

	updateWanted := false

	// Get the workspace for user/group matching
	var restrictionWorkspace *workspace.Workspace
	log.Infof("Getting workspace for user/group matching")
	restrictionWorkspace, err = repo.GetWorkspace(cmd.Context(), cmd)
	if err != nil {
		log.Errorf("Failed to get workspace", err)
		return errors.Join(errors.Errorf("Failed to get workspace"), err)
	}

	// Helper function to match users
	isMember := func(u workspace.Member, id string) bool {
		// Try to match by UUID/ID
		if parsedID, err := common.ParseUUID(id); err == nil {
			return u.User.ID == parsedID
		}

		// Try to match by name or nickname
		return strings.EqualFold(u.User.Name, id) || strings.EqualFold(u.User.Nickname, id)
	}

	// Helper function to match groups
	matchGroup := func(group group.Group, id string) bool {
		return strings.EqualFold(group.Name, id) || strings.EqualFold(group.Slug, id)
	}

	// Handle clear users
	if cmd.Flag("clear-users").Changed && updateOptions.ClearUsers {
		if len(restriction.Users) > 0 {
			restriction.Users = []user.User{}
			updateWanted = true
		}
	}

	// Handle remove users
	if cmd.Flag("remove-user").Changed {
		if len(updateOptions.RemoveUsers.Values) > 0 {
			for _, userNameOrID := range updateOptions.RemoveUsers.Values {
				var found = -1
				for index, restrictionUser := range restriction.Users {
					// Try to match by UUID/ID
					if parsedID, err := common.ParseUUID(userNameOrID); err == nil {
						if restrictionUser.ID == parsedID {
							found = index
							break
						}
					} else if strings.EqualFold(restrictionUser.Name, userNameOrID) || strings.EqualFold(restrictionUser.Nickname, userNameOrID) {
						found = index
						break
					}
				}
				if found != -1 {
					restriction.Users = append(restriction.Users[:found], restriction.Users[found+1:]...)
					updateWanted = true
				}
			}
		}
	}

	// Handle add users
	if cmd.Flag("add-user").Changed {
		if len(updateOptions.AddUsers.Values) > 0 {
			members, _ := restrictionWorkspace.GetMembers(cmd.Context(), cmd)

			for _, userNameOrID := range updateOptions.AddUsers.Values {
				var found *workspace.Member

				// Find the member in the workspace
				for _, member := range members {
					if isMember(member, userNameOrID) {
						found = &member
						break
					}
				}

				if found != nil {
					// Check if user is already in the restriction
					alreadyExists := false
					for _, restrictionUser := range restriction.Users {
						if restrictionUser.ID == found.User.ID {
							alreadyExists = true
							break
						}
					}

					if !alreadyExists {
						restriction.Users = append(restriction.Users, found.User)
						updateWanted = true
					}
				} else {
					log.Warnf("User %s not found in workspace", userNameOrID)
				}
			}
		}
	}

	// Handle clear groups
	if cmd.Flag("clear-groups").Changed && updateOptions.ClearGroups {
		if len(restriction.Groups) > 0 {
			restriction.Groups = []group.Group{}
			updateWanted = true
		}
	}

	// Handle remove groups
	if cmd.Flag("remove-group").Changed {
		if len(updateOptions.RemoveGroups.Values) > 0 {
			for _, groupNameOrSlug := range updateOptions.RemoveGroups.Values {
				var found = -1
				for index, group := range restriction.Groups {
					if matchGroup(group, groupNameOrSlug) {
						found = index
						break
					}
				}
				if found != -1 {
					restriction.Groups = append(restriction.Groups[:found], restriction.Groups[found+1:]...)
					updateWanted = true
				}
			}
		}
	}

	// Handle add groups
	if cmd.Flag("add-group").Changed {
		if len(updateOptions.AddGroups.Values) > 0 {
			for _, groupNameOrSlug := range updateOptions.AddGroups.Values {
				// Check if group is already in the restriction
				alreadyExists := false
				for _, group := range restriction.Groups {
					if matchGroup(group, groupNameOrSlug) {
						alreadyExists = true
						break
					}
				}

				if !alreadyExists {
					// For now, we'll create a placeholder group that will be resolved on the server
					// In a real scenario, we might want to fetch the group from the workspace first
					restriction.Groups = append(restriction.Groups, group.Group{
						Name: groupNameOrSlug,
						Slug: groupNameOrSlug,
					})
					updateWanted = true
				}
			}
		}
	}

	if !updateWanted {
		log.Infof("No changes requested")
		return nil
	}

	log.Record("payload", restriction).Debugf("Updating restriction with payload: %+v", restriction)

	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, "Updating restriction %s", restrictionID) {
		log.Infof("What-if mode: not updating restriction")
		fmt.Println(restriction)
		return nil
	}

	var updatedRestriction Restriction
	err = prof.Put(
		log.ToContext(cmd.Context()),
		cmd,
		repo.GetPath("branch-restrictions", restrictionID),
		restriction,
		&updatedRestriction,
	)
	if err != nil {
		return errors.Join(errors.Errorf("Failed to update restriction"), err)
	}

	log.Infof("Restriction updated successfully")
	fmt.Println(updatedRestriction)

	return nil
}

// GetUserNicknames gets the user nicknames for the current workspace
func GetUserNicknames(ctx context.Context, cmd *cobra.Command, args []string, toComplete string) (nicknames []string, err error) {
	log := logger.Must(logger.FromContext(ctx)).Child(nil, "getusers")

	if cmd == nil {
		fmt.Fprintln(os.Stderr, "cmd is nil")
		return []string{}, errors.ArgumentMissing.With("cmd")
	}

	log.Infof("Getting user nicknames for profile %s", profile.Current)
	restrictionWorkspace, err := workspace.GetWorkspace(cmd.Context(), cmd)
	if err != nil {
		log.Errorf("Failed to get workspace: %s", err)
		return []string{}, err
	}
	log.Infof("Getting members of workspace %s", restrictionWorkspace)
	members, _ := restrictionWorkspace.GetMembers(ctx, cmd)
	nicknames = core.Map(members, func(member workspace.Member) string { return member.User.Nickname })
	core.Sort(nicknames, func(a, b string) bool { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) == -1 })
	return common.FilterValidArgs(nicknames, args, toComplete), nil
}

// GetRestrictionIDs gets the restriction IDs for tab completion
func GetRestrictionIDs(ctx context.Context, cmd *cobra.Command, args []string, toComplete string) (ids []string, err error) {
	restrictions, err := GetRestrictions(ctx, cmd)
	if err != nil {
		return []string{}, err
	}

	ids = core.Map(restrictions, func(r Restriction) string { return fmt.Sprintf("%d", r.ID) })
	return common.FilterValidArgs(ids, args, toComplete), nil
}
