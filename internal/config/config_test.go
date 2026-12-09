package config

import (
	"testing"
	"time"

	"github.com/caarlos0/env/v11"
)

func TestGitLabConfigValidate(t *testing.T) {
	valid := GitLabConfig{BoardV1Enabled: true, URL: "https://gitlab.example.com", Token: "token", Group: "team", PollInterval: 90 * time.Second}
	tests := []struct {
		name    string
		mutate  func(*GitLabConfig)
		enabled bool
		wantErr bool
	}{
		{name: "disabled", mutate: func(c *GitLabConfig) { *c = GitLabConfig{PollInterval: 90 * time.Second} }},
		{name: "disabled with existing credentials", mutate: func(c *GitLabConfig) { c.BoardV1Enabled = false }},
		{name: "enabled without credentials", mutate: func(c *GitLabConfig) { *c = GitLabConfig{BoardV1Enabled: true} }, enabled: true, wantErr: true},
		{name: "complete", mutate: func(*GitLabConfig) {}, enabled: true},
		{name: "plain HTTP", mutate: func(c *GitLabConfig) { c.URL = "http://gitlab.local" }, enabled: true},
		{name: "missing token", mutate: func(c *GitLabConfig) { c.Token = "" }, enabled: true, wantErr: true},
		{name: "missing group", mutate: func(c *GitLabConfig) { c.Group = "" }, enabled: true, wantErr: true},
		{name: "invalid URL", mutate: func(c *GitLabConfig) { c.URL = "gitlab.example.com" }, enabled: true, wantErr: true},
		{name: "too frequent polling", mutate: func(c *GitLabConfig) { c.PollInterval = 10 * time.Second }, enabled: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := valid
			tt.mutate(&cfg)
			if cfg.Enabled() != tt.enabled {
				t.Fatalf("Enabled() = %t; want %t", cfg.Enabled(), tt.enabled)
			}
			if err := cfg.validate(); (err != nil) != tt.wantErr {
				t.Fatalf("validate() = %v; wantErr %t", err, tt.wantErr)
			}
		})
	}
}

func TestBoardGroupsIntervals(t *testing.T) {
	cfg := GitLabConfig{Group: "money-mania", Groups: "money-mania,alpha-bet@5m", PollInterval: 150 * time.Second}
	groups, err := cfg.BoardGroups()
	if err != nil || len(groups) != 2 || groups[0].Path != "money-mania" || groups[0].Interval != 150*time.Second || groups[1].Path != "alpha-bet" || groups[1].Interval != 5*time.Minute {
		t.Fatalf("groups = %+v, err = %v", groups, err)
	}

	cfg.Groups = "money-mania,alpha-bet@10s"
	if _, err := cfg.BoardGroups(); err == nil {
		t.Fatal("accepted a group interval below the minimum")
	}
}

func TestGroupTokenOverride(t *testing.T) {
	t.Setenv("GITLAB_GROUP_TOKENS", "alpha-bet:alternate-token")
	var cfg GitLabConfig
	if err := env.Parse(&cfg); err != nil {
		t.Fatal(err)
	}
	cfg.Token = "default-token"
	if cfg.TokenForGroup("alpha-bet") != "alternate-token" || cfg.TokenForGroup("money-mania") != "default-token" {
		t.Fatal("group token selection failed")
	}
}
