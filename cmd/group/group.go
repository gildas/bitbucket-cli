package group

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/user"
	"github.com/gildas/bitbucket-cli/cmd/workspace"
	"github.com/gildas/go-core"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

// Group represents a Bitbucket group
//
// Note: Groups are only available via the Bitbucket 1.0 API, which is deprecated but still supported for groups.
//
// See: https://support.atlassian.com/bitbucket-cloud/docs/groups-endpoint/
type Group struct {
	Name                    string       `json:"name"                                mapstructure:"name"`
	Slug                    string       `json:"slug"                                mapstructure:"slug"`
	Permission              string       `json:"permission,omitempty"                mapstructure:"permission"`
	AutoAdd                 bool         `json:"auto_add,omitempty"                  mapstructure:"auto_add"`
	EmailForwardingDisabled bool         `json:"email_forwarding_disabled,omitempty" mapstructure:"email_forwarding_disabled"`
	Owner                   *user.User   `json:"owner,omitempty"                     mapstructure:"owner"`
	Members                 []user.User  `json:"members,omitempty"                   mapstructure:"members"`
	Links                   common.Links `json:"links"                               mapstructure:"links"`
}

// Permissions are the permissions a group can be granted
var Permissions = []string{"read", "write", "admin"}

// Command represents this folder's command
var Command = &cobra.Command{
	Use:   "group",
	Short: "Manage groups",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Group requires a subcommand:")
		for _, command := range cmd.Commands() {
			fmt.Println(command.Name())
		}
	},
}

var columns = common.Columns[Group]{
	{Name: "name", DefaultSorter: true, Compare: func(a, b Group) bool {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) == -1
	}},
	{Name: "slug", DefaultSorter: false, Compare: func(a, b Group) bool {
		return strings.Compare(strings.ToLower(a.Slug), strings.ToLower(b.Slug)) == -1
	}},
	{Name: "permission", DefaultSorter: false, Compare: func(a, b Group) bool {
		return strings.Compare(strings.ToLower(a.Permission), strings.ToLower(b.Permission)) == -1
	}},
	{Name: "auto_add", DefaultSorter: false, Compare: func(a, b Group) bool {
		return !a.AutoAdd && b.AutoAdd
	}},
	{Name: "owner", DefaultSorter: false, Compare: func(a, b Group) bool {
		return strings.Compare(strings.ToLower(a.OwnerName()), strings.ToLower(b.OwnerName())) == -1
	}},
	{Name: "members", DefaultSorter: false, Compare: func(a, b Group) bool {
		return len(a.Members) < len(b.Members)
	}},
}

// GetHeaders gets the header for a table
//
// implements common.Tableable
func (group Group) GetHeaders(cmd *cobra.Command) []string {
	if cmd != nil && cmd.Flag("columns") != nil && cmd.Flag("columns").Changed {
		if columns, err := cmd.Flags().GetStringSlice("columns"); err == nil {
			return core.Map(columns, func(column string) string { return strings.ReplaceAll(column, "_", " ") })
		}
	}
	return []string{"Name", "Slug", "Permission", "Members"}
}

// GetRow gets the row for a table
//
// implements common.Tableable
func (group Group) GetRow(headers []string) []string {
	var row []string

	for _, header := range headers {
		switch strings.ToLower(header) {
		case "name":
			row = append(row, group.Name)
		case "slug":
			row = append(row, group.Slug)
		case "permission":
			if len(group.Permission) == 0 {
				row = append(row, " ")
			} else {
				row = append(row, group.Permission)
			}
		case "auto add", "auto-add", "auto_add":
			row = append(row, fmt.Sprintf("%t", group.AutoAdd))
		case "owner":
			if owner := group.OwnerName(); len(owner) > 0 {
				row = append(row, owner)
			} else {
				row = append(row, " ")
			}
		case "members":
			row = append(row, fmt.Sprintf("%d", len(group.Members)))
		}
	}
	return row
}

// OwnerName gets the name of the owner of the group, if any
func (group Group) OwnerName() string {
	if group.Owner == nil {
		return ""
	}
	return group.Owner.Name
}

// String gets a string representation of this group
//
// implements fmt.Stringer
func (group Group) String() string {
	if group.Name == "" {
		return group.Slug
	}
	return group.Name
}

