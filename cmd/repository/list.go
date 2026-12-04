package repository

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/go-core"
	"github.com/gildas/go-flags"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Short:   "list all repositories",
	Args:    cobra.NoArgs,
	PreRunE: disableUnsupportedFlags,
	RunE:    listProcess,
}

var listOptions struct {
	Role       *flags.EnumFlag
	MainBranch string
	Project    string
	ProjectKey string
	Language   string
	HasIssues  bool
	HasWiki    bool
	IsPrivate  bool
	Columns    *flags.EnumSliceFlag
	SortBy     *flags.EnumFlag
	PageLength int
}

func init() {
	Command.AddCommand(listCmd)

	listOptions.Role = flags.NewEnumFlag("+all", "owner", "admin", "contributor", "member")
	listOptions.Columns = flags.NewEnumSliceFlagWithAllAllowed(columns.Columns()...)
	listOptions.SortBy = flags.NewEnumFlag(columns.Sorters()...)
	listCmd.Flags().Var(listOptions.Role, "role", "Role of the user in the repository (all, owner, admin, contributor, member)")
	listCmd.Flags().StringVar(&listOptions.Project, "project", "", "Project to list repositories from (optional)")
	listCmd.Flags().StringVar(&listOptions.ProjectKey, "project-key", "", "Project key to list repositories from (optional)")
	listCmd.Flags().BoolVar(&listOptions.HasIssues, "has-issues", false, "Filter repositories that have issues enabled (optional)")
	listCmd.Flags().BoolVar(&listOptions.HasWiki, "has-wiki", false, "Filter repositories that have wiki enabled (optional)")
	listCmd.Flags().BoolVar(&listOptions.IsPrivate, "is-private", false, "Filter repositories that are private (optional)")
	listCmd.Flags().StringVar(&listOptions.Language, "language", "", "Filter repositories by language (optional)")
	listCmd.Flags().StringVar(&listOptions.MainBranch, "main-branch", "", "Filter repositories by main branch name (optional)")
	listCmd.Flags().Var(listOptions.Columns, "columns", "Comma-separated list of columns to display")
	listCmd.Flags().Var(listOptions.SortBy, "sort", "Column to sort by")
	listCmd.Flags().IntVar(&listOptions.PageLength, "page-length", 0, "Number of items per page to retrieve from Bitbucket. Default is the profile's default page length")
	_ = listCmd.RegisterFlagCompletionFunc(listOptions.Role.CompletionFunc("role"))
	_ = listCmd.RegisterFlagCompletionFunc(listOptions.Columns.CompletionFunc("columns"))
	_ = listCmd.RegisterFlagCompletionFunc(listOptions.SortBy.CompletionFunc("sort"))
	listCmd.SetHelpFunc(hideUnsupportedFlags)
}

func listProcess(cmd *cobra.Command, args []string) (err error) {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "list")
	query := url.Values{}
	filters := []string{}

	if listOptions.Role.Value != "all" {
		query.Add("role", listOptions.Role.Value)
	}

	if cmd.Flags().Changed("has-issues") {
		filters = append(filters, fmt.Sprintf("has_issues=%t", listOptions.HasIssues))
	}
	if cmd.Flags().Changed("has-wiki") {
		filters = append(filters, fmt.Sprintf("has_wiki=%t", listOptions.HasWiki))
	}
	if cmd.Flags().Changed("is-private") {
		filters = append(filters, fmt.Sprintf("is_private=%t", listOptions.IsPrivate))
	}
	if cmd.Flags().Changed("language") && len(listOptions.Language) > 0 {
		filters = append(filters, "language="+common.QuoteQueryValue(strings.ToLower(listOptions.Language)))
	}
	if cmd.Flags().Changed("main-branch") && len(listOptions.MainBranch) > 0 {
		filters = append(filters, "mainbranch.name="+common.QuoteQueryValue(listOptions.MainBranch))
	}
	if cmd.Flags().Changed("project-key") && len(listOptions.ProjectKey) > 0 {
		filters = append(filters, "project.key="+common.QuoteQueryValue(listOptions.ProjectKey))
	}
	if cmd.Flags().Changed("project") && len(listOptions.Project) > 0 {
		filters = append(filters, "project.name="+common.QuoteQueryValue(listOptions.Project))
	}
	if len(filters) > 0 {
		query.Add("q", strings.Join(filters, " AND "))
	}

	log.Infof("Listing all repositories with role %s", listOptions.Role)
	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, fmt.Sprintf("Showing repositories with role %s", listOptions.Role)) {
		return nil
	}

	repositories, err := GetRepositoriesWithQuery(cmd.Context(), cmd, query)
	if err != nil {
		return err
	}
	if len(repositories) == 0 {
		log.Infof("No repository found")
		switch profile.Current.GetOutputFormat(cmd) {
		case "json", "yaml":
			// Scripts get an empty list rather than nothing
			return profile.Current.Print(cmd.Context(), cmd, Repositories{})
		default:
			fmt.Fprintln(os.Stderr, "No repository found")
			return nil
		}
	}
	core.Sort(repositories, columns.SortBy(listOptions.SortBy.Value))
	return profile.Current.Print(cmd.Context(), cmd, Repositories(repositories))
}
