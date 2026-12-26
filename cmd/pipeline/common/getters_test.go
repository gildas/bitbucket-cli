package plcommon_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	plcommon "github.com/gildas/bitbucket-cli/cmd/pipeline/common"
	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/gildas/bitbucket-cli/cmd/repository"
	"github.com/gildas/bitbucket-cli/cmd/workspace"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newPipelineServer creates a server that lists pipelines like Bitbucket does:
// by page number, and sorted by creation date
func newPipelineServer(t *testing.T, count int, requests *int) *httptest.Server {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2.0/repositories/myworkspace/myrepository/pipelines" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		*requests++
		query := r.URL.Query()
		page, pagelen := 1, 10
		if value, err := strconv.Atoi(query.Get("page")); err == nil {
			page = value
		}
		if value, err := strconv.Atoi(query.Get("pagelen")); err == nil {
			pagelen = value
		}
		values := []map[string]int{}
		for index := (page - 1) * pagelen; index < page*pagelen && index < count; index++ {
			buildNumber := index + 1
			if query.Get("sort") == "-created_on" {
				buildNumber = count - index
			}
			values = append(values, map[string]int{"build_number": buildNumber})
		}
		response := map[string]any{"values": values, "page": page, "pagelen": pagelen, "size": count}
		if page*pagelen < count {
			query.Set("page", strconv.Itoa(page+1))
			response["next"] = fmt.Sprintf("%s%s?%s", server.URL, r.URL.Path, query.Encode())
		}
		_ = json.NewEncoder(w).Encode(response)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestGetPipelineIDsFetchesOnlyTheLatestPipeline(t *testing.T) {
	const count = 1234
	requests := 0
	server := newPipelineServer(t, count, &requests)

	oldCurrent := profile.Current
	defer func() { profile.Current = oldCurrent }()
	apiRoot, err := url.Parse(server.URL)
	require.NoError(t, err)
	profile.Current = &profile.Profile{APIRoot: apiRoot, DefaultPageLength: 50, AccessToken: "dummy-token"}

	ctx := logger.Create("test", &logger.NilStream{}).ToContext(context.Background())
	cmd := &cobra.Command{}
	cmd.SetContext(ctx)
	cmd.Flags().String("profile", "", "")

	ids, err := plcommon.GetPipelineIDsFromRepository(ctx, cmd, &repository.Repository{
		Slug:      "myrepository",
		Workspace: &workspace.Workspace{Slug: "myworkspace"},
	})
	require.NoError(t, err)
	assert.Equal(t, 1, requests, "the history of the repository should not be fetched")
	require.Len(t, ids, count)
	assert.Equal(t, "1", ids[0])
	assert.Equal(t, strconv.Itoa(count), ids[count-1])
}

func TestGetPipelineIDsIsEmptyWithoutPipelines(t *testing.T) {
	requests := 0
	server := newPipelineServer(t, 0, &requests)

	oldCurrent := profile.Current
	defer func() { profile.Current = oldCurrent }()
	apiRoot, err := url.Parse(server.URL)
	require.NoError(t, err)
	profile.Current = &profile.Profile{APIRoot: apiRoot, DefaultPageLength: 50, AccessToken: "dummy-token"}

	ctx := logger.Create("test", &logger.NilStream{}).ToContext(context.Background())
	cmd := &cobra.Command{}
	cmd.SetContext(ctx)
	cmd.Flags().String("profile", "", "")

	ids, err := plcommon.GetPipelineIDsFromRepository(ctx, cmd, &repository.Repository{
		Slug:      "myrepository",
		Workspace: &workspace.Workspace{Slug: "myworkspace"},
	})
	require.NoError(t, err)
	assert.Empty(t, ids)
}