// getWorkspaceSlug gets the workspace slug from the command (flag, git config, or profile)
//
// The 1.0 API only supports lower case workspace slugs.
func getWorkspaceSlug(context context.Context, cmd *cobra.Command) (string, error) {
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
func GetGroups(context context.Context, cmd *cobra.Command, workspaceSlug string) (groups []Group, err error) {
	workspaceSlug = strings.ToLower(workspaceSlug)
	log := logger.Must(logger.FromContext(context)).Child("group", "list", "workspace", workspaceSlug)

	profile, err := profile.GetProfileFromCommand(context, cmd)
	if err != nil {
		return nil, err
	}

	cacheKey := groupCacheKey(profile.Name, workspaceSlug)
	if cached, err := GroupsCache.Get(cacheKey); err == nil {
		log.Debugf("Groups of workspace %s found in cache", workspaceSlug)
		return slices.Clone(*cached), nil // the cached slice must not be modified by the callers
	}

	// The 1.0 API is not paginated, it returns an array of groups
	err = profile.Get(
		log.ToContext(context),
		cmd,
		fmt.Sprintf("/1.0/groups/%s/", workspaceSlug),
		&groups,
	)
	if err != nil {
		return nil, err
	}
	_ = GroupsCache.Set(Groups(groups), cacheKey)
	return groups, nil
}

// updateCachedGroup adds or replaces the group identified by slug in the cached groups of a workspace
//
// If the groups of the workspace are not cached, nothing happens, the next GetGroups will fetch them all.
//
// If the given group has no members or owner (the 1.0 API does not always return them), the cached ones are kept.
func updateCachedGroup(context context.Context, cmd *cobra.Command, workspaceSlug, slug string, group Group) {
	log := logger.Must(logger.FromContext(context)).Child("group", "cache", "workspace", workspaceSlug)

	profile, err := profile.GetProfileFromCommand(context, cmd)
	if err != nil {
		return
	}
	cacheKey := groupCacheKey(profile.Name, workspaceSlug)
	cached, err := GroupsCache.Get(cacheKey)
	if err != nil {
		return
	}
	groups := slices.Clone(*cached) // the cached slice must not be modified in place
	for index, cachedGroup := range groups {
		if strings.EqualFold(cachedGroup.Slug, slug) {
			if len(group.Members) == 0 {
				group.Members = cachedGroup.Members
			}
			if group.Owner == nil {
				group.Owner = cachedGroup.Owner
			}
			groups[index] = group
			log.Debugf("Updating group %s in cache", group.Slug)
			_ = GroupsCache.Set(groups, cacheKey)
			return
		}
	}
	log.Debugf("Adding group %s to cache", group.Slug)
	_ = GroupsCache.Set(append(groups, group), cacheKey)
}

// GetGroup gets a group by its slug or name from the given workspace
//
// The 1.0 API does not have an endpoint to get a single group,
// and its filter endpoint (/1.0/groups?group=workspace/slug) is unreliable and omits the members,
// so we list the groups of the workspace and look for the one we want.
func GetGroup(context context.Context, cmd *cobra.Command, workspaceSlug, groupSlug string) (group *Group, err error) {
	groups, err := GetGroups(context, cmd, workspaceSlug)
	if err != nil {
		return nil, err
	}
	for _, group := range groups {
		if strings.EqualFold(group.Slug, groupSlug) || strings.EqualFold(group.Name, groupSlug) {
			return &group, nil
		}
	}
	return nil, errors.NotFound.With("group", groupSlug)
}

// GetGroupSlugs gets the slugs of the groups in the workspace given in the command
func GetGroupSlugs(context context.Context, cmd *cobra.Command, args []string, toComplete string) (slugs []string, err error) {
	log := logger.Must(logger.FromContext(context)).Child("group", "slugs")

	workspace, err := getWorkspaceSlug(context, cmd)
	if err != nil {
		log.Warnf("No workspace given")
		return
	}

	log.Infof("Getting all groups from workspace %s", workspace)
	groups, err := GetGroups(context, cmd, workspace)
	if err != nil {
		log.Errorf("Failed to get groups", err)
		return
	}
	slugs = core.Map(groups, func(group Group) string { return group.Slug })
	core.Sort(slugs, func(a, b string) bool { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) == -1 })
	return slugs, nil
}

// disableUnsupportedFlags disables the flags that are not supported by the group command
func disableUnsupportedFlags(cmd *cobra.Command, args []string) error {
	if cmd.Flags().Changed("repository") {
		return fmt.Errorf("the --repository flag is not supported by the group command")
	}
	return nil
}

// hideUnsupportedFlags hides the flags that are not supported by the group command
func hideUnsupportedFlags(cmd *cobra.Command, args []string) {
	_ = cmd.Flags().MarkHidden("repository")
	cmd.Parent().HelpFunc()(cmd, args)
}
