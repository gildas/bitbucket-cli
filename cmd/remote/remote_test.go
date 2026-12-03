package remote_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gildas/bitbucket-cli/cmd/remote"
	"github.com/gildas/go-errors"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

func TestCanGetRepositoryNameWithGitAt(t *testing.T) {
	payload := `
[core]
	repositoryformatversion = 0
	filemode = true
	bare = false
	logallrefupdates = true
[remote "origin"]
	url = git@bitbucket.org:myworkspace/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/origin/*
[remote "alternate"]
	url = git@bitbucket.org:myworkspace/bitbucket-cli
	fetch = +refs/heads/*:refs/remotes/origin/*
[branch "master"]
	remote = origin
	merge = refs/heads/master
[branch "dev"]
	remote = origin
	merge = refs/heads/dev
	`
	r, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "origin")
	assert.NoError(t, err)
	assert.NotNil(t, r)
	assert.Equal(t, "myworkspace/bitbucket-cli", r.RepositoryName())

	r, err = remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "alternate")
	assert.NoError(t, err)
	assert.NotNil(t, r)
	assert.Equal(t, "myworkspace/bitbucket-cli", r.RepositoryName())
}

func TestCanGetRepositoryNameWithHTTPS(t *testing.T) {
	payload := `
[core]
	repositoryformatversion = 0
	filemode = true
	bare = false
	logallrefupdates = true
[remote "origin"]
	url = https://bitbucket.org/myworkspace/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/origin/*
[remote "alternate"]
	url = https://bitbucket.org/myworkspace/bitbucket-cli
	fetch = +refs/heads/*:refs/remotes/origin/*
[branch "master"]
	remote = origin
	merge = refs/heads/master
[branch "dev"]
	remote = origin
	merge = refs/heads/dev
	`
	r, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "origin")
	assert.NoError(t, err)
	assert.NotNil(t, r)
	assert.Equal(t, "myworkspace/bitbucket-cli", r.RepositoryName())

	r, err = remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "alternate")
	assert.NoError(t, err)
	assert.NotNil(t, r)
	assert.Equal(t, "myworkspace/bitbucket-cli", r.RepositoryName())
}

func TestCanGetWorkspaceNameWithGitAt(t *testing.T) {
	payload := `
[core]
	repositoryformatversion = 0
	filemode = true
	bare = false
	logallrefupdates = true
[remote "origin"]
	url = git@bitbucket.org:myworkspace/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/origin/*
[remote "alternate"]
	url = git@bitbucket.org:myworkspace/bitbucket-cli
	fetch = +refs/heads/*:refs/remotes/origin/*
[branch "master"]
	remote = origin
	merge = refs/heads/master
[branch "dev"]
	remote = origin
	merge = refs/heads/dev
	`
	r, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "origin")
	assert.NoError(t, err)
	assert.NotNil(t, r)
	assert.Equal(t, "myworkspace", r.WorkspaceName())

	r, err = remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "alternate")
	assert.NoError(t, err)
	assert.NotNil(t, r)
	assert.Equal(t, "myworkspace", r.WorkspaceName())
}

func TestCanGetWorkspaceNameWithHTTPS(t *testing.T) {
	payload := `
[core]
	repositoryformatversion = 0
	filemode = true
	bare = false
	logallrefupdates = true
[remote "origin"]
	url = https://bitbucket.org/myworkspace/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/origin/*
[remote "alternate"]
	url = https://bitbucket.org/myworkspace/bitbucket-cli
	fetch = +refs/heads/*:refs/remotes/origin/*
[branch "master"]
	remote = origin
	merge = refs/heads/master
[branch "dev"]
	remote = origin
	merge = refs/heads/dev
	`
	r, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "origin")
	assert.NoError(t, err)
	assert.NotNil(t, r)
	assert.Equal(t, "myworkspace", r.WorkspaceName())

	r, err = remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "alternate")
	assert.NoError(t, err)
	assert.NotNil(t, r)
	assert.Equal(t, "myworkspace", r.WorkspaceName())
}

func TestCanGetRepositoryNameWithSSHHostname(t *testing.T) {
	payload := `
[core]
	repositoryformatversion = 0
	filemode = true
	bare = false
	logallrefupdates = true
[remote "origin"]
	url = git@ssh.bitbucket.org:myworkspace/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/origin/*
[remote "alternate"]
	url = git@ssh.bitbucket.org:myworkspace/bitbucket-cli
	fetch = +refs/heads/*:refs/remotes/origin/*
[remote "ssh"]
	url = ssh://git@ssh.bitbucket.org/myworkspace/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/origin/*
[remote "nouser"]
	url = ssh.bitbucket.org:myworkspace/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/origin/*
[branch "dev"]
	remote = origin
	merge = refs/heads/dev
	`
	for _, name := range []string{"origin", "alternate", "ssh", "nouser"} {
		r, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), name)
		assert.NoError(t, err, "remote %s", name)
		if assert.NotNil(t, r, "remote %s", name) {
			assert.Equal(t, "myworkspace/bitbucket-cli", r.RepositoryName(), "remote %s", name)
			assert.Equal(t, "myworkspace", r.WorkspaceName(), "remote %s", name)
		}
	}
}

