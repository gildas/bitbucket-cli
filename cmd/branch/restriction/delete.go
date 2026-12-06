package restriction

import (
	"fmt"
	"os"
	"strconv"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/repository"
	"github.com/gildas/go-core"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:               "delete [flags] <restriction-id...>",
	Aliases:           []string{"remove", "rm"},
	Short:             "delete branch restrictions by their <restriction-id>.",
	Args:              cobra.MinimumNArgs(1),
	ValidArgsFunction: common.WithArgsFileCompletion(deleteValidArgs),
	RunE:              common.WithExpandedArgs(deleteProcess),
}

func init() {
	Command.AddCommand(deleteCmd)
}

func deleteValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	// Several arguments can be given, FilterValidArgs removes the ones already given
	restrictions, err := GetRestrictions(cmd.Context(), cmd)
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveNoFileComp
	}
	ids := core.Map(restrictions, func(restriction Restriction) string { return strconv.FormatUint(restriction.ID, 10) })
	return common.FilterValidArgs(ids, args, toComplete), cobra.ShellCompDirectiveNoFileComp
}

func deleteProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "delete")

	prof, err := profile.GetProfileFromCommand(log.ToContext(cmd.Context()), cmd)
	if err != nil {
		return err
	}

	repo, err := repository.GetRepository(log.ToContext(cmd.Context()), cmd)
	if err != nil {
		return err
	}

	var merr errors.MultiError
	for _, restrictionID := range args {
		if common.WhatIf(log.ToContext(cmd.Context()), cmd, "Deleting branch restriction %s", restrictionID) {
			err := prof.Delete(log.ToContext(cmd.Context()), cmd, repo.GetPath("branch-restrictions", restrictionID), nil)
			if err != nil {
				if prof.ShouldStopOnError(cmd) {
					return errors.Join(errors.Errorf("Failed to delete branch restriction %s", restrictionID), err)
				}
				merr.Append(err)
				continue
			}
			log.Infof("Branch restriction %s deleted", restrictionID)
		}
	}
	if !merr.IsEmpty() && prof.ShouldWarnOnError(cmd) {
		fmt.Fprintf(os.Stderr, "Failed to delete these branch restrictions: %s\n", merr)
		return nil
	}
	if prof.ShouldIgnoreErrors(cmd) {
		log.Warnf("Failed to delete these branch restrictions, but ignoring errors: %s", merr)
		return nil
	}
	return merr.AsError()
}
