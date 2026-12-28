package repository

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/go-github/v94/github"
	"github.com/rs/zerolog/log"
)

// GitHub methods to update a PR branch.
const (
	updateMethodMerge  = "MERGE"
	updateMethodRebase = "REBASE"
)

// go-github only supports the merge method.
const updateBranchMutation = `mutation($input: UpdatePullRequestBranchInput!) {
  updatePullRequestBranch(input: $input) { clientMutationId }
}`

func (r *Repository) update(ctx context.Context, pr *github.PullRequest) error {
	logger := log.Ctx(ctx)

	if isOnMainRepository(pr) && pr.Head.GetRef() == pr.Base.GetRepo().GetDefaultBranch() {
		return fmt.Errorf("the default branch %q on a main repository cannot be updated", pr.Head.GetRef())
	}

	method, err := r.getUpdateMethod(ctx, pr)
	if err != nil {
		return err
	}

	logger.Info().Msgf("UPDATE(%s)", method)

	err = r.addLabels(ctx, pr, r.markers.MergeInProgress)
	if err != nil {
		logger.Error().Err(err).Msg("unable to add labels")
	}

	if r.dryRun {
		return nil
	}

	return r.updateBranch(ctx, pr, method)
}

// getUpdateMethod returns the merge method when a rebase would lose merge commits or is not allowed.
func (r *Repository) getUpdateMethod(ctx context.Context, pr *github.PullRequest) (string, error) {
	if !pr.GetMaintainerCanModify() && !isOnMainRepository(pr) {
		return updateMethodMerge, nil
	}

	opts := &github.ListOptions{PerPage: 100}

	for commit, err := range r.client.PullRequests.ListCommitsIter(ctx, r.owner, r.name, pr.GetNumber(), opts) {
		if err != nil {
			return "", fmt.Errorf("failed to list commits: %w", err)
		}

		if len(commit.Parents) > 1 {
			return updateMethodMerge, nil
		}
	}

	return updateMethodRebase, nil
}

func (r *Repository) updateBranch(ctx context.Context, pr *github.PullRequest, method string) error {
	body := map[string]any{
		"query": updateBranchMutation,
		"variables": map[string]any{
			"input": map[string]string{
				"pullRequestId":   pr.GetNodeID(),
				"expectedHeadOid": pr.Head.GetSHA(),
				"updateMethod":    method,
			},
		},
	}

	// GitHub Enterprise serves REST on /api/v3/ and GraphQL on /api/graphql.
	endpoint := strings.TrimSuffix(r.client.BaseURL(), "v3/") + "graphql"

	req, err := r.client.NewRequest(ctx, http.MethodPost, endpoint, body)
	if err != nil {
		return err
	}

	var result struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}

	_, err = r.client.Do(req, &result)
	if err != nil {
		return err
	}

	// GraphQL reports errors with the status 200.
	if len(result.Errors) > 0 {
		return errors.New(result.Errors[0].Message)
	}

	return nil
}
