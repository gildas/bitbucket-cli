package restriction

import (
	"fmt"
	"slices"
	"strings"
)

// RestrictionFilter tells which branch restrictions to keep
//
// The criteria are combined with AND.
type RestrictionFilter struct {
	// Kind keeps the restrictions of this kind (e.g. push). It is applied by Bitbucket.
	Kind string

	// Patterns keeps the restrictions whose pattern is exactly one of these patterns (case-sensitive).
	//
	// A single pattern is applied by Bitbucket, several patterns are applied after the restrictions are retrieved,
	// as the Bitbucket API accepts only one.
	Patterns []string

	// Branch keeps the restrictions that apply to this branch:
	//   - glob restrictions whose pattern matches the branch, * matching any sequence of characters (including /),
	//   - branching_model restrictions whose branch type matches the branch, according to the repository's branching model.
	Branch string
}

// BranchingModel is the effective branching model of a repository
//
// It is used to evaluate the branching_model restrictions, which apply to a branch type rather than a pattern.
type BranchingModel struct {
	Development *BranchingModelBranch `json:"development,omitempty"`
	Production  *BranchingModelBranch `json:"production,omitempty"` // nil when the production branch is disabled
	BranchTypes []BranchingModelType  `json:"branch_types,omitempty"`
}

// BranchingModelBranch is the development or production branch of a branching model
type BranchingModelBranch struct {
	Name          string `json:"name"`
	UseMainBranch bool   `json:"use_mainbranch"`
}

// BranchingModelType is a branch type of a branching model (feature, bugfix, release, hotfix)
type BranchingModelType struct {
	Kind   string `json:"kind"`
	Prefix string `json:"prefix"`
}

// IsEmpty tells if the filter keeps all restrictions
func (filter RestrictionFilter) IsEmpty() bool {
	return len(filter.Kind) == 0 && len(filter.Patterns) == 0 && len(filter.Branch) == 0
}

// NoMatchMessage gets the message to show when no restriction matches the filter
//
// Example: "No restrictions match kind push and pattern dev"
func (filter RestrictionFilter) NoMatchMessage() string {
	if filter.IsEmpty() {
		return "No branch restriction found"
	}
	return "No restrictions match " + filter.String()
}

// String gets a string representation of this filter
//
// implements fmt.Stringer
func (filter RestrictionFilter) String() string {
	criteria := []string{}
	if len(filter.Kind) > 0 {
		criteria = append(criteria, "kind "+filter.Kind)
	}
	switch len(filter.Patterns) {
	case 0:
	case 1:
		criteria = append(criteria, "pattern "+filter.Patterns[0])
	default:
		criteria = append(criteria, "patterns "+strings.Join(filter.Patterns, ", "))
	}
	if len(filter.Branch) > 0 {
		criteria = append(criteria, "branch "+filter.Branch)
	}
	return strings.Join(criteria, " and ")
}

// Apply keeps the restrictions matching the patterns and the branch of this filter
//
// The kind is not checked, as Bitbucket filters it.
//
// The branching_model restrictions cannot be evaluated against the branch without the branching model,
// so when model is nil they are returned in unevaluated instead of matched.
func (filter RestrictionFilter) Apply(restrictions []Restriction, model *BranchingModel) (matched []Restriction, unevaluated []Restriction) {
	matched = make([]Restriction, 0, len(restrictions))
	unevaluated = []Restriction{}
	for _, restriction := range restrictions {
		if len(filter.Patterns) > 0 && !restriction.MatchesPattern(filter.Patterns...) {
			continue
		}
		if len(filter.Branch) > 0 {
			if restriction.IsBranchingModel() && model == nil {
				unevaluated = append(unevaluated, restriction)
				continue
			}
			if !restriction.AppliesTo(filter.Branch, model) {
				continue
			}
		}
		matched = append(matched, restriction)
	}
	return matched, unevaluated
}

// NeedsBranchingModel tells if the branching model is needed to apply this filter to the given restrictions
func (filter RestrictionFilter) NeedsBranchingModel(restrictions []Restriction) bool {
	return len(filter.Branch) > 0 && slices.ContainsFunc(restrictions, Restriction.IsBranchingModel)
}

// IsBranchingModel tells if this restriction applies to a branch type of the branching model rather than to a pattern
func (restriction Restriction) IsBranchingModel() bool {
	return restriction.BranchMatchKind == "branching_model"
}

// MatchesPattern tells if the pattern of this restriction is exactly one of the given patterns
//
// The branching_model restrictions have no pattern, so they never match.
func (restriction Restriction) MatchesPattern(patterns ...string) bool {
	return !restriction.IsBranchingModel() && slices.Contains(patterns, restriction.Pattern)
}

// AppliesTo tells if this restriction applies to the given branch
//
// A glob restriction applies if its pattern matches the branch (see MatchGlob).
// A branching_model restriction applies if the branch is of its branch type in the given branching model,
// it never applies if model is nil.
func (restriction Restriction) AppliesTo(branch string, model *BranchingModel) bool {
	if restriction.IsBranchingModel() {
		return model != nil && model.IsBranchOfType(branch, restriction.BranchType)
	}
	return MatchGlob(restriction.Pattern, branch)
}

// IsBranchOfType tells if the branch is of the given branch type in this branching model
//
// development and production designate a single branch, the other types designate the branches starting with their prefix.
func (model BranchingModel) IsBranchOfType(branch, branchType string) bool {
	switch branchType {
	case "development":
		return model.Development != nil && len(model.Development.Name) > 0 && model.Development.Name == branch
	case "production":
		return model.Production != nil && len(model.Production.Name) > 0 && model.Production.Name == branch
	default:
		index := slices.IndexFunc(model.BranchTypes, func(item BranchingModelType) bool { return item.Kind == branchType })
		return index >= 0 && len(model.BranchTypes[index].Prefix) > 0 && strings.HasPrefix(branch, model.BranchTypes[index].Prefix)
	}
}

// MatchGlob tells if the name matches the glob pattern of a branch restriction
//
// * matches any sequence of characters, including / (so * matches every branch and release/* matches release/1.0/hotfix),
// every other character matches itself (case-sensitive).
func MatchGlob(pattern, name string) bool {
	// Classic wildcard matching with backtracking on the last *
	patternIndex, nameIndex := 0, 0
	starIndex, starNameIndex := -1, 0
	for nameIndex < len(name) {
		switch {
		case patternIndex < len(pattern) && pattern[patternIndex] == '*':
			starIndex, starNameIndex = patternIndex, nameIndex
			patternIndex++
		case patternIndex < len(pattern) && pattern[patternIndex] == name[nameIndex]:
			patternIndex++
			nameIndex++
		case starIndex >= 0:
			starNameIndex++
			patternIndex, nameIndex = starIndex+1, starNameIndex
		default:
			return false
		}
	}
	for patternIndex < len(pattern) && pattern[patternIndex] == '*' {
		patternIndex++
	}
	return patternIndex == len(pattern)
}

// describeUnevaluated describes the restrictions that could not be evaluated, e.g. "123 (development), 456 (feature)"
func describeUnevaluated(restrictions []Restriction) string {
	descriptions := make([]string, 0, len(restrictions))
	for _, restriction := range restrictions {
		descriptions = append(descriptions, fmt.Sprintf("%d (%s)", restriction.ID, restriction.BranchType))
	}
	return strings.Join(descriptions, ", ")
}
