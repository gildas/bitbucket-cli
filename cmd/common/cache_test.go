package common_test

import (
	"os"
	"path/filepath"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/google/uuid"
)

// useTemporaryCacheDir makes os.UserCacheDir return a temporary folder and returns it
func (suite *CommonSuite) useTemporaryCacheDir() string {
	folder := suite.T().TempDir()
	suite.T().Setenv("XDG_CACHE_HOME", folder) // Linux and BSDs
	suite.T().Setenv("HOME", folder)           // macOS: $HOME/Library/Caches
	suite.T().Setenv("LocalAppData", folder)   // Windows
	cacheDir, err := os.UserCacheDir()
	suite.Require().NoError(err)
	return cacheDir
}

func (suite *CommonSuite) TestCanClearCachesButKeepTokens() {
	cacheDir := suite.useTemporaryCacheDir()
	bitbucketDir := filepath.Join(cacheDir, "bitbucket")

	type item struct {
		Name string `json:"name"`
	}
	cache := common.NewCache[item]("tests")
	suite.Require().NoError(cache.Set(item{Name: "one"}, "key"))
	suite.Require().DirExists(filepath.Join(bitbucketDir, "cache", "tests"), "the cache should be in its own subfolder")

	token := filepath.Join(bitbucketDir, "access-token-myprofile")
	legacy := filepath.Join(bitbucketDir, uuid.NewString())
	legacyTemp := filepath.Join(bitbucketDir, ".tmp-123456")
	other := filepath.Join(bitbucketDir, "not-a-cache-file")
	for _, filename := range []string{token, legacy, legacyTemp, other} {
		suite.Require().NoError(os.WriteFile(filename, []byte("{}"), 0600))
	}

	suite.Require().NoError(common.ClearCaches())

	suite.Assert().NoDirExists(filepath.Join(bitbucketDir, "cache"), "the data caches should be removed")
	suite.Assert().NoFileExists(legacy, "the cache files of older versions should be removed")
	suite.Assert().NoFileExists(legacyTemp, "the temporary cache files of older versions should be removed")
	suite.Assert().FileExists(token, "the authentication tokens must be kept")
	suite.Assert().FileExists(other, "files that are not cache files must be kept")
}

func (suite *CommonSuite) TestCanClearCachesWhenNothingIsCached() {
	_ = suite.useTemporaryCacheDir()
	suite.Assert().NoError(common.ClearCaches())
}

func (suite *CommonSuite) TestCachesOfDifferentTypesDoNotCollide() {
	_ = suite.useTemporaryCacheDir()

	type first struct {
		Value string `json:"value"`
	}
	type second struct {
		Count int `json:"count"`
	}
	firstCache := common.NewCache[first]("first")
	secondCache := common.NewCache[second]("second")
	suite.Require().NoError(firstCache.Set(first{Value: "hello"}, "same-key"))
	suite.Require().NoError(secondCache.Set(second{Count: 42}, "same-key"))

	// New caches read from the disk, like another bb process would
	cachedFirst, err := common.NewCache[first]("first").Get("same-key")
	suite.Require().NoError(err)
	suite.Assert().Equal("hello", cachedFirst.Value)
	cachedSecond, err := common.NewCache[second]("second").Get("same-key")
	suite.Require().NoError(err)
	suite.Assert().Equal(42, cachedSecond.Count)
}
