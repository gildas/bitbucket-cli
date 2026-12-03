package group

import (
	"fmt"
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/common"
)

// GroupsCache caches the groups of a workspace, as getting them via the 1.0 API is expensive
//
// The key is "groups:<profile>:<workspace>"
var GroupsCache = common.NewCache[Groups]("groups")

// groupCacheKey gets the key of the groups of a workspace in the GroupsCache
func groupCacheKey(profileName, workspaceSlug string) string {
	return fmt.Sprintf("groups:%s:%s", profileName, strings.ToLower(workspaceSlug))
}
