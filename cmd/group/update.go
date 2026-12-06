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

type GroupUpdator struct {
	Name       string `json:"name,omitempty"`
	Permission string `json:"permission,omitempty"`
	AutoAdd    *bool  `json:"auto_add,omitempty"`
}

var updateCmd = &cobra.Command{
	Use:               "update [flags] <group-slug>",
	Aliases:           []string{"edit"},
	Short:             "update a group by its <group-slug>.",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: updateValidArgs,
	PreRunE:           disableUnsupportedFlags,
	RunE:              updateProcess,
}

var updateOptions struct {
	Name       string
	Permission *flags.EnumFlag
	AutoAdd    bool
}

func init() {
	Command.AddCommand(updateCmd)

	updateOptions.Permission = flags.NewEnumFlag(Permissions...)
	updateCmd.Flags().StringVar(&updateOptions.Name, "name", "", "Name of the group")
	updateCmd.Flags().Var(updateOptions.Permission, "permission", "Permission of the group on the workspace repositories (read, write, admin)")
	updateCmd.Flags().BoolVar(&updateOptions.AutoAdd, "auto-add", false, "Automatically add new workspace members to the group")
	_ = updateCmd.RegisterFlagCompletionFunc(updateOptions.Permission.CompletionFunc("permission"))
	updateCmd.SetHelpFunc(hideUnsupportedFlags)
}

func updateValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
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

func updateProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "update")

	profile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	workspace, err := grcommon.GetWorkspaceSlug(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	payload := GroupUpdator{
		Name:       updateOptions.Name,
		Permission: updateOptions.Permission.Value,
	}
	if cmd.Flags().Changed("auto-add") {
		payload.AutoAdd = &updateOptions.AutoAdd
	}

	if payload == (GroupUpdator{}) {
		return errors.ArgumentMissing.With("name, permission, or auto-add")
	}

	log.Record("payload", payload).Infof("Updating group %s", args[0])
	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, "Updating group %s", args[0]) {
		return nil
	}
	var group Group

	err = profile.Put(
		log.ToContext(cmd.Context()),
		cmd,
		fmt.Sprintf("/1.0/groups/%s/%s/", workspace, args[0]),
		payload,
		&group,
	)
	if err != nil {
		return errors.Join(errors.Errorf("Failed to update group %s", args[0]), err)
	}
	grcommon.InvalidateCachedGroups(log.ToContext(cmd.Context()), profile.Name, workspace)
	return profile.Print(cmd.Context(), cmd, group)
}
