package conf

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	testCases := []struct {
		desc     string
		filename string
		expected Configuration
	}{
		{
			desc:     "simple",
			filename: filepath.FromSlash("./fixtures/config.yml"),
			expected: Configuration{
				Github: Github{
					User:  "ldez",
					Token: "XXXX",
					URL:   "http://my-private-github.com",
				},
				Git: Git{
					Email:    "bot@example.com",
					UserName: "botname",
					SSH:      true,
				},
				Server: Server{
					Port: 80,
				},
				Markers: Markers{
					LightReview:       "bot/light-review",
					NeedMerge:         "status/3-needs-merge",
					NeedDesignReview:  "status/1-needs-design-review",
					NeedReview:        "status/2-needs-review",
					MergeInProgress:   "status/4-merge-in-progress",
					MergeMethodPrefix: "bot/merge-method-",
					MergeRetryPrefix:  "bot/merge-retry-",
					NeedHumanMerge:    "bot/need-human-merge",
					NoMerge:           "bot/no-merge",
					MergeNoRebase:     "bot/merge-no-rebase",
				},
				Retry: Retry{
					Interval:    1 * time.Minute,
					Number:      0,
					OnMergeable: false,
					OnStatuses:  false,
				},
				Default: RepoConfig{
					MergeMethod:       new("squash"),
					MinLightReview:    new(0),
					MinReview:         new(1),
					NeedMilestone:     new(true),
					CheckNeedUpToDate: new(false),
					ForceNeedUpToDate: new(true),
					AddErrorInComment: new(false),
					CommitMessage:     new("empty"),
				},
				Extra: Extra{
					DryRun:   true,
					LogLevel: "info",
				},
				Repositories: map[string]*RepoConfig{
					"ldez/myrepo1": {
						MergeMethod:       new("squash"),
						MinLightReview:    new(1),
						MinReview:         new(0),
						NeedMilestone:     new(true),
						CheckNeedUpToDate: new(false),
						ForceNeedUpToDate: new(true),
						AddErrorInComment: new(false),
						CommitMessage:     new("empty"),
					},
					"ldez/myrepo2": {
						MergeMethod:       new("squash"),
						MinLightReview:    new(1),
						MinReview:         new(1),
						NeedMilestone:     new(false),
						CheckNeedUpToDate: new(false),
						ForceNeedUpToDate: new(true),
						AddErrorInComment: new(false),
						CommitMessage:     new("description"),
					},
				},
			},
		},
		{
			desc:     "defaulting",
			filename: filepath.FromSlash("./fixtures/config_01.yml"),
			expected: Configuration{
				Github: Github{
					User:  "ldez",
					Token: "XXXX",
					URL:   "http://my-private-github.com",
				},
				Git: Git{
					Email:    "bot@example.com",
					UserName: "botname",
					SSH:      true,
				},
				Server: Server{
					Port: 80,
				},
				Markers: Markers{
					LightReview:       "bot/ooo",
					NeedMerge:         "status/3-needs-merge",
					NeedDesignReview:  "status/1-needs-design-review",
					NeedReview:        "status/2-needs-review",
					MergeInProgress:   "status/4-merge-in-progress",
					MergeMethodPrefix: "bot/merge-method-",
					MergeRetryPrefix:  "bot/merge-retry-",
					NeedHumanMerge:    "bot/need-human-merge",
					NoMerge:           "bot/no-merge",
					MergeNoRebase:     "bot/merge-no-rebase",
				},
				Retry: Retry{
					Interval:    1 * time.Minute,
					Number:      0,
					OnMergeable: false,
					OnStatuses:  false,
				},
				Default: RepoConfig{
					MergeMethod:       new("squash"),
					MinLightReview:    new(25),
					MinReview:         new(1),
					NeedMilestone:     new(true),
					CheckNeedUpToDate: new(false),
					ForceNeedUpToDate: new(true),
					AddErrorInComment: new(false),
					CommitMessage:     new("empty"),
				},
				Extra: Extra{
					DryRun:   true,
					LogLevel: "info",
				},
				Repositories: map[string]*RepoConfig{
					"ldez/myrepo1": {
						MergeMethod:       new("squash"),
						MinLightReview:    new(25),
						MinReview:         new(0),
						NeedMilestone:     new(true),
						CheckNeedUpToDate: new(false),
						ForceNeedUpToDate: new(true),
						AddErrorInComment: new(false),
						CommitMessage:     new("empty"),
					},
					"ldez/myrepo2": {
						MergeMethod:       new("squash"),
						MinLightReview:    new(1),
						MinReview:         new(1),
						NeedMilestone:     new(false),
						CheckNeedUpToDate: new(false),
						ForceNeedUpToDate: new(true),
						AddErrorInComment: new(false),
						CommitMessage:     new("empty"),
					},
				},
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			cfg, err := Load(test.filename)
			require.NoError(t, err)

			assert.Equal(t, test.expected, cfg)
		})
	}
}
