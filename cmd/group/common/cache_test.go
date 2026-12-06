package common_test

import (
	"context"
	"encoding/json"
	"testing"

	grcommon "github.com/gildas/bitbucket-cli/cmd/group/common"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGroupCacheKeyIsCaseInsensitive(t *testing.T) {
	assert.Equal(t, "groups:myprofile:genesyscsp", grcommon.GroupsCacheKey("myprofile", "GenesysCSP"))
	assert.Equal(t, grcommon.GroupsCacheKey("myprofile", "genesyscsp"), grcommon.GroupsCacheKey("myprofile", "GENESYSCSP"))
	assert.NotEqual(t, grcommon.GroupsCacheKey("home", "workspace"), grcommon.GroupsCacheKey("work", "workspace"))
}

func TestCanInvalidateCachedGroups(t *testing.T) {
	ctx := logger.Create("test", &logger.NilStream{}).ToContext(context.Background())
	profileName := "test-" + uuid.NewString() // so we never touch the groups of a real profile
	key := grcommon.GroupsCacheKey(profileName, "MyWorkspace")
	otherKey := grcommon.GroupsCacheKey(profileName, "OtherWorkspace")
	t.Cleanup(func() { _ = grcommon.GroupsCache.Delete(key, otherKey) })

	require.NoError(t, grcommon.GroupsCache.Set(json.RawMessage(`[{"name":"Developers","slug":"developers"}]`), key))
	require.NoError(t, grcommon.GroupsCache.Set(json.RawMessage(`[{"name":"Readers","slug":"readers"}]`), otherKey))

	grcommon.InvalidateCachedGroups(ctx, profileName, "myworkspace")

	_, err := grcommon.GroupsCache.Get(key)
	assert.ErrorIs(t, err, errors.NotFound, "the groups of the workspace should be invalidated")
	cached, err := grcommon.GroupsCache.Get(otherKey)
	require.NoError(t, err, "the groups of the other workspaces should be kept")

	var groups []grcommon.GroupSlug
	require.NoError(t, json.Unmarshal(*cached, &groups))
	require.Len(t, groups, 1)
	assert.Equal(t, "readers", groups[0].Slug)
}

func TestCanInvalidateGroupsThatAreNotCached(t *testing.T) {
	ctx := logger.Create("test", &logger.NilStream{}).ToContext(context.Background())
	// Must not fail nor panic, after a create the groups are often not cached
	grcommon.InvalidateCachedGroups(ctx, "test-"+uuid.NewString(), "myworkspace")
}
