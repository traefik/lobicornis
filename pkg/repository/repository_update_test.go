package repository

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-github/v94/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepository_update(t *testing.T) {
	const (
		simpleCommit = `{"parents":[{"sha":"a"}]}`
		mergeCommit  = `{"parents":[{"sha":"a"},{"sha":"b"}]}`
	)

	testCases := []struct {
		desc      string
		commits   string
		fork      bool
		canModify bool
		headRef   string
		dryRun    bool
		basePath  string
		status    int
		response  string
		expected  string
		wantErr   string
	}{
		{desc: "rebase", commits: simpleCommit, expected: "REBASE"},
		{desc: "keep merge commits", commits: simpleCommit + "," + mergeCommit, expected: "MERGE"},
		{desc: "fork, modification allowed", commits: simpleCommit, fork: true, canModify: true, headRef: "main", expected: "REBASE"},
		{desc: "fork, modification not allowed", commits: simpleCommit, fork: true, expected: "MERGE"},
		{desc: "GitHub Enterprise", commits: simpleCommit, basePath: "/api/v3/", expected: "REBASE"},
		{desc: "dry run", commits: simpleCommit, dryRun: true},
		{desc: "default branch", headRef: "main", wantErr: "cannot be updated"},
		{desc: "conflict", commits: simpleCommit, response: `{"errors":[{"message":"merge conflict"}]}`, expected: "REBASE", wantErr: "merge conflict"},
		{desc: "HTTP error", commits: simpleCommit, status: http.StatusBadGateway, expected: "REBASE", wantErr: "502"},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			var method string

			mux := http.NewServeMux()
			mux.HandleFunc("GET /repos/traefik/test/pulls/1/commits", func(rw http.ResponseWriter, _ *http.Request) {
				_, _ = rw.Write([]byte("[" + test.commits + "]"))
			})
			mux.HandleFunc("POST /repos/traefik/test/issues/1/labels", func(rw http.ResponseWriter, _ *http.Request) {
				_, _ = rw.Write([]byte(`[]`))
			})
			mux.HandleFunc("POST /graphql", func(rw http.ResponseWriter, req *http.Request) {
				var body struct {
					Variables struct {
						Input map[string]string `json:"input"`
					} `json:"variables"`
				}
				assert.NoError(t, json.NewDecoder(req.Body).Decode(&body))
				assert.Equal(t, "PR_1", body.Variables.Input["pullRequestId"])
				assert.Equal(t, "abc", body.Variables.Input["expectedHeadOid"])
				method = body.Variables.Input["updateMethod"]

				if test.status != 0 {
					rw.WriteHeader(test.status)
				}
				_, _ = rw.Write([]byte(test.response))
			})

			root := http.NewServeMux()
			root.Handle("/", mux)
			root.Handle("/api/v3/", http.StripPrefix("/api/v3", mux))
			root.Handle("/api/graphql", http.StripPrefix("/api", mux))

			server := httptest.NewServer(root)
			t.Cleanup(server.Close)

			client, err := github.NewClient(github.WithURLs(new(server.URL+test.basePath), nil))
			require.NoError(t, err)

			base := &github.Repository{GitURL: new("git://github.com/traefik/test.git"), DefaultBranch: new("main")}
			head := base
			if test.fork {
				head = &github.Repository{GitURL: new("git://github.com/fork/test.git")}
			}

			pr := &github.PullRequest{
				Number:              new(1),
				NodeID:              new("PR_1"),
				MaintainerCanModify: &test.canModify,
				Base:                &github.PullRequestBranch{Repo: base},
				Head:                &github.PullRequestBranch{Repo: head, SHA: new("abc"), Ref: &test.headRef},
			}

			r := &Repository{client: client, owner: "traefik", name: "test", dryRun: test.dryRun}

			err = r.update(t.Context(), pr)
			if test.wantErr != "" {
				require.ErrorContains(t, err, test.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.expected, method)
		})
	}
}