func TestCanFindFirstBitbucketRemoteWithSSHHostname(t *testing.T) {
	payload := `
[remote "github"]
	url = git@github.com:someone/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/github/*
[remote "bitbucket"]
	url = git@ssh.bitbucket.org:myworkspace/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/bitbucket/*
	`
	r, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "")
	assert.NoError(t, err)
	if assert.NotNil(t, r) {
		assert.Equal(t, "myworkspace/bitbucket-cli", r.RepositoryName())
	}
}

func TestShouldRejectNonBitbucketRemote(t *testing.T) {
	payload := `
[remote "origin"]
	url = git@github.com:someone/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/origin/*
	`
	_, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "origin")
	assert.Error(t, err)
}

func TestCanGetRepositoryNameWithSSHHostnameAndPort(t *testing.T) {
	payload := `
[remote "origin"]
	url = ssh://git@ssh.bitbucket.org:22/myworkspace/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/origin/*
	`
	r, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "origin")
	assert.NoError(t, err)
	if assert.NotNil(t, r) {
		assert.Equal(t, "myworkspace/bitbucket-cli", r.RepositoryName())
	}
}

func TestShouldRejectSSHHostnameSuffix(t *testing.T) {
	payload := `
[remote "scp"]
	url = git@ssh.bitbucket.org.example.com:other/project.git
	fetch = +refs/heads/*:refs/remotes/scp/*
[remote "ssh"]
	url = ssh://git@ssh.bitbucket.org.example.com/other/project.git
	fetch = +refs/heads/*:refs/remotes/ssh/*
	`
	for _, name := range []string{"scp", "ssh"} {
		_, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), name)
		assert.Error(t, err, "remote %s", name)
	}
	_, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "")
	assert.Error(t, err)
}

func TestShouldSkipSSHHostnameSuffixWhenFindingFirstBitbucketRemote(t *testing.T) {
	payload := `
[remote "impostor"]
	url = git@ssh.bitbucket.org.example.com:other/project.git
	fetch = +refs/heads/*:refs/remotes/impostor/*
[remote "bitbucket"]
	url = git@ssh.bitbucket.org:myworkspace/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/bitbucket/*
	`
	r, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "")
	assert.NoError(t, err)
	if assert.NotNil(t, r) {
		assert.Equal(t, "myworkspace/bitbucket-cli", r.RepositoryName())
	}
}

func TestCanGetBitbucketRemoteNames(t *testing.T) {
	payload := `
[core]
	bare = false
[remote "origin"]
	url = git@ssh.bitbucket.org:myworkspace/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/origin/*
[remote "github"]
	url = git@github.com:someone/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/github/*
[remote "CSP"]
	url = https://someone@bitbucket.org/OtherWorkspace/other-repository.git
	fetch = +refs/heads/*:refs/remotes/CSP/*
[branch "dev"]
	remote = origin
	merge = refs/heads/dev
	`
	names, err := remote.GetRemoteNamesFromReader(context.Background(), strings.NewReader(payload))
	assert.NoError(t, err)
	assert.Equal(t, []string{"origin", "CSP"}, names, "only the Bitbucket remotes should be returned")
}

func TestCanGetBitbucketRemoteNamesWithoutRemotes(t *testing.T) {
	payload := `
[core]
	bare = false
	`
	names, err := remote.GetRemoteNamesFromReader(context.Background(), strings.NewReader(payload))
	assert.NoError(t, err)
	assert.Empty(t, names)
}

func TestCanTellIfGitRemoteFlagIsGiven(t *testing.T) {
	cmd := &cobra.Command{}
	assert.False(t, remote.HasGitRemoteFlag(cmd), "a command without the flag should not have it")

	cmd.Flags().String("git-remote", "", "")
	assert.False(t, remote.HasGitRemoteFlag(cmd), "an empty flag should not count")

	assert.NoError(t, cmd.Flags().Set("git-remote", "CSP"))
	assert.True(t, remote.HasGitRemoteFlag(cmd))
}

func TestShouldFailWithNotFoundForMissingRemote(t *testing.T) {
	payload := `
[remote "origin"]
	url = git@bitbucket.org:myworkspace/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/origin/*
	`
	_, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "nope")
	assert.ErrorIs(t, err, errors.NotFound, "a missing remote should be reported as not found")
	var details *errors.Error
	if assert.ErrorAs(t, err, &details) {
		assert.Equal(t, "remote", details.What)
		assert.Equal(t, "nope", details.Value)
	}
}

func TestShouldFailWithArgumentInvalidForNonBitbucketRemote(t *testing.T) {
	payload := `
[remote "github"]
	url = git@github.com:someone/bitbucket-cli.git
	fetch = +refs/heads/*:refs/remotes/github/*
	`
	_, err := remote.GetRemoteFromReader(context.Background(), strings.NewReader(payload), "github")
	assert.ErrorIs(t, err, errors.ArgumentInvalid, "an existing remote that is not on Bitbucket should be reported as invalid")
}
