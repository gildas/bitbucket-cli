package repository

import (
	"fmt"
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/common"
)

// RepositoryCache caches the repositories
//
// The key is "repositories:<profile>:<workspace>/<repository>"
var RepositoryCache = common.NewCache[Repository]("repositories")

// repositoryCacheKey gets the key of a repository of a workspace in the RepositoryCache
//
// The repository can be given by its slug or its UUID.
func repositoryCacheKey(profileName, workspaceSlug, repositorySlugOrID string) string {
	return fmt.Sprintf("repositories:%s:%s/%s", profileName, strings.ToLower(workspaceSlug), strings.ToLower(repositorySlugOrID))
}
