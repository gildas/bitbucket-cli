package artifact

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

var downloadCmd = &cobra.Command{
	Use:               "download [flags] <filename...>",
	Aliases:           []string{"get", "fetch"},
	Short:             "download artifacts by their <filename>.",
	ValidArgsFunction: common.WithArgsFileCompletion(downloadValidArgs),
	Args:              cobra.MinimumNArgs(1),
	RunE:              common.WithExpandedArgs(getProcess),
}

var downloadOptions struct {
	Destination string
	Progress    bool
}

func init() {
	Command.AddCommand(downloadCmd)

	downloadCmd.Flags().StringVar(&downloadOptions.Destination, "destination", "", "Destination folder to download the artifact to. Defaults to the current folder")
	downloadCmd.Flags().BoolVar(&downloadOptions.Progress, "progress", false, "Show progress")
	_ = downloadCmd.MarkFlagDirname("destination")
}

func downloadValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) != 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	names, err := GetArtifactNames(cmd.Context(), cmd)
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveError
	}
	return common.FilterValidArgs(names, args, toComplete), cobra.ShellCompDirectiveNoFileComp
}

func getProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "download")

	profile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	repository, err := repository.GetRepository(log.ToContext(cmd.Context()), cmd)
	if err != nil {
		return err
	}

	var merr errors.MultiError
	for _, artifactName := range args {
		if common.WhatIf(log.ToContext(cmd.Context()), cmd, "Downloading artifact %s to %s", artifactName, downloadOptions.Destination) {
			err := profile.Download(
				log.ToContext(cmd.Context()),
				cmd,
				repository.GetPath("downloads", artifactName),
				downloadOptions.Destination,
			)
			if err != nil {
				if profile.ShouldStopOnError(cmd) {
					return errors.Join(errors.Errorf("Failed to download artifact %s", artifactName), err)
				} else {
					merr.Append(err)
				}
			}
			log.Infof("Artifact %s downloaded", artifactName)
		}
	}
	if !merr.IsEmpty() && profile.ShouldWarnOnError(cmd) {
		fmt.Fprintf(os.Stderr, "Failed to download these artifacts: %s\n", merr)
		return nil
	}
	if profile.ShouldIgnoreErrors(cmd) {
		log.Warnf("Failed to download these artifacts, but ignoring errors: %s", merr)
		return nil
	}
	return merr.AsError()
}
