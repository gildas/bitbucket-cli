package common

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/workspace"
	"github.com/gildas/go-core"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

// GroupSlug is the minimal representation of a group, used to find groups and complete their slugs
type GroupSlug struct {
	Name string `json:"name" mapstructure:"name"`
	Slug string `json:"slug" mapstructure:"slug"`
}

// GetWorkspaceSlug gets the workspace slug from the command (flag, git config, or profile)
//
// The 1.0 API only supports lower case workspace slugs.
func GetWorkspaceSlug(context context.Context, cmd *cobra.Command) (string, error) {
	workspaceName, err := workspace.GetWorkspaceName(context, cmd)
	if err != nil {
		return "", err
	}
	return strings.ToLower(workspaceName), nil
}

// GetGroups gets the groups of the given workspace
//
// The groups are cached in GroupsCache.
//
// The workspace slug is converted to lower case as the 1.0 API only supports lower case workspace slugs.
func GetGroups[T any](context context.Context, cmd *cobra.Command, workspaceSlug string) (groups []T, err error) {
	workspaceSlug = strings.ToLower(workspaceSlug)
	log := logger.Must(logger.FromContext(context)).Child("group", "list", "workspace", workspaceSlug)

	profile, err := profile.GetProfileFromCommand(context, cmd)
	if err != nil {
		return nil, err
	}

	var raw json.RawMessage

	cacheKey := GroupsCacheKey(profile.Name, workspaceSlug)
	if cached, err := GroupsCache.Get(cacheKey); err == nil {
		log.Debugf("Groups of workspace %s found in cache", workspaceSlug)
		raw = *cached
	} else {
		// The 1.0 API is not paginated, it returns an array of groups
		err = profile.Get(
			log.ToContext(context),
			cmd,
			fmt.Sprintf("/1.0/groups/%s/", workspaceSlug),
			&raw,
		)
		if err != nil {
			return nil, err
		}
		_ = GroupsCache.Set(raw, cacheKey)
	}

	if err = json.Unmarshal(raw, &groups); err != nil {
		return nil, errors.JSONUnmarshalError.Wrap(err)
	}
	return groups, nil
}

// GetGroup gets a group by its slug or name from the given workspace, decoded as T
//
// The 1.0 API does not have an endpoint to get a single group,
// and its filter endpoint (/1.0/groups?group=workspace/slug) is unreliable and omits the members,
// so we list the groups of the workspace and look for the one we want.
func GetGroup[T any](context context.Context, cmd *cobra.Command, workspaceSlug, groupSlug string) (*T, error) {
	// Both calls read the same cached JSON, the second one does not hit Bitbucket
	slugs, err := GetGroups[GroupSlug](context, cmd, workspaceSlug)
	if err != nil {
		return nil, err
	}
	groups, err := GetGroups[T](context, cmd, workspaceSlug)
	if err != nil {
		return nil, err
	}
	for index, slug := range slugs {
		if strings.EqualFold(slug.Slug, groupSlug) || strings.EqualFold(slug.Name, groupSlug) {
			return &groups[index], nil
		}
	}
	return nil, errors.NotFound.With("group", groupSlug)
}

// GetGroupSlugs gets the slugs of the groups in the workspace given in the command
func GetGroupSlugs(context context.Context, cmd *cobra.Command, args []string, toComplete string) (slugs []string, err error) {
	log := logger.Must(logger.FromContext(context)).Child("group", "slugs")

	workspaceSlug, err := GetWorkspaceSlug(context, cmd)
	if err != nil {
		log.Warnf("No workspace given")
		return
	}

	log.Infof("Getting all groups from workspace %s", workspaceSlug)
	groups, err := GetGroups[GroupSlug](context, cmd, workspaceSlug)
	if err != nil {
		log.Errorf("Failed to get groups", err)
		return nil, err
	}
	slugs = core.Map(groups, func(group GroupSlug) string { return group.Slug })
	core.Sort(slugs, func(a, b string) bool { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) == -1 })
	return slugs, nil
}
