package plcommon

import (
	"context"
	"fmt"

	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/repository"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

type PipelineID struct {
	ID int `json:"build_number" mapstructure:"build_number"`
}

// GetPipelineIDs gets the IDs of the pipelines
func GetPipelineIDs(context context.Context, cmd *cobra.Command, args []string, toComplete string) (ids []string, err error) {
	log := logger.Must(logger.FromContext(context)).Child(nil, "getpipelines")

	repository, err := repository.GetRepository(cmd.Context(), cmd)
	if err != nil {
		return []string{}, err
	}

	log.Infof("Getting most recent pipeline")
	pipelines, err := profile.GetAllWithLimit[PipelineID](
		log.ToContext(context),
		cmd,
		repository.GetPath("pipelines?sort=-created_on"),
		1,
	)
	if err != nil {
		log.Errorf("Failed to get pipelines", err)
		return []string{}, err
	}

	if len(pipelines) == 0 {
		return []string{}, nil
	}
	for id := range pipelines[0].ID {
		ids = append(ids, fmt.Sprintf("%d", id+1))
	}
	return ids, nil
}
