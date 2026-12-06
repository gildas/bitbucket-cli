package cache

import (
	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var clearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear the cache",
	Args:  cobra.NoArgs,
	Run:   clearProcess,
}

func init() {
	Command.AddCommand(clearCmd)
}

func clearProcess(cmd *cobra.Command, args []string) {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "clear")

	log.Infof("Clearing the cache (the authentication tokens are kept)")
	err := common.ClearCaches()
	if err != nil {
		log.Errorf("Failed to clear the cache: %s", err)
	}
}
