package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGitCloneArgs_AreNotInterpreted(t *testing.T) {
	assert.Equal(t,
		[]string{"clone", "--", "https://me@bitbucket.org/workspace/repo.git", "$(touch pwned); --upload-pack=x"},
		gitCloneArgs("workspace", "repo", "$(touch pwned); --upload-pack=x", "me"),
	)
}
