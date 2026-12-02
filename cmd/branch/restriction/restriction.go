package restriction

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/group"
	"github.com/gildas/bitbucket-cli/cmd/user"
	"github.com/gildas/go-core"
	"github.com/gildas/go-errors"
	"github.com/spf13/cobra"
)

type Restriction struct {
	ID              uint64        `json:"id"                            mapstructure:"id"`
	Type            string        `json:"type"                          mapstructure:"type"`
	Kind            string        `json:"kind"                          mapstructure:"kind"`
	Pattern         string        `json:"pattern,omitempty"             mapstructure:"pattern"`
	BranchMatchKind string        `json:"branch_match_kind"             mapstructure:"branch_match_kind"`
	BranchType      string        `json:"branch_type,omitempty"         mapstructure:"branch_type"`
	Users           []user.User   `json:"users,omitempty"               mapstructure:"users"`
	Groups          []group.Group `json:"groups,omitempty"              mapstructure:"groups"`
	Links           common.Links  `json:"links"                         mapstructure:"links"`
}

// Command represents this folder's command
var Command = &cobra.Command{
	Use:   "restriction",
	Short: "Manage branch restrictions",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Restriction requires a subcommand:")
		for _, command := range cmd.Commands() {
			fmt.Println(command.Name())
		}
	},
}

var columns = common.Columns[Restriction]{
	{Name: "id", DefaultSorter: false, Compare: func(a, b Restriction) bool {
		return a.ID < b.ID
	}},
	{Name: "kind", DefaultSorter: true, Compare: func(a, b Restriction) bool {
		return strings.Compare(strings.ToLower(a.Kind), strings.ToLower(b.Kind)) == -1
	}},
	{Name: "pattern", DefaultSorter: false, Compare: func(a, b Restriction) bool {
		return strings.Compare(strings.ToLower(a.Pattern), strings.ToLower(b.Pattern)) == -1
	}},
	{Name: "branch_match_kind", DefaultSorter: false, Compare: func(a, b Restriction) bool {
		return strings.Compare(strings.ToLower(a.BranchMatchKind), strings.ToLower(b.BranchMatchKind)) == -1
	}},
	{Name: "branch_type", DefaultSorter: false, Compare: func(a, b Restriction) bool {
		return strings.Compare(strings.ToLower(a.BranchType), strings.ToLower(b.BranchType)) == -1
	}},
	{Name: "users", DefaultSorter: false, Compare: func(a, b Restriction) bool {
		return len(a.Users) < len(b.Users)
	}},
	{Name: "groups", DefaultSorter: false, Compare: func(a, b Restriction) bool {
		return len(a.Groups) < len(b.Groups)
	}},
}

var BranchTypes = []string{
	"production",
	"development",
	"bugfix",
	"release",
	"feature",
	"hotfix",
}

var BranchKinds = []string{
	"push",
	"force",
	"delete",
	"restrict_merges",
	"require_tasks_to_be_completed",
	"require_approvals_to_merge",
	"require_default_reviewer_approvals_to_merge",
	"require_no_changes_requested",
	"require_passing_builds_to_merge",
	"require_commits_behind",
	"reset_pullrequest_approvals_on_change",
	"smart_reset_pullrequest_approvals",
	"reset_pullrequest_changes_requested_on_change",
	"require_all_dependencies_merged",
	"enforce_merge_checks",
	"allow_auto_merge_when_builds_pass",
}

// GetType returns the restriction type
func (restriction Restriction) GetType() string {
	return "branchrestriction"
}

// GetHeaders gets the header for a table
//
// implements common.Tableable
func (restriction Restriction) GetHeaders(cmd *cobra.Command) []string {
	if cmd != nil && cmd.Flag("columns") != nil && cmd.Flag("columns").Changed {
		if columns, err := cmd.Flags().GetStringSlice("columns"); err == nil {
			return core.Map(columns, func(column string) string { return strings.ReplaceAll(column, "_", " ") })
		}
	}
	headers := []string{"ID", "Kind", "Pattern", "Branch Match Kind"}
	if len(restriction.BranchType) > 0 {
		headers = append(headers, "Branch Type")
	}
	if len(restriction.Users) > 0 {
		headers = append(headers, "Users")
	}
	if len(restriction.Groups) > 0 {
		headers = append(headers, "Groups")
	}
	return headers
}

// GetRow gets the row for a table
//
// implements common.Tableable
func (restriction Restriction) GetRow(headers []string) []string {
	var row []string

	for _, header := range headers {
		switch strings.ToLower(header) {
		case "id":
			row = append(row, fmt.Sprintf("%d", restriction.ID))
		case "kind":
			row = append(row, restriction.Kind)
		case "pattern":
			row = append(row, restriction.Pattern)
		case "branch_match_kind", "branch match kind":
			row = append(row, restriction.BranchMatchKind)
		case "branch_type", "branch type":
			row = append(row, restriction.BranchType)
		case "users":
			row = append(row, strings.Join(core.Map(restriction.Users, func(user user.User) string { return user.String() }), ", "))
		case "groups":
			row = append(row, strings.Join(core.Map(restriction.Groups, func(group group.Group) string { return group.String() }), ", "))
		}
	}
	return row
}

// Validate validates a Restriction
func (restriction *Restriction) Validate() error {
	var merr errors.MultiError

	return merr.AsError()
}

// String gets a string representation of this Restriction
//
// implements fmt.Stringer
func (restriction Restriction) String() string {
	if restriction.Pattern != "" {
		return restriction.Pattern
	}
	return restriction.BranchType
}

// MarshalJSON custom JSON marshalling for Restriction
//
// implements json.Marshaler
func (restriction Restriction) MarshalJSON() ([]byte, error) {
	type surrogate Restriction
	data, err := json.Marshal(struct {
		Type string `json:"type"`
		surrogate
	}{
		Type:      restriction.GetType(),
		surrogate: surrogate(restriction),
	})
	return data, errors.JSONMarshalError.Wrap(err)
}

// UnmarshalJSON custom JSON unmarshalling for Restriction
//
// implements json.Unmarshaler
func (restriction *Restriction) UnmarshalJSON(data []byte) error {
	type surrogate Restriction
	var inner struct {
		Type string `json:"type"`
		surrogate
	}

	if err := json.Unmarshal(data, &inner); err != nil {
		return errors.JSONUnmarshalError.WrapIfNotMe(err)
	}
	if inner.Type != restriction.GetType() {
		return errors.JSONUnmarshalError.Wrap(errors.InvalidType.With(inner.Type, restriction.GetType()))
	}
	*restriction = Restriction(inner.surrogate)
	return nil
}
