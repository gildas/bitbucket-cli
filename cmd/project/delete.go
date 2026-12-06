package project

import (
	"fmt"
	"os"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/workspace"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:               "delete [flags] <project-key...>",
	Aliases:           []string{"remove", "rm"},
	Short:             "delete projects by their <project-key>.",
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
	// Several arguments can be given, FilterValidArgs removes the ones already given
	keys, err := GetProjectKeys(cmd.Context(), cmd, args, toComplete)
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveNoFileComp
	}
	return common.FilterValidArgs(keys, args, toComplete), cobra.ShellCompDirectiveNoFileComp
}

func deleteProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "delete")

	profile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	workspace, err := workspace.GetWorkspace(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	var merr errors.MultiError
	for _, projectKey := range args {
		if common.WhatIf(log.ToContext(cmd.Context()), cmd, "Deleting project %s", projectKey) {
			err := profile.Delete(
				log.ToContext(cmd.Context()),
				cmd,
				fmt.Sprintf("/workspaces/%s/projects/%s", workspace, projectKey),
				nil,
			)
			if err != nil {
				if profile.ShouldStopOnError(cmd) {
					return errors.Join(errors.Errorf("Failed to delete project %s", projectKey), err)
				}
				merr.Append(err)
				continue
			}
			log.Infof("Project %s deleted", projectKey)
		}
	}
	if !merr.IsEmpty() && profile.ShouldWarnOnError(cmd) {
		fmt.Fprintf(os.Stderr, "Failed to delete these projects: %s\n", merr)
		return nil
	}
	if profile.ShouldIgnoreErrors(cmd) {
		log.Warnf("Failed to delete these projects, but ignoring errors: %s", merr)
		return nil
	}
	return merr.AsError()
}
