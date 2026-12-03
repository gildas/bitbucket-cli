package repository

import (
	"fmt"
	"os"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:               "delete [flags] <slug_or_uuid...>",
	Aliases:           []string{"remove", "rm"},
	Short:             "delete repositories by their <slug> or <uuid>.",
	Args:              cobra.MinimumNArgs(1),
	ValidArgsFunction: common.WithArgsFileCompletion(deleteValidArgs),
	PreRunE:           disableUnsupportedFlags,
	RunE:              common.WithExpandedArgs(deleteProcess),
}

func init() {
	Command.AddCommand(deleteCmd)

	deleteCmd.Flags().MarkHidden("repository")
	deleteCmd.SetHelpFunc(hideUnsupportedFlags)
}

func deleteValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	// Several arguments can be given, FilterValidArgs removes the ones already given
	slugs, err := GetRepositorySlugs(cmd.Context(), cmd)
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveError
	}
	return common.FilterValidArgs(slugs, args, toComplete), cobra.ShellCompDirectiveNoFileComp
}

func deleteProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "delete")

	profile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	var merr errors.MultiError
	for _, repositorySlug := range args {
		if common.WhatIf(log.ToContext(cmd.Context()), cmd, "Deleting repository %s", repositorySlug) {
			repository, err := GetRepositoryBySlugOrID(cmd.Context(), cmd, repositorySlug)
			if err != nil {
				if profile.ShouldStopOnError(cmd) {
					return errors.Join(
						errors.Errorf("failed to get repository: %s", repositorySlug),
						err,
					)
				}
				merr.Append(err)
				continue
			}
			err = profile.Delete(log.ToContext(cmd.Context()), cmd, repository.GetPath(), nil)
			if err != nil {
				if profile.ShouldStopOnError(cmd) {
					return errors.Join(errors.Errorf("Failed to delete repository %s", repositorySlug), err)
				}
				merr.Append(err)
				continue
			}
			log.Infof("Repository %s deleted", repository.GetPath())
		}
	}
	if !merr.IsEmpty() && profile.ShouldWarnOnError(cmd) {
		fmt.Fprintf(os.Stderr, "Failed to delete these repositories: %s\n", merr)
		return nil
	}
	if profile.ShouldIgnoreErrors(cmd) {
		log.Warnf("Failed to delete these repositories, but ignoring errors: %s", merr)
		return nil
	}
	return merr.AsError()
}
