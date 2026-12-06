package restriction

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCanMatchGlob(t *testing.T) {
	tests := []struct {
		pattern string
		name    string
		matches bool
	}{
		{"develop", "develop", true},
		{"develop", "dev", false},
		{"dev", "develop", false},
		{"develop", "Develop", false},
		{"*", "develop", true},
		{"*", "feature/login", true},
		{"*", "", true},
		{"dev*", "dev", true},
		{"dev*", "develop", true},
		{"dev*", "feature/dev", false},
		{"release/*", "release/1.0", true},
		{"release/*", "release/1.0/hotfix", true},
		{"release/*", "release", false},
		{"*/login", "feature/login", true},
		{"*/login", "feature/login/2", false},
		{"feature/*-fix", "feature/ui-fix", true},
		{"feature/*-fix", "feature/ui-fix-2", false},
		{"a*b*c", "aXbYbZc", true},
		{"a*b*c", "aXcYb", false},
		{"**", "anything", true},
		{"", "", true},
		{"", "develop", false},
		{"develop", "", false},
	}
	for _, test := range tests {
		assert.Equalf(t, test.matches, MatchGlob(test.pattern, test.name), "MatchGlob(%q, %q)", test.pattern, test.name)
	}
}

func TestCanTellBranchOfType(t *testing.T) {
	model := BranchingModel{
		Development: &BranchingModelBranch{Name: "develop"},
		Production:  &BranchingModelBranch{Name: "master", UseMainBranch: true},
		BranchTypes: []BranchingModelType{
			{Kind: "feature", Prefix: "feature/"},
			{Kind: "hotfix", Prefix: "hotfix/"},
		},
	}
	assert.True(t, model.IsBranchOfType("develop", "development"))
	assert.False(t, model.IsBranchOfType("dev", "development"))
	assert.True(t, model.IsBranchOfType("master", "production"))
	assert.False(t, model.IsBranchOfType("develop", "production"))
	assert.True(t, model.IsBranchOfType("feature/login", "feature"))
	assert.False(t, model.IsBranchOfType("feature", "feature"))
	assert.False(t, model.IsBranchOfType("bugfix/login", "bugfix"), "bugfix is not an active branch type")
	assert.False(t, model.IsBranchOfType("develop", "unknown"))

	disabled := BranchingModel{Development: &BranchingModelBranch{Name: "develop"}}
	assert.False(t, disabled.IsBranchOfType("master", "production"), "production is disabled")
	assert.False(t, BranchingModel{}.IsBranchOfType("develop", "development"))
	assert.False(t, BranchingModel{Development: &BranchingModelBranch{}}.IsBranchOfType("", "development"), "an empty development name matches nothing")
}

func TestCanUnmarshalBranchingModel(t *testing.T) {
	payload := `{
		"type": "effective_repo_branching_model",
		"development": {"name": "develop", "use_mainbranch": false, "branch": {"type": "branch", "name": "develop"}},
		"production": {"name": "master", "use_mainbranch": true},
		"branch_types": [{"kind": "feature", "prefix": "feature/"}, {"kind": "release", "prefix": "release/"}],
		"links": {}
	}`
	model := BranchingModel{}
	require.NoError(t, json.Unmarshal([]byte(payload), &model))
	require.NotNil(t, model.Development)
	assert.Equal(t, "develop", model.Development.Name)
	require.NotNil(t, model.Production)
	assert.True(t, model.Production.UseMainBranch)
	assert.Len(t, model.BranchTypes, 2)
	assert.True(t, model.IsBranchOfType("release/1.0", "release"))
}

func testRestrictions() []Restriction {
	return []Restriction{
		{ID: 1, Kind: "push", Pattern: "develop", BranchMatchKind: "glob"},
		{ID: 2, Kind: "delete", Pattern: "develop", BranchMatchKind: "glob"},
		{ID: 3, Kind: "push", Pattern: "master", BranchMatchKind: "glob"},
		{ID: 4, Kind: "push", Pattern: "dev*", BranchMatchKind: "glob"},
		{ID: 5, Kind: "force", Pattern: "*", BranchMatchKind: "glob"},
		{ID: 6, Kind: "push", BranchMatchKind: "branching_model", BranchType: "development"},
		{ID: 7, Kind: "push", BranchMatchKind: "branching_model", BranchType: "feature"},
		{ID: 8, Kind: "push", Pattern: "release/*", BranchMatchKind: "glob"},
	}
}

func ids(restrictions []Restriction) []uint64 {
	result := make([]uint64, 0, len(restrictions))
	for _, restriction := range restrictions {
		result = append(result, restriction.ID)
	}
	return result
}

