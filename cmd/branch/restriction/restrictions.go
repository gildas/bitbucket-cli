package restriction

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/repository"
	"github.com/spf13/cobra"
)

type Restrictions []Restriction

// GetHeaders gets the header for a table
//
// implements common.Tableables
func (restrictions Restrictions) GetHeaders(cmd *cobra.Command) []string {
	if len(restrictions) == 0 {
		return Restriction{}.GetHeaders(cmd)
	}

	headers := []string{"ID", "Kind", "Pattern", "Branch Match Kind"}
	hasBranchType := false
	hasUsers := false
	hasGroups := false
	for _, restriction := range restrictions {
		if len(restriction.BranchType) > 0 {
			hasBranchType = true
		}
		if len(restriction.Users) > 0 {
			hasUsers = true
		}
		if len(restriction.Groups) > 0 {
			hasGroups = true
		}
	}
	if hasBranchType {
		headers = append(headers, "Branch Type")
	}
	if hasUsers {
		headers = append(headers, "Users")
	}
	if hasGroups {
		headers = append(headers, "Groups")
	}
	return headers
}

// GetRowAt gets the row for a table
//
// implements common.Tableables
func (restrictions Restrictions) GetRowAt(index int, headers []string) []string {
	if index < 0 || index >= len(restrictions) {
		return []string{}
	}
	return restrictions[index].GetRow(headers)
}

// Size gets the number of elements
//
// implements common.Tableables
func (restrictions Restrictions) Size() int {
	return len(restrictions)
}

// GetRestrictions gets the branch restrictions of a repository
func GetRestrictions(ctx context.Context, cmd *cobra.Command) (restrictions []Restriction, err error) {
	repo, err := repository.GetRepository(ctx, cmd)
	if err != nil {
		return []Restriction{}, err
	}

	uripath := repo.GetPath("branch-restrictions")
	if cmd != nil && cmd.Flag("kind") != nil && cmd.Flag("kind").Changed {
		kind, err := cmd.Flags().GetString("kind")
		if err != nil {
			return []Restriction{}, err
		}
		uripath = fmt.Sprintf("%s?kind=%s", uripath, url.QueryEscape(kind))
	}
	return profile.GetAll[Restriction](ctx, cmd, uripath)
}

// GetRestrictionByID gets a specific branch restriction by ID
func GetRestrictionByID(ctx context.Context, cmd *cobra.Command, restrictionID string) (*Restriction, error) {
	repo, err := repository.GetRepository(ctx, cmd)
	if err != nil {
		return nil, err
	}

	restriction := &Restriction{}
	return restriction, profile.Current.Get(ctx, cmd, repo.GetPath("branch-restrictions", restrictionID), restriction)
}
