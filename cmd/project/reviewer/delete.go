package reviewer

import (
	"fmt"
	"os"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/workspace"
	errors "github.com/gildas/go-errors"
	flags "github.com/gildas/go-flags"
	logger "github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:               "delete [flags] <user-id...>",
	Aliases:           []string{"remove"},
	Short:             "delete  reviewers by their <user-id>.",
	ValidArgsFunction: common.WithArgsFileCompletion(deleteValidArgs),
	Args:              cobra.MinimumNArgs(1),
	PreRunE:           disableUnsupportedFlags,
	RunE:              common.WithExpandedArgs(deleteProcess),
}

var deleteOptions struct {
	Project *flags.EnumFlag
}

func init() {
	Command.AddCommand(deleteCmd)

	deleteOptions.Project = flags.NewEnumFlagWithFunc(deleteCmd, "", GetProjectKeys)
	deleteCmd.Flags().Var(deleteOptions.Project, "project", "Project Key to delete reviewers from")
	_ = deleteCmd.RegisterFlagCompletionFunc(deleteOptions.Project.CompletionFunc("project"))
	deleteCmd.SetHelpFunc(hideUnsupportedFlags)
}

func deleteValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	// Several arguments can be given, FilterValidArgs removes the ones already given
	userIDs, err := GetReviewerUserIDs(cmd.Context(), cmd, deleteOptions.Project.Value)
	if err != nil {
		return []string{}, cobra.ShellCompDirectiveNoFileComp
	}
	return common.FilterValidArgs(userIDs, args, toComplete), cobra.ShellCompDirectiveNoFileComp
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

	project, err := GetProjectName(cmd, profile)
	if err != nil {
		return err
	}

	var merr errors.MultiError
	for _, userID := range args {
		if common.WhatIf(log.ToContext(cmd.Context()), cmd, "Deleting default reviewer %s from project %s", userID, project) {
			err := profile.Delete(
				log.ToContext(cmd.Context()),
				cmd,
				fmt.Sprintf("/workspaces/%s/projects/%s/default-reviewers/%s", workspace, project, userID),
				nil,
			)
			if err != nil {
				if profile.ShouldStopOnError(cmd) {
					return errors.Join(errors.Errorf("Failed to delete default reviewer %s", userID), err)
				}
				merr.Append(err)
				continue
			}
			log.Infof("Default reviewer %s deleted", userID)
		}
	}
	if !merr.IsEmpty() && profile.ShouldWarnOnError(cmd) {
		fmt.Fprintf(os.Stderr, "Failed to delete these reviewers: %s\n", merr)
		return nil
	}
	if profile.ShouldIgnoreErrors(cmd) {
		log.Warnf("Failed to delete these reviewers, but ignoring errors: %s", merr)
		return nil
	}
	return merr.AsError()
}
