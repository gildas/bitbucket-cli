package issue

import (
	"fmt"
	"os"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/repository"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:               "delete [flags] <issue-id...>",
	Aliases:           []string{"remove", "rm"},
	Short:             "delete issues by their <issue-id>.",
	Args:              cobra.MinimumNArgs(1),
	ValidArgsFunction: common.WithArgsFileCompletion(deleteValidArgs),
	RunE:              common.WithExpandedArgs(deleteProcess),
}

func init() {
	Command.AddCommand(deleteCmd)
}

func deleteValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	// Several arguments can be given, FilterValidArgs removes the ones already given
	ids, err := GetIssueIDs(cmd.Context(), cmd)
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveError
	}
	return common.FilterValidArgs(ids, args, toComplete), cobra.ShellCompDirectiveNoFileComp
}

func deleteProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "delete")

	profile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	repository, err := repository.GetRepository(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	var merr errors.MultiError
	for _, issueID := range args {
		if common.WhatIf(log.ToContext(cmd.Context()), cmd, "Deleting issue %s", issueID) {
			err := profile.Delete(log.ToContext(cmd.Context()), cmd, repository.GetPath("issues", issueID), nil)
			if err != nil {
				if profile.ShouldStopOnError(cmd) {
					return errors.Join(errors.Errorf("Failed to delete issue %s", issueID), err)
				}
				merr.Append(err)
				continue
			}
			log.Infof("Issue %s deleted", issueID)
		}
	}
	if !merr.IsEmpty() && profile.ShouldWarnOnError(cmd) {
		fmt.Fprintf(os.Stderr, "Failed to delete these issues: %s\n", merr)
		return nil
	}
	if profile.ShouldIgnoreErrors(cmd) {
		log.Warnf("Failed to delete these issues, but ignoring errors: %s", merr)
		return nil
	}
	return merr.AsError()
}
