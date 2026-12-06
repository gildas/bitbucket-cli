package common

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/go-logger"
)

// GroupsCache caches the groups of a workspace, as getting them via the 1.0 API is expensive
//
// The groups are cached as the raw JSON returned by Bitbucket, so the group package and its sub-packages
// (like group/member) can share the same cache and decode the groups in their own types
// without importing each other.
//
// The key is "groups:<profile>:<workspace>"
var GroupsCache = common.NewCache[json.RawMessage]("groups")

// GroupsCacheKey gets the key of the groups of a workspace in the GroupsCache
func GroupsCacheKey(profileName, workspaceSlug string) string {
	return fmt.Sprintf("groups:%s:%s", profileName, strings.ToLower(workspaceSlug))
}

// InvalidateCachedGroups removes the cached groups of a workspace for a profile
//
// It is called after a group or its members are changed, so the next GetGroups fetches the groups from Bitbucket
// instead of returning stale data. A failure is only logged, as the cache expires anyway.
func InvalidateCachedGroups(context context.Context, profileName, workspaceSlug string) {
	log := logger.Must(logger.FromContext(context)).Child("group", "cache", "workspace", workspaceSlug)

	if err := GroupsCache.Delete(GroupsCacheKey(profileName, workspaceSlug)); err != nil {
		log.Warnf("Failed to invalidate the cached groups of workspace %s: %s", workspaceSlug, err)
		return
	}
	log.Debugf("Invalidated the cached groups of workspace %s", workspaceSlug)
}
