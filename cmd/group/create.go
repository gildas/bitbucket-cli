package group

import (
	"fmt"

	"github.com/gildas/bitbucket-cli/cmd/common"
	grcommon "github.com/gildas/bitbucket-cli/cmd/group/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-flags"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:     "create",
	Aliases: []string{"add", "new"},
	Short:   "create a group",
	Args:    cobra.NoArgs,
	PreRunE: disableUnsupportedFlags,
	RunE:    createProcess,
}

var createOptions struct {
	Name       string
	Permission *flags.EnumFlag
	AutoAdd    bool
}

func init() {
	Command.AddCommand(createCmd)

	createOptions.Permission = flags.NewEnumFlag(Permissions...)
	createCmd.Flags().StringVar(&createOptions.Name, "name", "", "Name of the group")
	createCmd.Flags().Var(createOptions.Permission, "permission", "Permission of the group on the workspace repositories (read, write, admin)")
	createCmd.Flags().BoolVar(&createOptions.AutoAdd, "auto-add", false, "Automatically add new workspace members to the group")
	_ = createCmd.MarkFlagRequired("name")
	_ = createCmd.RegisterFlagCompletionFunc(createOptions.Permission.CompletionFunc("permission"))
	createCmd.SetHelpFunc(hideUnsupportedFlags)
}

func createProcess(cmd *cobra.Command, args []string) (err error) {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "create")

	profile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	workspace, err := grcommon.GetWorkspaceSlug(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	// The 1.0 API expects a form with the name of the group only
	payload := map[string]string{"name": createOptions.Name}

	log.Record("payload", payload).Infof("Creating group %s in workspace %s", createOptions.Name, workspace)
	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, "Creating group %s in workspace %s", createOptions.Name, workspace) {
		return nil
	}
	var group Group

	err = profile.Post(
		log.ToContext(cmd.Context()),
		cmd,
		fmt.Sprintf("/1.0/groups/%s/", workspace),
		payload,
		&group,
	)
	if err != nil {
		return errors.Join(errors.Errorf("Failed to create group %s", createOptions.Name), err)
	}
	// The group exists now, even if setting its permission or auto-add fails below
	grcommon.InvalidateCachedGroups(log.ToContext(cmd.Context()), profile.Name, workspace)

	// The permission and auto_add can only be set via an update
	update := GroupUpdator{Permission: createOptions.Permission.Value}
	if cmd.Flags().Changed("auto-add") {
		update.AutoAdd = &createOptions.AutoAdd
	}
	if update != (GroupUpdator{}) {
		log.Record("payload", update).Infof("Updating group %s with permission and auto-add", group.Slug)
		err = profile.Put(
			log.ToContext(cmd.Context()),
			cmd,
			fmt.Sprintf("/1.0/groups/%s/%s/", workspace, group.Slug),
			update,
			&group,
		)
		if err != nil {
			return errors.Join(errors.Errorf("Group %s was created, but failed to set its permission or auto-add", group.Slug), err)
		}
	}
	return profile.Print(cmd.Context(), cmd, group)
}
