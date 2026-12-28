package repository

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-github/v94/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traefik/lobicornis/v3/pkg/conf"
)

func TestRepository_merge_removesLabels(t *testing.T) {
	var labels []string

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /repos/traefik/test/pulls/1/merge", func(rw http.ResponseWriter, _ *http.Request) {
		_, _ = rw.Write([]byte(`{"merged":true}`))
	})
	mux.HandleFunc("GET /repos/traefik/test/issues/1", func(rw http.ResponseWriter, _ *http.Request) {
		_, _ = rw.Write([]byte(`{"labels":[{"name":"area/foo"},{"name":"needs-design-review"},{"name":"needs-review"},{"name":"needs-merge"}]}`))
	})
	mux.HandleFunc("PUT /repos/traefik/test/issues/1/labels", func(rw http.ResponseWriter, req *http.Request) {
		assert.NoError(t, json.NewDecoder(req.Body).Decode(&labels))
		_, _ = rw.Write([]byte(`[]`))
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := github.NewClient(github.WithURLs(&server.URL, nil))
	require.NoError(t, err)

	markers := conf.Markers{NeedMerge: "needs-merge", NeedDesignReview: "needs-design-review", NeedReview: "needs-review"}
	r := New(client, "traefik/test", "", markers, conf.Retry{}, conf.Git{}, conf.RepoConfig{}, conf.Extra{})

	err = r.merge(t.Context(), &github.PullRequest{Number: new(1), MaintainerCanModify: new(true)}, conf.MergeMethodMerge)
	require.NoError(t, err)

	assert.Equal(t, []string{"area/foo"}, labels)
}
