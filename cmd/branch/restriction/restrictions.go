package restriction

import (
	"context"
	"net/url"

	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/repository"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

type Restrictions []Restriction

// GetHeaders gets the header for a table
//
// implements common.Tableables
func (restrictions Restrictions) GetHeaders(cmd *cobra.Command) []string {
	if len(restrictions) == 0 || (cmd != nil && cmd.Flag("columns") != nil && cmd.Flag("columns").Changed) {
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
//
// If the command has a --kind flag, only the restrictions of that kind are returned.
func GetRestrictions(ctx context.Context, cmd *cobra.Command) (restrictions []Restriction, err error) {
	filter := RestrictionFilter{}
	if cmd != nil && cmd.Flag("kind") != nil && cmd.Flag("kind").Changed {
		if filter.Kind, err = cmd.Flags().GetString("kind"); err != nil {
			return []Restriction{}, err
		}
	}
	restrictions, _, err = FindRestrictions(ctx, cmd, filter)
	return restrictions, err
}

// FindRestrictions gets the branch restrictions of a repository that match the given filter
//
// The kind and a single pattern are filtered by Bitbucket, several patterns and the branch are filtered here.
//
// When the filter has a branch, the repository's branching model is retrieved to evaluate the branching_model restrictions.
// If it cannot be retrieved, these restrictions are returned in unevaluated instead of restrictions.
func FindRestrictions(ctx context.Context, cmd *cobra.Command, filter RestrictionFilter) (restrictions []Restriction, unevaluated []Restriction, err error) {
	log := logger.Must(logger.FromContext(ctx)).Child("restriction", "find")

	repo, err := repository.GetRepository(ctx, cmd)
	if err != nil {
		return []Restriction{}, []Restriction{}, err
	}

	uripath := repo.GetPath("branch-restrictions")
	query := url.Values{}
	if len(filter.Kind) > 0 {
		query.Set("kind", filter.Kind)
	}
	if len(filter.Patterns) == 1 {
		query.Set("pattern", filter.Patterns[0]) // exact match, Bitbucket accepts only one pattern
	}
	if len(query) > 0 {
		uripath = uripath + "?" + query.Encode()
	}
	if restrictions, err = profile.GetAll[Restriction](ctx, cmd, uripath); err != nil {
		return []Restriction{}, []Restriction{}, err
	}

	var model *BranchingModel
	if filter.NeedsBranchingModel(restrictions) {
		if model, err = GetBranchingModel(ctx, cmd, repo); err != nil {
			log.Warnf("Failed to get the branching model of repository %s, branching_model restrictions cannot be evaluated: %s", repo.Slug, err)
			model = nil
		}
	}
	restrictions, unevaluated = filter.Apply(restrictions, model)
	return restrictions, unevaluated, nil
}

// GetBranchingModel gets the effective branching model of a repository
//
// The effective branching model is the repository's own branching model, or its project's one if the repository inherits it.
func GetBranchingModel(ctx context.Context, cmd *cobra.Command, repo *repository.Repository) (*BranchingModel, error) {
	model := &BranchingModel{}
	if err := profile.Current.Get(ctx, cmd, repo.GetPath("effective-branching-model"), model); err != nil {
		return nil, err
	}
	return model, nil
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
