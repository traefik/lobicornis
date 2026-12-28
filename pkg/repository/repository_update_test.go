package repository

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-github/v94/github"
	"github.com/stretchr/testify/require"
)

func TestRepository_update_githubAPI(t *testing.T) {
	testCases := []struct {
		desc    string
		status  int
		wantErr bool
	}{
		{desc: "scheduled by GitHub", status: http.StatusAccepted},
		{desc: "refused by GitHub", status: http.StatusUnprocessableEntity, wantErr: true},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("POST /repos/traefik/test/issues/1/labels", func(rw http.ResponseWriter, _ *http.Request) {
				_, _ = rw.Write([]byte(`[]`))
			})
			mux.HandleFunc("PUT /repos/traefik/test/pulls/1/update-branch", func(rw http.ResponseWriter, _ *http.Request) {
				rw.WriteHeader(test.status)
				_, _ = rw.Write([]byte(`{}`))
			})

			server := httptest.NewServer(mux)
			t.Cleanup(server.Close)

			client, err := github.NewClient(github.WithURLs(&server.URL, nil))
			require.NoError(t, err)

			r := &Repository{client: client, owner: "traefik", name: "test"}
			pr := &github.PullRequest{
				Number: new(1),
				Base: &github.PullRequestBranch{Repo: &github.Repository{
					Name:   new("test"),
					Owner:  &github.User{Login: new("traefik")},
					GitURL: new("git://github.com/traefik/test.git"),
				}},
				Head: &github.PullRequestBranch{Repo: &github.Repository{GitURL: new("git://github.com/fork/test.git")}},
			}

			err = r.update(t.Context(), pr)
			if test.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
		})
	}
}
