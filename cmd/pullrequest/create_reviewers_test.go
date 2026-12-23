package pullrequest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreate_NoDefaultReviewers(t *testing.T) {
	var created string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch path := r.URL.Path; {
		case r.Method == http.MethodPost:
			body, _ := io.ReadAll(r.Body)
			created = string(body)
			_, _ = w.Write([]byte(`{"type": "pullrequest", "id": 1, "title": "T", "draft": true}`))
		case strings.HasSuffix(path, "/refs/branches"):
			_, _ = w.Write([]byte(`{"values": [{"type": "branch", "name": "feat"}, {"type": "branch", "name": "develop"}]}`))
		case strings.HasSuffix(path, "/effective-default-reviewers"):
			_, _ = w.Write([]byte(`{"values": [{"type": "default_reviewer", "reviewer_type": "repository", "user": {"type": "user", "display_name": "Reviewer", "uuid": "{22222222-2222-2222-2222-222222222222}"}}]}`))
		case strings.HasSuffix(path, "/repositories/ws/repo"):
			_, _ = w.Write([]byte(`{"type": "repository", "slug": "repo", "name": "repo", "full_name": "ws/repo", "uuid": "{44444444-4444-4444-4444-444444444444}", "workspace": {"type": "workspace", "slug": "ws", "uuid": "{33333333-3333-3333-3333-333333333333}"}}`))
		case strings.HasSuffix(path, "/user"):
			_, _ = w.Write([]byte(`{"type": "user", "display_name": "Me", "uuid": "{11111111-1111-1111-1111-111111111111}"}`))
		default:
			_, _ = w.Write([]byte(`{"type": "workspace", "slug": "ws", "name": "ws", "uuid": "{33333333-3333-3333-3333-333333333333}"}`))
		}
	}))
	defer server.Close()
	apiRoot, err := url.Parse(server.URL)
	require.NoError(t, err)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	oldCurrent := profile.Current
	defer func() { profile.Current = oldCurrent }()
	profile.Current = &profile.Profile{Name: "test", APIRoot: apiRoot, AccessToken: "dummy-token"}

	root := &cobra.Command{Use: "bb", SilenceUsage: true}
	root.PersistentFlags().String("repository", "", "")
	root.PersistentFlags().String("workspace", "", "")
	root.PersistentFlags().String("git-remote", "", "")
	root.PersistentFlags().Bool("dry-run", false, "")
	root.AddCommand(Command)
	defer root.RemoveCommand(Command)
	ctx := logger.Create("test", &logger.NilStream{}).ToContext(context.Background())
	args := []string{"pullrequest", "create", "--repository", "ws/repo", "--title", "T", "--source", "feat", "--destination", "develop", "--draft"}

	root.SetArgs(args)
	require.NoError(t, root.ExecuteContext(ctx))
	assert.Contains(t, created, "22222222-2222-2222-2222-222222222222", "the default reviewers are added by default")

	root.SetArgs(append(args, "--no-default-reviewers"))
	require.NoError(t, root.ExecuteContext(ctx))
	assert.NotContains(t, created, "reviewers")
	assert.Contains(t, created, `"draft":true`)
}
