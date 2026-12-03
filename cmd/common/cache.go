package common

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gildas/go-cache"
	"github.com/gildas/go-core"
	"github.com/google/uuid"
)

// CacheFolder is the folder, relative to os.UserCacheDir, where the data caches are stored
//
// It is a subfolder of the bitbucket folder, which also holds the authentication tokens,
// so clearing the data caches does not remove the tokens.
var CacheFolder = filepath.Join("bitbucket", "cache")

// NewCache creates a new persistent cache for the given type
//
// Each cache gets its own subfolder (CacheFolder/name), so the keys of different types never collide,
// even the keys that go-cache adds automatically (ID and Name of the cached items).
func NewCache[T any](name string) *cache.Cache[T] {
	return cache.New[T](filepath.Join(CacheFolder, name), cache.CacheOptionPersistent).
		WithExpiration(core.GetEnvAsDuration("BITBUCKET_CLI_CACHE_DURATION", 5*time.Minute)).
		WithEncryptionKey([]byte(core.GetEnvAsString("BITBUCKET_CLI_CACHE_ENCRYPTIONKEY", "")))
}

// ClearCaches clears all the data caches
//
// The authentication tokens are not removed.
//
// It also removes the cache files of older versions of bb, that were stored directly in the bitbucket folder.
func ClearCaches() error {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	if err := os.RemoveAll(filepath.Join(cacheDir, CacheFolder)); err != nil {
		return err
	}

	// Older versions stored the data caches directly in the bitbucket folder, next to the tokens.
	// Their files are named with UUIDs (or .tmp-* while being written).
	legacyFolder := filepath.Dir(filepath.Join(cacheDir, CacheFolder))
	entries, err := os.ReadDir(legacyFolder)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if _, err := uuid.Parse(entry.Name()); err == nil || strings.HasPrefix(entry.Name(), ".tmp-") {
			_ = os.Remove(filepath.Join(legacyFolder, entry.Name()))
		}
	}
	return nil
}
