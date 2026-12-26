package profile_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"

	"github.com/gildas/bitbucket-cli/cmd/profile"
	"github.com/spf13/cobra"
)

type testItem struct {
	ID string `json:"id"`
}

func (suite *ProfileSuite) TestGetAll_OriginalQueryIsPreservedForNextMissingParams() {
	oldCurrent := profile.Current
	defer func() { profile.Current = oldCurrent }()

	const filter = `target.ref_name="my-branch"`
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if r.URL.Path == "/pipelines" {
			if r.URL.Query().Get("page") == "" {
				suite.Assert().Equal(filter, q, "initial request should include original q")
				resp := map[string]interface{}{
					"values": []map[string]string{{"id": "1"}},
					"next":   server.URL + "/pipelines?page=2&pagelen=1",
				}
				_ = json.NewEncoder(w).Encode(resp)
				return
			}
			suite.Assert().Equal(filter, q, "second request should include original q even when next omits it")
			resp := map[string]interface{}{
				"values": []map[string]string{{"id": "2"}},
			}
			_ = json.NewEncoder(w).Encode(resp)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	apiRoot, err := url.Parse(server.URL)
	suite.Require().NoError(err)
	profile.Current = &profile.Profile{APIRoot: apiRoot, DefaultPageLength: 0, AccessToken: "dummy-token"}

	cmd := &cobra.Command{}
	cmd.Flags().String("profile", "", "")
	cmd.Flags().Int("page-length", 0, "")
	items, err := profile.GetAll[testItem](suite.Context, cmd, server.URL+"/pipelines?pagelen=1&q="+url.QueryEscape(filter))
	suite.Require().NoError(err)
	suite.Require().Len(items, 2)
	suite.Require().Equal("1", items[0].ID)
	suite.Require().Equal("2", items[1].ID)
}

func (suite *ProfileSuite) TestGetAll_DoesNotOverwriteExistingNextParams() {
	oldCurrent := profile.Current
	defer func() { profile.Current = oldCurrent }()

	const originalFilter = `target.ref_name="original"`
	const nextFilter = `target.ref_name="different"`
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if r.URL.Path == "/pipelines" {
			if r.URL.Query().Get("page") == "" {
				suite.Assert().Equal(originalFilter, q, "initial request should include original q")
				resp := map[string]interface{}{
					"values": []map[string]string{{"id": "1"}},
					"next":   server.URL + "/pipelines?page=2&pagelen=1&q=" + url.QueryEscape(nextFilter),
				}
				_ = json.NewEncoder(w).Encode(resp)
				return
			}
			suite.Assert().Equal(nextFilter, q, "existing q on next URL must not be overwritten")
			resp := map[string]interface{}{
				"values": []map[string]string{{"id": "2"}},
			}
			_ = json.NewEncoder(w).Encode(resp)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	apiRoot, err := url.Parse(server.URL)
	suite.Require().NoError(err)
	profile.Current = &profile.Profile{APIRoot: apiRoot, DefaultPageLength: 0, AccessToken: "dummy-token"}

	cmd := &cobra.Command{}
	cmd.Flags().String("profile", "", "")
	cmd.Flags().Int("page-length", 0, "")
	items, err := profile.GetAll[testItem](suite.Context, cmd, server.URL+"/pipelines?pagelen=1&q="+url.QueryEscape(originalFilter))
	suite.Require().NoError(err)
	suite.Require().Len(items, 2)
	suite.Require().Equal("1", items[0].ID)
	suite.Require().Equal("2", items[1].ID)
}

func (suite *ProfileSuite) TestGetAllWithLimit_LastPageDoesNotRepeatResources() {
	oldCurrent := profile.Current
	defer func() { profile.Current = oldCurrent }()

	const total = 200
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pipelines" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		// Bitbucket finds the first resource of a page from the page number and the page length
		query := r.URL.Query()
		page, pagelen := 1, 10
		if value, err := strconv.Atoi(query.Get("page")); err == nil {
			page = value
		}
		if value, err := strconv.Atoi(query.Get("pagelen")); err == nil {
			pagelen = value
		}
		values := []map[string]string{}
		for index := (page - 1) * pagelen; index < page*pagelen && index < total; index++ {
			values = append(values, map[string]string{"id": strconv.Itoa(index + 1)})
		}
		resp := map[string]interface{}{"values": values}
		if page*pagelen < total {
			query.Set("page", strconv.Itoa(page+1))
			resp["next"] = server.URL + "/pipelines?" + query.Encode()
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	apiRoot, err := url.Parse(server.URL)
	suite.Require().NoError(err)
	profile.Current = &profile.Profile{APIRoot: apiRoot, DefaultPageLength: 50, AccessToken: "dummy-token"}

	cmd := &cobra.Command{}
	cmd.Flags().String("profile", "", "")
	cmd.Flags().Int("page-length", 0, "")
	items, err := profile.GetAllWithLimit[testItem](suite.Context, cmd, server.URL+"/pipelines", 60)
	suite.Require().NoError(err)
	suite.Require().Len(items, 60)
	for index, item := range items {
		suite.Assert().Equal(strconv.Itoa(index+1), item.ID, "resource at index %d", index)
	}
}

func (suite *ProfileSuite) TestSend_V1PathIsNotPrefixedWithV2() {
	var gotPath, gotQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		_ = json.NewEncoder(w).Encode([]map[string]string{{"id": "1"}})
	}))
	defer server.Close()

	apiRoot, err := url.Parse(server.URL)
	suite.Require().NoError(err)
	current := &profile.Profile{APIRoot: apiRoot, AccessToken: "dummy-token"}

	var items []testItem
	err = current.Get(suite.Context, &cobra.Command{}, "/1.0/groups?group=myworkspace/developers", &items)
	suite.Require().NoError(err)
	suite.Assert().Equal("/1.0/groups", gotPath)
	suite.Assert().Equal("group=myworkspace/developers", gotQuery)
	suite.Require().Len(items, 1)

	err = current.Get(suite.Context, &cobra.Command{}, "/workspaces/myworkspace/projects", nil)
	suite.Require().NoError(err)
	suite.Assert().Equal("/2.0/workspaces/myworkspace/projects", gotPath)
}
