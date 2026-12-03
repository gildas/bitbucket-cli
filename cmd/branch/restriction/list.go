package restriction

import (
	"fmt"
	"os"
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/repository"
	"github.com/gildas/go-core"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-flags"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "list all branch restrictions",
	Long: `list all branch restrictions.

The restrictions can be filtered, the filters are combined with AND:
  --kind keeps the restrictions of that kind,
  --pattern keeps the restrictions whose pattern is exactly one of the given patterns,
  --branch keeps the restrictions that apply to the given branch:
    the glob restrictions whose pattern matches the branch (* matches any characters, including /),
    and the branching model restrictions whose branch type includes the branch.`,
	Example: `  bb branch restriction list --kind push --pattern develop
  bb branch restriction list --pattern develop,master
  bb branch restriction list --branch feature/login`,
	Args: cobra.NoArgs,
	RunE: listProcess,
}

var listOptions struct {
	Kind       *flags.EnumFlag
	Patterns   []string
	Branch     string
	Columns    *flags.EnumSliceFlag
	SortBy     *flags.EnumFlag
	PageLength int
}

func init() {
	Command.AddCommand(listCmd)

	listOptions.Kind = flags.NewEnumFlag(BranchKinds...)
	listOptions.Columns = flags.NewEnumSliceFlagWithAllAllowed(columns.Columns()...)
	listOptions.SortBy = flags.NewEnumFlag(columns.Sorters()...)
	listCmd.Flags().Var(listOptions.Kind, "kind", "Filter restrictions by kind")
	listCmd.Flags().StringSliceVar(&listOptions.Patterns, "pattern", []string{}, "Filter restrictions by pattern, exact match. Can be repeated or comma-separated")
	listCmd.Flags().StringVar(&listOptions.Branch, "branch", "", "Filter restrictions that apply to the branch, glob match on the patterns and branching model match")
	listCmd.Flags().Var(listOptions.Columns, "columns", "Comma-separated list of columns to display")
	listCmd.Flags().Var(listOptions.SortBy, "sort", "Column to sort by")
	listCmd.Flags().IntVar(&listOptions.PageLength, "page-length", 0, "Number of items per page to retrieve from Bitbucket. Default is the profile's default page length")

	_ = listCmd.RegisterFlagCompletionFunc(listOptions.Kind.CompletionFunc("kind"))
	_ = listCmd.RegisterFlagCompletionFunc("pattern", listPatternValidArgs)
	_ = listCmd.RegisterFlagCompletionFunc("branch", listBranchValidArgs)
	_ = listCmd.RegisterFlagCompletionFunc(listOptions.Columns.CompletionFunc("columns"))
	_ = listCmd.RegisterFlagCompletionFunc(listOptions.SortBy.CompletionFunc("sort"))
}

// listPatternValidArgs completes --pattern with the patterns of the repository's restrictions (of the --kind, if given)
func listPatternValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	restrictions, err := GetRestrictions(cmd.Context(), cmd)
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveNoFileComp
	}
	patterns := []string{}
	for _, restriction := range restrictions {
		if !restriction.IsBranchingModel() && len(restriction.Pattern) > 0 && !core.Contains(patterns, restriction.Pattern) {
			patterns = append(patterns, restriction.Pattern)
		}
	}
	return completeSliceValue(patterns, toComplete), cobra.ShellCompDirectiveNoFileComp
}

// listBranchValidArgs completes --branch with the branch names of the repository
func listBranchValidArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	repo, err := repository.GetRepository(cmd.Context(), cmd)
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveNoFileComp
	}
	// The branch package imports this one, so we cannot use branch.GetBranchNames
	type branch struct {
		Name string `json:"name"`
	}
	branches, err := profile.GetAll[branch](cmd.Context(), cmd, repo.GetPath("refs/branches"))
	if err != nil {
		cobra.CompErrorln(err.Error())
		return []string{}, cobra.ShellCompDirectiveNoFileComp
	}
	names := core.Map(branches, func(branch branch) string { return branch.Name })
	return common.FilterValidArgs(names, []string{}, toComplete), cobra.ShellCompDirectiveNoFileComp
}

// completeSliceValue completes the last value of a comma-separated flag value
//
// The values already given are not proposed again, and the completions keep the values already given,
// e.g. "develop,ma" completes to "develop,master".
func completeSliceValue(valid []string, toComplete string) []string {
	given, current := []string{}, toComplete
	if index := strings.LastIndex(toComplete, ","); index >= 0 {
		given, current = strings.Split(toComplete[:index], ","), toComplete[index+1:]
	}
	prefix := toComplete[:len(toComplete)-len(current)]
	return core.Map(common.FilterValidArgs(valid, given, current), func(value string) string { return prefix + value })
}

// getListFilter gets the restriction filter from the list flags
func getListFilter(cmd *cobra.Command) RestrictionFilter {
	filter := RestrictionFilter{
		Kind:   listOptions.Kind.Value,
		Branch: strings.TrimSpace(listOptions.Branch),
	}
	if !cmd.Flag("kind").Changed {
		filter.Kind = ""
	}
	for _, pattern := range listOptions.Patterns {
		if pattern = strings.TrimSpace(pattern); len(pattern) > 0 && !core.Contains(filter.Patterns, pattern) {
			filter.Patterns = append(filter.Patterns, pattern)
		}
	}
	return filter
}

func listProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "list")

	currentProfile, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	filter := getListFilter(cmd)
	if cmd.Flag("pattern").Changed && len(filter.Patterns) == 0 {
		return errors.ArgumentMissing.With("pattern")
	}
	if cmd.Flag("branch").Changed && len(filter.Branch) == 0 {
		return errors.ArgumentMissing.With("branch")
	}

	log.Infof("Listing all branch restrictions (filter: %s)", filter)
	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, "Showing branch restrictions") {
		return nil
	}

	restrictions, unevaluated, err := FindRestrictions(log.ToContext(cmd.Context()), cmd, filter)
	if err != nil {
		return errors.Join(errors.Errorf("Failed to list branch restrictions"), err)
	}
	if len(unevaluated) > 0 {
		fmt.Fprintf(os.Stderr, "Warning: %d branching model restrictions could not be evaluated against branch %s, as the branching model is not available: %s\n", len(unevaluated), filter.Branch, describeUnevaluated(unevaluated))
	}
	if len(restrictions) == 0 {
		log.Infof("%s", filter.NoMatchMessage())
		switch currentProfile.GetOutputFormat(cmd) {
		case "json", "yaml":
			// Scripts get an empty list rather than nothing
			return currentProfile.Print(cmd.Context(), cmd, Restrictions{})
		default:
			fmt.Fprintln(os.Stderr, filter.NoMatchMessage())
			return nil
		}
	}
	core.Sort(restrictions, columns.SortBy(listOptions.SortBy.Value))
	return currentProfile.Print(cmd.Context(), cmd, Restrictions(restrictions))
}
