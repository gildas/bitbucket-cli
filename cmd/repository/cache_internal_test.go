package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRepositoryCacheKeyIsCaseInsensitive(t *testing.T) {
	expected := "repositories:myprofile:genesyscsp/my-repository"
	assert.Equal(t, expected, repositoryCacheKey("myprofile", "GenesysCSP", "my-repository"))
	assert.Equal(t, expected, repositoryCacheKey("myprofile", "genesyscsp", "My-Repository"))
}

func TestRepositoryCacheKeyDependsOnProfile(t *testing.T) {
	assert.NotEqual(t, repositoryCacheKey("home", "workspace", "repository"), repositoryCacheKey("work", "workspace", "repository"))
}
