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

func TestRepository_getAggregatedState(t *testing.T) {
	const (
		skipped    = `{"status":"completed","conclusion":"skipped"}`
		success    = `{"status":"completed","conclusion":"success"}`
		failure    = `{"status":"completed","conclusion":"failure"}`
		inProgress = `{"status":"in_progress","conclusion":null}`
		waiting    = `{"status":"waiting","conclusion":null}`
	)

	testCases := []struct {
		desc     string
		checks   string
		expected string
		wantErr  bool
	}{
		{desc: "skipped before in progress", checks: skipped + "," + inProgress, expected: Pending},
		{desc: "skipped before failure", checks: skipped + "," + failure, wantErr: true},
		{desc: "waiting", checks: success + "," + waiting, expected: Pending},
		{desc: "skipped and success", checks: skipped + "," + success, expected: Success},
		{desc: "only skipped", checks: skipped, expected: Success},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("GET /repos/traefik/test/commits/abc/check-runs", func(rw http.ResponseWriter, req *http.Request) {
				assert.Equal(t, "100", req.URL.Query().Get("per_page"))
				_, _ = rw.Write([]byte(`{"check_runs":[` + test.checks + `]}`))
			})
			mux.HandleFunc("GET /repos/traefik/test/commits/abc/status", func(rw http.ResponseWriter, _ *http.Request) {
				_, _ = rw.Write([]byte(`{"state":"pending","total_count":0}`))
			})

			server := httptest.NewServer(mux)
			t.Cleanup(server.Close)

			client, err := github.NewClient(github.WithURLs(&server.URL, nil))
			require.NoError(t, err)

			r := &Repository{client: client, owner: "traefik", name: "test"}
			pr := &github.PullRequest{Head: &github.PullRequestBranch{SHA: new("abc")}}

			state, err := r.getAggregatedState(t.Context(), pr)
			if test.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expected, state)
		})
	}
}

func TestRepository_Process_blocked(t *testing.T) {
	testCases := []struct {
		desc     string
		labels   string
		expected []string
	}{
		{
			desc:     "first attempt: retry later",
			labels:   `[]`,
			expected: []string{"retry-1", "in-progress"},
		},
		{
			desc:     "still blocked after the last retry: call a human",
			labels:   `[{"name":"retry-1"},{"name":"in-progress"}]`,
			expected: []string{"human"},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			var added []string

			mux := http.NewServeMux()
			mux.HandleFunc("GET /repos/traefik/test/pulls/1", func(rw http.ResponseWriter, _ *http.Request) {
				_, _ = rw.Write([]byte(`{"number":1,"mergeable":true,"mergeable_state":"blocked","head":{"sha":"abc"},"base":{"repo":{}},"labels":` + test.labels + `}`))
			})
			mux.HandleFunc("GET /repos/traefik/test/commits/abc/check-runs", func(rw http.ResponseWriter, _ *http.Request) {
				_, _ = rw.Write([]byte(`{"check_runs":[]}`))
			})
			mux.HandleFunc("GET /repos/traefik/test/commits/abc/status", func(rw http.ResponseWriter, _ *http.Request) {
				_, _ = rw.Write([]byte(`{"state":"success"}`))
			})
			mux.HandleFunc("POST /repos/traefik/test/issues/1/labels", func(rw http.ResponseWriter, req *http.Request) {
				var labels []string
				assert.NoError(t, json.NewDecoder(req.Body).Decode(&labels))
				added = append(added, labels...)
				_, _ = rw.Write([]byte(`[]`))
			})
			mux.HandleFunc("DELETE /repos/traefik/test/issues/1/labels/{label}", func(rw http.ResponseWriter, _ *http.Request) {
				_, _ = rw.Write([]byte(`[]`))
			})

			server := httptest.NewServer(mux)
			t.Cleanup(server.Close)

			client, err := github.NewClient(github.WithURLs(&server.URL, nil))
			require.NoError(t, err)

			r := &Repository{
				client:  client,
				owner:   "traefik",
				name:    "test",
				markers: conf.Markers{MergeRetryPrefix: "retry-", MergeInProgress: "in-progress", NeedHumanMerge: "human"},
				retry:   conf.Retry{Number: 1, OnMergeable: true},
				config:  conf.RepoConfig{MinReview: new(0), NeedMilestone: new(false), AddErrorInComment: new(false)},
			}

			_ = r.Process(t.Context(), 1)

			assert.Equal(t, test.expected, added)
		})
	}
}
