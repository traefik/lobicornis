package conf

import (
	"errors"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Configuration the global configuration.
type Configuration struct {
	Github       Github                 `yaml:"github"`
	Git          Git                    `yaml:"git"`
	Server       Server                 `yaml:"server"`
	Markers      Markers                `yaml:"markers"`
	Retry        Retry                  `yaml:"retry"`
	Default      RepoConfig             `yaml:"default"`
	Extra        Extra                  `yaml:"extra"`
	Repositories map[string]*RepoConfig `yaml:"repositories,omitempty"`
}

// Github the GitHub configuration.
type Github struct {
	User  string `yaml:"user,omitempty"`
	Token string `yaml:"token,omitempty"`
	URL   string `yaml:"url,omitempty"`
}

// Git the Git configuration.
type Git struct {
	Email    string `yaml:"email,omitempty"`
	UserName string `yaml:"userName,omitempty"`
	SSH      bool   `yaml:"ssh,omitempty"`
}

// Server the server configuration.
type Server struct {
	Port int `yaml:"port"`
}

// Markers the markers configuration.
type Markers struct {
	LightReview       string `yaml:"lightReview,omitempty"`
	NeedMerge         string `yaml:"needMerge,omitempty"`
	NeedDesignReview  string `yaml:"needDesignReview,omitempty"`
	NeedReview        string `yaml:"needReview,omitempty"`
	MergeInProgress   string `yaml:"mergeInProgress,omitempty"`
	MergeMethodPrefix string `yaml:"mergeMethodPrefix,omitempty"`
	MergeRetryPrefix  string `yaml:"mergeRetryPrefix,omitempty"`
	NeedHumanMerge    string `yaml:"needHumanMerge,omitempty"`
	MergeNoRebase     string `yaml:"mergeNoRebase,omitempty"`
	NoMerge           string `yaml:"noMerge,omitempty"`
}

// Retry the retry configuration.
type Retry struct {
	Interval    time.Duration `yaml:"interval,omitempty"`
	Number      int           `yaml:"number,omitempty"`
	OnMergeable bool          `yaml:"onMergeable,omitempty"`
	OnStatuses  bool          `yaml:"onStatuses,omitempty"`
}

// Extra the extra configuration.
type Extra struct {
	DryRun   bool   `yaml:"dryRun,omitempty"`
	LogLevel string `yaml:"logLevel,omitempty"`
}

// Load loads the configuration.
func Load(filename string) (Configuration, error) {
	file, err := os.Open(filename)
	if err != nil {
		return Configuration{}, err
	}

	cfg := Configuration{
		Github: Github{
			Token: os.Getenv("GITHUB_TOKEN"),
		},
		Server: Server{Port: 80},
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
			Interval: 1 * time.Minute,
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
			LogLevel: "info",
			DryRun:   true,
		},
		Repositories: map[string]*RepoConfig{},
	}
	err = yaml.NewDecoder(file).Decode(&cfg)
	if err != nil {
		return Configuration{}, err
	}

	for _, config := range cfg.Repositories {
		if config == nil {
			continue
		}

		applyDefault(config, cfg)
	}

	err = validate(cfg)
	if err != nil {
		return Configuration{}, err
	}

	return cfg, nil
}

func applyDefault(config *RepoConfig, cfg Configuration) {
	if config.CheckNeedUpToDate == nil {
		config.CheckNeedUpToDate = cfg.Default.CheckNeedUpToDate
	}

	if config.ForceNeedUpToDate == nil {
		config.ForceNeedUpToDate = cfg.Default.ForceNeedUpToDate
	}

	if config.MergeMethod == nil {
		config.MergeMethod = cfg.Default.MergeMethod
	}

	if config.MinLightReview == nil {
		config.MinLightReview = cfg.Default.MinLightReview
	}

	if config.MinReview == nil {
		config.MinReview = cfg.Default.MinReview
	}

	if config.NeedMilestone == nil {
		config.NeedMilestone = cfg.Default.NeedMilestone
	}

	if config.AddErrorInComment == nil {
		config.AddErrorInComment = cfg.Default.AddErrorInComment
	}

	if config.CommitMessage == nil {
		config.CommitMessage = cfg.Default.CommitMessage
	}

	if config.AllowCloseIssuesOn == nil {
		config.AllowCloseIssuesOn = cfg.Default.AllowCloseIssuesOn
	}
}

func validate(cfg Configuration) error {
	fields := map[string]string{
		"github.user":               cfg.Github.User,
		"git.email":                 cfg.Git.Email,
		"git.userName":              cfg.Git.UserName,
		"markers.needMerge":         cfg.Markers.NeedMerge,
		"markers.needDesignReview":  cfg.Markers.NeedDesignReview,
		"markers.needReview":        cfg.Markers.NeedReview,
		"markers.mergeInProgress":   cfg.Markers.MergeInProgress,
		"markers.lightReview":       cfg.Markers.LightReview,
		"markers.mergeMethodPrefix": cfg.Markers.MergeMethodPrefix,
		"markers.needHumanMerge":    cfg.Markers.NeedHumanMerge,
		"markers.noMerge":           cfg.Markers.NoMerge,
		"markers.mergeNoRebase":     cfg.Markers.MergeNoRebase,
	}

	for field, value := range fields {
		if value == "" {
			return fmt.Errorf("%s is required", field)
		}
	}

	if cfg.Default.GetMinReview() < 0 {
		return errors.New("default.minReview is invalid")
	}

	if cfg.Default.GetMinLightReview() < 0 {
		return errors.New("default.minLightReview is invalid")
	}

	if cfg.Default.GetMergeMethod() == "" {
		return errors.New("default.mergeMethod is required")
	}

	return nil
}
