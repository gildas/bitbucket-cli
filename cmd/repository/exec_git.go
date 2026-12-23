package repository

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"

	"github.com/gildas/go-logger"
)

// GitClone clones a repository with the git command of the system
//
// git is executed directly, without a shell, so its arguments are never interpreted.
func GitClone(context context.Context, workspace, repository, destination, username string) (err error) {
	log := logger.Must(logger.FromContext(context)).Child("repository", "clone")

	cmd := exec.CommandContext(context, "git", gitCloneArgs(workspace, repository, destination, username)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	log.Infof("Executing command: %s", cmd.String())
	return cmd.Run()
}

// gitCloneArgs gets the arguments to clone a repository
func gitCloneArgs(workspace, repository, destination, username string) []string {
	repoURL := url.URL{
		Scheme: "https",
		Host:   "bitbucket.org",
		Path:   fmt.Sprintf("/%s/%s.git", workspace, repository),
		User:   url.User(username),
	}
	// After "--", git does not accept options anymore
	return []string{"clone", "--", repoURL.String(), destination}
}
