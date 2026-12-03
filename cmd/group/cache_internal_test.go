package group

import (
	"context"
	"testing"

	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGroupCacheKeyIsCaseInsensitive(t *testing.T) {
	assert.Equal(t, "groups:myprofile:genesyscsp", groupCacheKey("myprofile", "GenesysCSP"))
	assert.Equal(t, groupCacheKey("myprofile", "genesyscsp"), groupCacheKey("myprofile", "GENESYSCSP"))
	assert.NotEqual(t, groupCacheKey("home", "workspace"), groupCacheKey("work", "workspace"))
}

func TestCanInvalidateCachedGroups(t *testing.T) {
	ctx := logger.Create("test", &logger.NilStream{}).ToContext(context.Background())
	profileName := "test-" + uuid.NewString() // so we never touch the groups of a real profile
	key := groupCacheKey(profileName, "MyWorkspace")
	otherKey := groupCacheKey(profileName, "OtherWorkspace")
	t.Cleanup(func() { _ = GroupsCache.Delete(key, otherKey) })

	require.NoError(t, GroupsCache.Set(Groups{{Name: "Developers", Slug: "developers"}}, key))
	require.NoError(t, GroupsCache.Set(Groups{{Name: "Readers", Slug: "readers"}}, otherKey))

	invalidateCachedGroups(ctx, profileName, "myworkspace")

	_, err := GroupsCache.Get(key)
	assert.ErrorIs(t, err, errors.NotFound, "the groups of the workspace should be invalidated")
	cached, err := GroupsCache.Get(otherKey)
	require.NoError(t, err, "the groups of the other workspaces should be kept")
	assert.Equal(t, "readers", (*cached)[0].Slug)
}

func TestCanInvalidateGroupsThatAreNotCached(t *testing.T) {
	ctx := logger.Create("test", &logger.NilStream{}).ToContext(context.Background())
	// Must not fail nor panic, after a create the groups are often not cached
	invalidateCachedGroups(ctx, "test-"+uuid.NewString(), "myworkspace")
}
