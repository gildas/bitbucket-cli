package restriction

import (
	"encoding/json"
	"fmt"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/bitbucket-cli/cmd/group"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/repository"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-flags"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:     "create",
	Aliases: []string{"add", "new"},
	Short:   "Create a new branch restriction",
	Args:    cobra.NoArgs,
	RunE:    createProcess,
}

var createOptions struct {
	Kind            *flags.EnumFlag
	Pattern         string
	BranchMatchKind *flags.EnumFlag
	BranchType      *flags.EnumFlag
	Users           []string
	Groups          *flags.EnumSliceFlag
	Exempt          bool
}

func init() {
	Command.AddCommand(createCmd)

	createOptions.Kind = flags.NewEnumFlag(BranchKinds...)
	createOptions.BranchMatchKind = flags.NewEnumFlag("glob", "branching_model")
	createOptions.BranchType = flags.NewEnumFlag(BranchTypes...)
	createCmd.Flags().Var(createOptions.Kind, "kind", "Type of restriction (required)")
	createCmd.Flags().StringVar(&createOptions.Pattern, "pattern", "", "Pattern to match (required for glob matching)")
	createCmd.Flags().Var(createOptions.BranchType, "branch-type", "Branch type (for branching model matching)")
	createCmd.Flags().Var(createOptions.BranchMatchKind, "branch-match-kind", "How to match branches: glob or branching_model")
	createCmd.Flags().StringSliceVar(&createOptions.Users, "users", []string{}, "User nicknames to exempt from the restriction")
	createOptions.Groups = flags.NewEnumSliceFlagWithFunc(createCmd, group.GetGroupSlugs)
	createCmd.Flags().Var(createOptions.Groups, "groups", "Group slugs to exempt from the restriction. Can be specified multiple times, or as a comma-separated list")

	_ = createCmd.MarkFlagRequired("kind")

	_ = createCmd.RegisterFlagCompletionFunc(createOptions.Kind.CompletionFunc("kind"))
	_ = createCmd.RegisterFlagCompletionFunc(createOptions.BranchMatchKind.CompletionFunc("branch-match-kind"))
	_ = createCmd.RegisterFlagCompletionFunc(createOptions.BranchType.CompletionFunc("branch-type"))
	_ = createCmd.RegisterFlagCompletionFunc(createOptions.Groups.CompletionFunc("groups"))
}

func createProcess(cmd *cobra.Command, args []string) error {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "create")

	prof, err := profile.GetProfileFromCommand(cmd.Context(), cmd)
	if err != nil {
		return err
	}

	repo, err := repository.GetRepository(log.ToContext(cmd.Context()), cmd)
	if err != nil {
		return err
	}

	// Validate that pattern is provided for glob matching
	if createOptions.BranchMatchKind.Value == "glob" && createOptions.Pattern == "" {
		return errors.ArgumentMissing.With("pattern")
	}

	// Validate that branch-type is provided for branching_model matching
	if createOptions.BranchMatchKind.Value == "branching_model" && createOptions.BranchType.Value == "" {
		return errors.ArgumentMissing.With("branch-type")
	}

	// Build the restriction request
	restrictionReq := map[string]interface{}{
		"kind":              createOptions.Kind.Value,
		"branch_match_kind": createOptions.BranchMatchKind.Value,
	}

	if createOptions.Pattern != "" {
		restrictionReq["pattern"] = createOptions.Pattern
	}
	if createOptions.BranchType.Value != "" {
		restrictionReq["branch_type"] = createOptions.BranchType.Value
	}

	// Add users if provided (for push and restrict_merges restrictions)
	if len(createOptions.Users) > 0 || (createOptions.Kind.Value == "push" || createOptions.Kind.Value == "restrict_merges") {
		restrictionReq["users"] = createOptions.Users
	}

	// Add groups if provided (for push and restrict_merges restrictions)
	if len(createOptions.Groups.Values) > 0 || (createOptions.Kind.Value == "push" || createOptions.Kind.Value == "restrict_merges") {
		groups := createOptions.Groups.Values
		if groups == nil {
			groups = []string{}
		}
		restrictionReq["groups"] = groups
	}

	log.Record("payload", restrictionReq).Infof("Creating branch restriction with kind=%s", createOptions.Kind.Value)
	if !common.WhatIf(log.ToContext(cmd.Context()), cmd, fmt.Sprintf("Creating branch restriction with kind %s", createOptions.Kind.Value)) {
		return nil
	}

	restriction := &Restriction{}
	body, err := json.Marshal(restrictionReq)
	if err != nil {
		return errors.Join(errors.Errorf("failed to marshal restriction request"), err)
	}

	err = prof.Post(log.ToContext(cmd.Context()), cmd, repo.GetPath("branch-restrictions"), body, restriction)
	if err != nil {
		return errors.Join(errors.Errorf("Failed to create branch restriction"), err)
	}

	log.Infof("Branch restriction created successfully")
	return prof.Print(cmd.Context(), cmd, restriction)
}