func TestCanFilterByPattern(t *testing.T) {
	matched, unevaluated := RestrictionFilter{Patterns: []string{"develop"}}.Apply(testRestrictions(), nil)
	assert.Equal(t, []uint64{1, 2}, ids(matched), "the pattern is an exact match, dev* and * are not included")
	assert.Empty(t, unevaluated)

	matched, _ = RestrictionFilter{Patterns: []string{"develop", "master"}}.Apply(testRestrictions(), nil)
	assert.Equal(t, []uint64{1, 2, 3}, ids(matched))

	matched, _ = RestrictionFilter{Patterns: []string{"dev*"}}.Apply(testRestrictions(), nil)
	assert.Equal(t, []uint64{4}, ids(matched), "the pattern is not a glob, dev* is matched literally")

	matched, _ = RestrictionFilter{Patterns: []string{"Develop"}}.Apply(testRestrictions(), nil)
	assert.Empty(t, matched, "the pattern is case-sensitive")
	assert.NotNil(t, matched, "an empty result should be an empty slice, so it is printed as [] in JSON")

	matched, _ = RestrictionFilter{Patterns: []string{""}}.Apply(testRestrictions(), nil)
	assert.Empty(t, matched, "branching_model restrictions have no pattern and never match")
}

func TestCanFilterByBranch(t *testing.T) {
	model := &BranchingModel{
		Development: &BranchingModelBranch{Name: "develop"},
		BranchTypes: []BranchingModelType{{Kind: "feature", Prefix: "feature/"}},
	}

	matched, unevaluated := RestrictionFilter{Branch: "develop"}.Apply(testRestrictions(), model)
	assert.Equal(t, []uint64{1, 2, 4, 5, 6}, ids(matched), "develop, dev*, * and the development branch type cover develop")
	assert.Empty(t, unevaluated)

	matched, _ = RestrictionFilter{Branch: "feature/login"}.Apply(testRestrictions(), model)
	assert.Equal(t, []uint64{5, 7}, ids(matched))

	matched, _ = RestrictionFilter{Branch: "release/1.0"}.Apply(testRestrictions(), model)
	assert.Equal(t, []uint64{5, 8}, ids(matched))

	matched, _ = RestrictionFilter{Branch: "main"}.Apply(testRestrictions(), model)
	assert.Equal(t, []uint64{5}, ids(matched))
}

func TestCanFilterByBranchWithoutBranchingModel(t *testing.T) {
	matched, unevaluated := RestrictionFilter{Branch: "develop"}.Apply(testRestrictions(), nil)
	assert.Equal(t, []uint64{1, 2, 4, 5}, ids(matched))
	assert.Equal(t, []uint64{6, 7}, ids(unevaluated), "branching_model restrictions cannot be evaluated without the model")
	assert.Equal(t, "6 (development), 7 (feature)", describeUnevaluated(unevaluated))

	matched, unevaluated = RestrictionFilter{}.Apply(testRestrictions(), nil)
	assert.Len(t, matched, len(testRestrictions()), "without a branch, branching_model restrictions are kept")
	assert.Empty(t, unevaluated)
}

func TestCanFilterByPatternAndBranch(t *testing.T) {
	matched, unevaluated := RestrictionFilter{Patterns: []string{"dev*", "master"}, Branch: "develop"}.Apply(testRestrictions(), nil)
	assert.Equal(t, []uint64{4}, ids(matched), "the criteria are combined with AND")
	assert.Empty(t, unevaluated, "branching_model restrictions are excluded by the pattern before being evaluated")
}

func TestCanTellIfBranchingModelIsNeeded(t *testing.T) {
	assert.True(t, RestrictionFilter{Branch: "develop"}.NeedsBranchingModel(testRestrictions()))
	assert.False(t, RestrictionFilter{Branch: "develop"}.NeedsBranchingModel(testRestrictions()[:5]), "no branching_model restriction")
	assert.False(t, RestrictionFilter{Patterns: []string{"develop"}}.NeedsBranchingModel(testRestrictions()), "no branch")
}

func TestCanDescribeFilter(t *testing.T) {
	assert.True(t, RestrictionFilter{}.IsEmpty())
	assert.Equal(t, "No branch restriction found", RestrictionFilter{}.NoMatchMessage())
	assert.Equal(t, "No restrictions match pattern dev", RestrictionFilter{Patterns: []string{"dev"}}.NoMatchMessage())
	assert.Equal(t, "No restrictions match kind push and pattern dev", RestrictionFilter{Kind: "push", Patterns: []string{"dev"}}.NoMatchMessage())
	assert.Equal(t, "No restrictions match patterns dev, master", RestrictionFilter{Patterns: []string{"dev", "master"}}.NoMatchMessage())
	assert.Equal(t, "No restrictions match kind force and branch feature/login", RestrictionFilter{Kind: "force", Branch: "feature/login"}.NoMatchMessage())
	assert.False(t, RestrictionFilter{Branch: "develop"}.IsEmpty())
}

func TestCanCompleteSliceValue(t *testing.T) {
	valid := []string{"develop", "master", "main"}
	assert.Equal(t, []string{"develop", "master", "main"}, completeSliceValue(valid, ""))
	assert.Equal(t, []string{"master", "main"}, completeSliceValue(valid, "ma"))
	assert.Equal(t, []string{"develop,master", "develop,main"}, completeSliceValue(valid, "develop,"))
	assert.Equal(t, []string{"develop,main"}, completeSliceValue(valid, "develop,mai"))
	assert.Equal(t, []string{"develop,master,main"}, completeSliceValue(valid, "develop,master,"))
}
