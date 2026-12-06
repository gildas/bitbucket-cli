package member

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/common"
	grcommon "github.com/gildas/bitbucket-cli/cmd/group/common"
	"github.com/gildas/bitbucket-cli/cmd/user"
	"github.com/gildas/bitbucket-cli/cmd/workspace"
	"github.com/gildas/go-core"
	"github.com/gildas/go-errors"
	"github.com/spf13/cobra"
)

// group holds the parts of a Bitbucket group needed to manage its members.
type group struct {
	Name    string      `json:"name"    mapstructure:"name"`
	Slug    string      `json:"slug"    mapstructure:"slug"`
	Members []user.User `json:"members" mapstructure:"members"`
}

// Command represents this folder's command
var Command = &cobra.Command{
	Use:   "member",
	Short: "Manage group members",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Member requires a subcommand:")
		for _, command := range cmd.Commands() {
			fmt.Println(command.Name())
		}
	},
}

var columns = common.Columns[user.User]{
	{Name: "id", DefaultSorter: true, Compare: func(a, b user.User) bool {
		return strings.Compare(strings.ToLower(a.ID.String()), strings.ToLower(b.ID.String())) == -1
	}},
	{Name: "username", DefaultSorter: false, Compare: func(a, b user.User) bool {
		return strings.Compare(strings.ToLower(a.Username), strings.ToLower(b.Username)) == -1
	}},
	{Name: "name", DefaultSorter: false, Compare: func(a, b user.User) bool {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) == -1
	}},
	{Name: "nickname", DefaultSorter: false, Compare: func(a, b user.User) bool {
		return strings.Compare(strings.ToLower(a.Nickname), strings.ToLower(b.Nickname)) == -1
	}},
	{Name: "account", DefaultSorter: false, Compare: func(a, b user.User) bool {
		return strings.Compare(strings.ToLower(a.AccountID), strings.ToLower(b.AccountID)) == -1
	}},
	{Name: "created_on", DefaultSorter: false, Compare: func(a, b user.User) bool {
		return a.CreatedOn.Before(b.CreatedOn)
	}},
	{Name: "account_status", DefaultSorter: false, Compare: func(a, b user.User) bool {
		return strings.Compare(strings.ToLower(a.AccountStatus), strings.ToLower(b.AccountStatus)) == -1
	}},
}

// getGroup gets the group with its members from the cached groups of the workspace
func getGroup(context context.Context, cmd *cobra.Command, workspaceSlug, groupSlug string) (*group, error) {
	return grcommon.GetGroup[group](context, cmd, workspaceSlug, groupSlug)
}

// matchUser tells if the given user matches the given identifier
//
// The identifier can be the user UUID, Account ID, nickname, or display name.
func matchUser(user user.User, identifier string) bool {
	if id, err := common.ParseUUID(identifier); err == nil {
		return user.ID == id
	}
	return user.AccountID == identifier || strings.EqualFold(user.Nickname, identifier) || strings.EqualFold(user.Name, identifier)
}

// findUser finds the user matching the given identifier in the given users
func findUser(users []user.User, identifier string) (*user.User, error) {
	for _, user := range users {
		if matchUser(user, identifier) {
			return &user, nil
		}
	}
	return nil, errors.NotFound.With("user", identifier)
}

// memberPath gets the 1.0 API path of a group member
//
// The 1.0 API identifies the member by its Account ID or its UUID (with the curly braces).
func memberPath(workspaceSlug, groupSlug string, member user.User) string {
	memberID := member.AccountID
	if len(memberID) == 0 {
		memberID = member.ID.String()
	}
	return fmt.Sprintf("/1.0/groups/%s/%s/members/%s/", workspaceSlug, url.PathEscape(groupSlug), url.PathEscape(memberID))
}

// getWorkspaceMembers gets the users that are members of the workspace given in the command
func getWorkspaceMembers(context context.Context, cmd *cobra.Command) ([]user.User, error) {
	ws, err := workspace.GetWorkspace(context, cmd)
	if err != nil {
		return nil, err
	}
	members, err := ws.GetMembers(context, cmd)
	if err != nil {
		return nil, err
	}
	return core.Map(members, func(member workspace.Member) user.User { return member.User }), nil
}

// getNicknames gets the sorted nicknames of the given users
func getNicknames(users []user.User) []string {
	nicknames := core.Map(users, func(user user.User) string { return user.Nickname })
	core.Sort(nicknames, func(a, b string) bool { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) == -1 })
	return nicknames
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
