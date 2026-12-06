package remote

import (
	"context"
	"io"
	"regexp"
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/go-errors"
	"github.com/spf13/cobra"
)

// Remote represents a remote repository in a git configuration
type Remote struct {
	URL   string
	Fetch string
}

// GetRemoteFromGitConfig gets a remote from the git configuration
func GetRemoteFromGitConfig(context context.Context, name string) (remote *Remote, err error) {
	file, err := common.OpenGitConfig(context)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return GetRemoteFromReader(context, file, name)
}

// GetRemoteFromReader gets a remote from a reader
//
// - If the name is empty, it gets the first bitbucket remote in the reader
//
// - If the remote does not exist, it returns an errors.NotFound error
//
// - If the remote URL does not point to a Bitbucket host, it returns an errors.ArgumentInvalid error
func GetRemoteFromReader(context context.Context, reader io.Reader, name string) (remote *Remote, err error) {
	if len(name) == 0 {
		sections, err := common.GetGitSectionsMatching(context, reader, regexp.MustCompile("remote \".*\""))
		if err != nil {
			return nil, err
		}
		if len(sections) == 0 {
			return nil, errors.NotFound.With("remote", "any")
		}
		for _, section := range sections {
			url := section.Key("url").String()
			if isBitbucketURL(url) {
				return &Remote{
					URL:   url,
					Fetch: section.Key("fetch").String(),
				}, nil
			}
		}
		return nil, errors.NotFound.With("remote", "any")
	}
	section, err := common.GetGitSection(context, reader, "remote \""+name+"\"")
	if errors.Is(err, errors.NotFound) {
		return nil, errors.NotFound.With("remote", name)
	} else if err != nil {
		return nil, err
	}
	url := section.Key("url").String()
	if !isBitbucketURL(url) {
		return nil, errors.ArgumentInvalid.With("remote", name)
	}
	return &Remote{
		URL:   url,
		Fetch: section.Key("fetch").String(),
	}, nil
}

// isBitbucketURL tells if the given git remote URL points to a Bitbucket host
//
// Bitbucket Cloud moves git over SSH from bitbucket.org to ssh.bitbucket.org (November 12, 2026),
// so both hostnames are recognized:
//
//	git@bitbucket.org:workspace/repository.git
//	git@ssh.bitbucket.org:workspace/repository.git
//	ssh://git@ssh.bitbucket.org/workspace/repository.git
//	https://bitbucket.org/workspace/repository.git
//
// The ssh.bitbucket.org hostname must be followed by a port or path delimiter,
// so hosts like ssh.bitbucket.org.example.com are not mistaken for Bitbucket.
func isBitbucketURL(url string) bool {
	for _, marker := range []string{"://bitbucket", "@bitbucket"} {
		if strings.Contains(url, marker) {
			return true
		}
	}
	for _, prefix := range []string{"://ssh.bitbucket.org", "@ssh.bitbucket.org"} {
		if index := strings.Index(url, prefix); index >= 0 {
			if rest := url[index+len(prefix):]; strings.HasPrefix(rest, ":") || strings.HasPrefix(rest, "/") {
				return true
			}
		}
	}
	return strings.HasPrefix(url, "bitbucket.org:") || strings.HasPrefix(url, "ssh.bitbucket.org:")
}

// GetRemote gets the remote from the command flags or the git configuration
//
// Checks the --git-remote flag first,
//
// Then checks the "origin" remote in the git configuration,
//
// Falls back to the first remote in the git configuration
func GetRemote(context context.Context, cmd *cobra.Command) (remote *Remote, err error) {
	if cmd.Flag("git-remote") != nil {
		remoteName := cmd.Flag("git-remote").Value.String()
		if len(remoteName) > 0 {
			return GetRemoteFromGitConfig(context, remoteName)
		}
	}
	if remote, err = GetRemoteFromGitConfig(context, "origin"); err == nil {
		return
	}
	return GetRemoteFromGitConfig(context, "")
}

// HasGitRemoteFlag tells if the --git-remote flag was given to the command
//
// When it is, a failure to get that remote must be reported instead of falling back to other sources.
func HasGitRemoteFlag(cmd *cobra.Command) bool {
	flag := cmd.Flag("git-remote")
	return flag != nil && len(flag.Value.String()) > 0
}

// GetRemoteNames gets the names of the Bitbucket remotes in the git configuration
func GetRemoteNames(context context.Context) (names []string, err error) {
	file, err := common.OpenGitConfig(context)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return GetRemoteNamesFromReader(context, file)
}

// GetRemoteNamesFromReader gets the names of the Bitbucket remotes in a reader
//
// The remotes that do not point to a Bitbucket host are ignored.
func GetRemoteNamesFromReader(context context.Context, reader io.Reader) (names []string, err error) {
	sections, err := common.GetGitSectionsMatching(context, reader, regexp.MustCompile(`^remote ".*"$`))
	if err != nil {
		return nil, err
	}
	names = make([]string, 0, len(sections))
	for _, section := range sections {
		if isBitbucketURL(section.Key("url").String()) {
			names = append(names, strings.TrimSuffix(strings.TrimPrefix(section.Name(), `remote "`), `"`))
		}
	}
	return names, nil
}

// ValidRemoteNames gets the names of the Bitbucket remotes for shell completion
func ValidRemoteNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	names, err := GetRemoteNames(cmd.Context())
	if err != nil {
		return []string{}, cobra.ShellCompDirectiveNoFileComp
	}
	return common.FilterValidArgs(names, args, toComplete), cobra.ShellCompDirectiveNoFileComp
}

// RepositoryName gets the full repository name from the remote URL (without the .git extension)
func (remote Remote) RepositoryName() string {
	if strings.HasPrefix(remote.URL, "bitbucket.org:") || strings.HasPrefix(remote.URL, "ssh.bitbucket.org:") {
		if strings.HasSuffix(remote.URL, ".git") {
			return remote.URL[strings.Index(remote.URL, ":")+1 : len(remote.URL)-4]
		}
		return remote.URL[strings.Index(remote.URL, ":")+1:]
	}
	if strings.HasPrefix(remote.URL, "git@") {
		if strings.HasSuffix(remote.URL, ".git") {
			return remote.URL[strings.LastIndex(remote.URL, ":")+1 : len(remote.URL)-4]
		}
		return remote.URL[strings.LastIndex(remote.URL, ":")+1:]
	} else if strings.HasPrefix(remote.URL, "https://") {
		previousToLastSlash := strings.LastIndex(remote.URL[:strings.LastIndex(remote.URL, "/")], "/")
		if strings.HasSuffix(remote.URL, ".git") {
			return remote.URL[previousToLastSlash+1 : len(remote.URL)-4]
		}
		return remote.URL[previousToLastSlash+1:]
	} else if strings.HasPrefix(remote.URL, "ssh://") {
		previousToLastSlash := strings.LastIndex(remote.URL[:strings.LastIndex(remote.URL, "/")], "/")
		if strings.HasSuffix(remote.URL, ".git") {
			return remote.URL[previousToLastSlash+1 : len(remote.URL)-4]
		}
		return remote.URL[previousToLastSlash+1:]
	}
	return remote.URL
}

// WorkspaceName gets the workspace name from the remote URL
func (remote Remote) WorkspaceName() string {
	repositoryName := remote.RepositoryName()
	return repositoryName[:strings.Index(repositoryName, "/")]
}
