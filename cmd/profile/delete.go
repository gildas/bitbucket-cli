package profile

import (
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:               "delete [flags] <profile-name>",
	Aliases:           []string{"remove", "rm"},
	Short:             "delete a profile by its <profile-name>.",
	Args:              cobra.ArbitraryArgs,
	ValidArgsFunction: common.WithArgsFileCompletion(ValidProfileNames),
	PreRunE:           disableUnsupportedFlags,
	RunE:              common.WithExpandedArgs(deleteProcess),
}

var deleteOptions struct {
	All          bool
	StopOnError  bool
	WarnOnError  bool
	IgnoreErrors bool
}

func init() {
	Command.AddCommand(deleteCmd)

	deleteCmd.Flags().BoolVar(&deleteOptions.All, "all", false, "Delete all profiles")
	deleteCmd.Flags().BoolVar(&deleteOptions.StopOnError, "stop-on-error", false, "Stop on error")
	deleteCmd.Flags().BoolVar(&deleteOptions.WarnOnError, "warn-on-error", false, "Warn on error")
	deleteCmd.Flags().BoolVar(&deleteOptions.IgnoreErrors, "ignore-errors", false, "Ignore errors")
	deleteCmd.MarkFlagsMutuallyExclusive("stop-on-error", "warn-on-error", "ignore-errors")
	deleteCmd.SetHelpFunc(hideUnsupportedFlags)
}

func deleteProcess(cmd *cobra.Command, args []string) (err error) {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "delete")
	ctx := log.ToContext(cmd.Context())
	var deleted int

	_, err = GetProfileFromCommand(ctx, cmd)
	if errors.Is(err, errors.Empty) || len(Profiles) == 0 {
		if cmd.Flag("stop-on-error").Value.String() == "true" {
			return errors.Errorf("No profiles found")
		}
		common.Verbose(ctx, cmd, "Profiles list is empty, nothing to delete")
		return nil
	}
	if err != nil {
		return err
	}

	if deleteOptions.All {
		log.Infof("Deleting all profiles")
		if common.WhatIf(ctx, cmd, "Deleting all profiles") {
			for _, profileName := range Profiles.Names() {
				if profile, found := Profiles.Find(profileName); found {
					log.Infof("Deleting credential for profile %s", profile.Name)
					if len(profile.PasswordFile) > 0 {
						log.Infof("Password file %s is not deleted", profile.PasswordFile)
					} else if len(profile.ClientID) > 0 {
						_ = profile.DeleteCredentialFromVault(profile.VaultKey, profile.ClientID)
						log.Debugf("Deleted client secret for clientID %s from the vault", profile.ClientID)
					} else if len(profile.User) > 0 {
						_ = profile.DeleteCredentialFromVault(profile.VaultKey, profile.User)
						log.Debugf("Deleted user secret for user %s from the vault", profile.User)
					} else if len(profile.Name) > 0 {
						_ = profile.DeleteCredentialFromVault(profile.VaultKey, profile.Name)
						log.Debugf("Deleted name secret for profile %s from the vault", profile.Name)
					}
				}
			}
			deleted = Profiles.Delete(Profiles.Names()...)
		}
	} else {
		if common.WhatIf(ctx, cmd, "Deleting profiles %s", strings.Join(args, ", ")) {
			for _, profileName := range args {
				if profile, found := Profiles.Find(profileName); found {
					log.Infof("Deleting credential for profile %s", profile.Name)
					if len(profile.PasswordFile) > 0 {
						log.Infof("Password file %s is not deleted", profile.PasswordFile)
					} else if len(profile.ClientID) > 0 {
						_ = profile.DeleteCredentialFromVault(profile.VaultKey, profile.ClientID)
						log.Debugf("Deleted client secret for clientID %s from the %s vault", profile.ClientID, profile.VaultKey)
					} else if len(profile.User) > 0 {
						_ = profile.DeleteCredentialFromVault(profile.VaultKey, profile.User)
						log.Debugf("Deleted user password for user %s from the %s vault", profile.User, profile.VaultKey)
					} else if len(profile.Name) > 0 {
						_ = profile.DeleteCredentialFromVault(profile.VaultKey, profile.Name)
						log.Debugf("Deleted name secret for profile %s from the %s vault", profile.Name, profile.VaultKey)
					}
				}
			}
			deleted = Profiles.Delete(args...)
		}
	}
	log.Infof("Deleted %d profiles", deleted)
	if deleted == 0 || cmd.Flag("dry-run").Changed {
		return nil
	}
	return saveProfiles(ctx)
}
