package profile

import (
	"path/filepath"
	"runtime"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-flags"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:     "create",
	Aliases: []string{"add", "new"},
	Short:   "create a profile",
	Args:    cobra.NoArgs,
	PreRunE: disableUnsupportedFlags,
	RunE:    createProcess,
}

var createOptions struct {
	Profile
	DefaultWorkspace string
	DefaultProject   string
	OutputFormat     *flags.EnumFlag
	CloneProtocol    *flags.EnumFlag
	NoVault          bool
}

func init() {
	Command.AddCommand(createCmd)

	createOptions.OutputFormat = flags.NewEnumFlag("json", "yaml", "table")
	createOptions.CloneProtocol = flags.NewEnumFlag("+git", "https", "ssh")
	createCmd.Flags().StringVarP(&createOptions.Name, "name", "n", "", "Name of the profile")
	createCmd.Flags().StringVar(&createOptions.Description, "description", "", "Description of the profile")
	createCmd.Flags().BoolVar(&createOptions.Default, "default", false, "True if this is the default profile")
	if runtime.GOOS != "windows" {
		createCmd.Flags().StringVar(&createOptions.VaultKey, "vault-key", "bitbucket-cli", "Vault key to use for storing credentials. Default is bitbucket-cli. On Windows, the Windows Credential Manager will be used, On Linux and macOS, the system keychain will be used.")
	}
	createCmd.Flags().BoolVar(&createOptions.NoVault, "no-vault", false, "Do not store credentials in the vault. This will store them in plain text in the configuration file.")
	createCmd.Flags().StringVarP(&createOptions.User, "user", "u", "", "User's name of the profile")
	createCmd.Flags().StringVar(&createOptions.Password, "password", "", "Password of the profile")
	createCmd.Flags().StringVar(&createOptions.PasswordFile, "password-file", "", "Path to a private file (mode 0600) that contains the password or API token of the profile. The file is read every time it is needed, the password is not stored anywhere else.")
	createCmd.Flags().StringVar(&createOptions.ClientID, "client-id", "", "Client ID of the profile")
	createCmd.Flags().StringVar(&createOptions.ClientSecret, "client-secret", "", "Client Secret of the profile")
	createCmd.Flags().Uint16Var(&createOptions.CallbackPort, "callback-port", 0, "Port to listen to for the Authorization Code Grant")
	createCmd.Flags().StringVar(&createOptions.AccessToken, "access-token", "", "Access Token of the profile")
	createCmd.Flags().StringVar(&createOptions.DefaultWorkspace, "default-workspace", "", "Default workspace of the profile")
	createCmd.Flags().StringVar(&createOptions.DefaultProject, "default-project", "", "Default project of the profile")
	createCmd.Flags().Var(createOptions.CloneProtocol, "clone-protocol", "Default protocol to use for cloning repositories. Default is git, can be https, git, or ssh")
	createCmd.Flags().StringVar(&createOptions.CloneUser, "clone-user", "", "Username to use when cloning repositories. Default is the username of the profile.")
	createCmd.Flags().StringVar(&createOptions.SshKeyFilename, "default-ssh-key-file", "", "Path to the SSH private key file to use when cloning repositories with the ssh protocol.")
	createCmd.Flags().Var(createOptions.OutputFormat, "output", "Output format (json, yaml, table).")
	createCmd.Flags().IntVar(&createOptions.DefaultPageLength, "default-page-length", 0, "Default number of items per page to retrieve from Bitbucket (Default: 50).")
	createCmd.Flags().Var(&createOptions.ErrorProcessing, "error-processing", "Error processing (StopOnError, WarnOnError, IgnoreErrors).")
	createCmd.Flags().BoolVar(&createOptions.Progress, "progress", false, "Show progress during upload/download operations.")
	_ = createCmd.MarkFlagRequired("name")
	_ = createCmd.MarkFlagFilename("default-ssh-key-file")
	_ = createCmd.MarkFlagFilename("password-file")
	createCmd.MarkFlagsMutuallyExclusive("password-file", "password", "client-id", "access-token")
	createCmd.MarkFlagsMutuallyExclusive("password-file", "no-vault")
	createCmd.MarkFlagsRequiredTogether("client-id", "client-secret")
	createCmd.MarkFlagsMutuallyExclusive("user", "client-id", "access-token")
	if runtime.GOOS != "windows" {
		createCmd.MarkFlagsMutuallyExclusive("vault-key", "no-vault")
	}
	_ = createCmd.RegisterFlagCompletionFunc(createOptions.CloneProtocol.CompletionFunc("clone-protocol"))
	_ = createCmd.RegisterFlagCompletionFunc(createOptions.OutputFormat.CompletionFunc("output"))
	_ = createCmd.RegisterFlagCompletionFunc("error-processing", createOptions.ErrorProcessing.CompletionFunc())
	createCmd.SetHelpFunc(hideUnsupportedFlags)
}

