package plcommon

import (
	"context"
	"strconv"

	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/repository"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

type PipelineID struct {
	ID int `json:"build_number" mapstructure:"build_number"`
}

// GetPipelineIDs gets the IDs of the pipelines
//
// Only the latest pipeline is fetched, see GetPipelineIDsFromRepository
func GetPipelineIDs(context context.Context, cmd *cobra.Command, args []string, toComplete string) (ids []string, err error) {
	repository, err := repository.GetRepository(cmd.Context(), cmd)
	if err != nil {
		return []string{}, err
	}
	return GetPipelineIDsFromRepository(context, cmd, repository)
}

// GetPipelineIDsFromRepository gets the IDs of the pipelines of a repository
//
// Build numbers are sequential, so only the latest pipeline is fetched
// and all the IDs from 1 to its build number are returned
func GetPipelineIDsFromRepository(context context.Context, cmd *cobra.Command, repository *repository.Repository) (ids []string, err error) {
	log := logger.Must(logger.FromContext(context)).Child(nil, "getpipelines")

	log.Infof("Getting the latest pipeline")
	pipelines, err := profile.GetAllWithLimit[PipelineID](
		log.ToContext(context),
		cmd,
		repository.GetPath("pipelines?sort=-created_on"),
		1,
	)
	if err != nil {
		log.Errorf("Failed to get the latest pipeline", err)
		return []string{}, err
	}

	if len(pipelines) > 0 {
		// return all the IDs from 1 to the latest pipeline ID
		latestID := pipelines[0].ID
		ids = make([]string, 0, latestID)
		for i := 1; i <= latestID; i++ {
			ids = append(ids, strconv.Itoa(i))
		}
		return ids, nil
	}
	return []string{}, nil
}
