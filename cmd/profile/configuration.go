package profile

import (
	"context"
	"os"
	"path/filepath"

	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/spf13/viper"
)

// saveProfiles writes the profiles to the configuration file
//
// The configuration file is only accessible to the current user, from the moment it is created.
func saveProfiles(ctx context.Context) (err error) {
	log := logger.Must(logger.FromContext(ctx)).Child("profiles", "save")

	path := viper.ConfigFileUsed()
	if len(path) == 0 {
		if configDir, err := os.UserConfigDir(); err == nil && len(configDir) > 0 {
			path = filepath.Join(configDir, "bitbucket", "config-cli.yml")
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				return errors.RuntimeError.Wrap(err)
			}
		} else if homeDir, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(homeDir, ".bitbucket-cli")
		} else {
			return errors.RuntimeError.Wrap(err)
		}
	}

	log.Infof("Writing configuration to %s", path)
	// Restrict an existing file before writing to it, its mode is not changed by the write
	if err := os.Chmod(path, 0600); err != nil && !os.IsNotExist(err) {
		return errors.RuntimeError.Wrap(err)
	}
	viper.SetConfigPermissions(0600)
	viper.Set("profiles", Profiles)
	return viper.WriteConfigAs(path)
}