func createProcess(cmd *cobra.Command, args []string) (err error) {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "create")
	ctx := log.ToContext(cmd.Context())

	_, err = GetProfileFromCommand(ctx, cmd)
	if err != nil && !errors.Is(err, errors.Empty) {
		return err
	}

	if len(createOptions.DefaultWorkspace) > 0 {
		createOptions.Profile.DefaultWorkspace = createOptions.DefaultWorkspace
	}
	if len(createOptions.DefaultProject) > 0 {
		createOptions.Profile.DefaultProject = createOptions.DefaultProject
	}
	if len(createOptions.OutputFormat.String()) > 0 {
		createOptions.Profile.OutputFormat = createOptions.OutputFormat.String()
	}
	if len(createOptions.CloneProtocol.String()) > 0 {
		createOptions.Profile.CloneProtocol = createOptions.CloneProtocol.String()
	}
	if len(createOptions.Password) > 0 && len(createOptions.User) == 0 {
		return errors.ArgumentMissing.With("user", "A user is required when using a password")
	}
	if cmd.Flags().Changed("password-file") && len(createOptions.PasswordFile) == 0 {
		return errors.ArgumentMissing.With("password-file", "The path of the password file is empty")
	}
	if len(createOptions.PasswordFile) > 0 {
		if createOptions.PasswordFile, err = filepath.Abs(createOptions.PasswordFile); err != nil {
			return errors.RuntimeError.Wrap(err)
		}
		if _, err = readPasswordFile(createOptions.PasswordFile); err != nil {
			return err
		}
	}
	log.Infof("Creating profile %s", createOptions.Name)
	if err := createOptions.Validate(); err != nil {
		return err
	}
	if _, found := Profiles.Find(createOptions.Name); found {
		return errors.DuplicateFound.With("name", createOptions.Name)
	}

	if !common.WhatIf(ctx, cmd, "Creating profile %s", createOptions.Name) {
		return nil
	}

	// Store the client secret/password/access token in the vault if provided
	if len(createOptions.PasswordFile) > 0 {
		log.Infof("The password of profile %s stays in %s", createOptions.Name, createOptions.PasswordFile)
	} else if createOptions.NoVault {
		if len(createOptions.ClientID) > 0 && len(createOptions.ClientSecret) == 0 {
			return errors.ArgumentMissing.With("clientSecret", "A client secret is required when using a client ID since it is not stored in the vault.")
		} else if len(createOptions.User) > 0 && len(createOptions.Password) == 0 {
			return errors.ArgumentMissing.With("password", "A password is required when using a user since it is not stored in the vault.")
		} else if len(createOptions.ClientID) == 0 && len(createOptions.User) == 0 && len(createOptions.AccessToken) == 0 {
			return errors.ArgumentMissing.With("accessToken", "An access token is required when using a user since it is not stored in the vault")
		}
	} else {
		if common.IsWSL() {
			return errors.New("Vaults are not supported in WSL. Use --password-file with a private file, or --no-vault to store the credentials in plain text in the configuration file")
		}
		switch {
		case len(createOptions.ClientID) > 0:
			if len(createOptions.ClientSecret) > 0 {
				if err := createOptions.SetCredentialInVault(createOptions.VaultKey, createOptions.ClientID, createOptions.ClientSecret); err != nil {
					return vaultStoreError("client secret", err)
				}
				log.Infof("Stored client secret in the %s vault for %s", createOptions.VaultKey, createOptions.ClientID)
				createOptions.ClientSecret = "" // Clear the secret from the profile
			} else if _, err := createOptions.GetCredentialFromVault(createOptions.VaultKey, createOptions.ClientID); err != nil {
				return errors.Join(errors.New("A client secret is required when using a client ID since it is not stored in the vault. Please provide it with --client-secret or store it in the vault"), err)
			}
		case len(createOptions.User) > 0:
			if len(createOptions.Password) > 0 {
				if err := createOptions.SetCredentialInVault(createOptions.VaultKey, createOptions.User, createOptions.Password); err != nil {
					return vaultStoreError("user password", err)
				}
				log.Infof("Stored user password in the %s vault for %s", createOptions.VaultKey, createOptions.User)
				createOptions.Password = "" // Clear the password from the profile
			} else if _, err := createOptions.GetCredentialFromVault(createOptions.VaultKey, createOptions.User); err != nil {
				return errors.Join(errors.New("A password is required when using a user since it is not stored in the vault. Please provide it with --password-file or --password, or store it in the vault"), err)
			}
		case len(createOptions.AccessToken) > 0:
			if err := createOptions.SetCredentialInVault(createOptions.VaultKey, createOptions.Name, createOptions.AccessToken); err != nil {
				return vaultStoreError("access token", err)
			}
			log.Infof("Stored access token in the %s vault for %s", createOptions.VaultKey, createOptions.Name)
			createOptions.AccessToken = "" // Clear the access token from the profile
		}
	}

	Profiles.Add(&createOptions.Profile)
	return saveProfiles(ctx)
}

// vaultStoreError tells that a secret could not be stored in the vault
//
// The secret must never be stored anywhere else unless the user asked for it.
func vaultStoreError(what string, err error) error {
	return errors.Join(errors.Errorf("Failed to store the %s in the vault, nothing was saved. Use --password-file with a private file, or --no-vault to store it in plain text in the configuration file", what), err)
}
