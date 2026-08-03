package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Auth      AuthConfig      `yaml:"auth"`
	Database  DatabaseConfig  `yaml:"database"`
	Providers ProvidersConfig `yaml:"providers"`
	Workflows WorkflowsConfig `yaml:"workflows"`
}

type AuthConfig struct {
	Enabled    bool   `yaml:"enabled"`
	Provider   string `yaml:"provider"`
	JWKSURL    string `yaml:"jwks_url"`
	Issuer     string `yaml:"issuer"`
	Audience   string `yaml:"audience"`
	HMACSecret string `yaml:"hmac_secret"`
	SkipVerify bool   `yaml:"skip_verify"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Host string `yaml:"host"`
}

type DatabaseConfig struct {
	SupabaseURL string `yaml:"supabase_url"`
	SupabaseKey string `yaml:"supabase_key"`
}

type ProvidersConfig struct {
	GithubActions ProviderConfig `yaml:"github_actions"`
	GitlabCI      ProviderConfig `yaml:"gitlab_ci"`
	Jenkins       ProviderConfig `yaml:"jenkins"`
	ArgoCD        ArgoCDConfig   `yaml:"argocd"`
}

type ProviderConfig struct {
	Enabled bool `yaml:"enabled"`
}

type ArgoCDConfig struct {
	Enabled   bool   `yaml:"enabled"`
	ServerURL string `yaml:"server_url"`
	AuthToken string `yaml:"auth_token"`
}

type WorkflowsConfig struct {
	MaxConcurrentRuns     int `yaml:"max_concurrent_runs"`
	DefaultTimeoutMinutes int `yaml:"default_timeout_minutes"`
	RetentionDays         int `yaml:"retention_days"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Override with environment variables if set
	if enabled := os.Getenv("AUTH_ENABLED"); enabled != "" {
		cfg.Auth.Enabled = enabled == "true" || enabled == "TRUE" || enabled == "1"
	}
	if provider := os.Getenv("AUTH_PROVIDER"); provider != "" {
		cfg.Auth.Provider = provider
	}
	if jwksURL := os.Getenv("AUTH_JWKS_URL"); jwksURL != "" {
		cfg.Auth.JWKSURL = jwksURL
	}
	if issuer := os.Getenv("AUTH_ISSUER"); issuer != "" {
		cfg.Auth.Issuer = issuer
	}
	if audience := os.Getenv("AUTH_AUDIENCE"); audience != "" {
		cfg.Auth.Audience = audience
	}
	if skipVerify := os.Getenv("AUTH_SKIP_VERIFY"); skipVerify != "" {
		cfg.Auth.SkipVerify = skipVerify == "true" || skipVerify == "TRUE" || skipVerify == "1"
	}
	if supabaseURL := os.Getenv("SUPABASE_URL"); supabaseURL != "" {
		cfg.Database.SupabaseURL = supabaseURL
	}
	if supabaseKey := os.Getenv("SUPABASE_KEY"); supabaseKey != "" {
		cfg.Database.SupabaseKey = supabaseKey
	}

	return &cfg, nil
}

func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port: 8086,
			Host: "0.0.0.0",
		},
		Database: DatabaseConfig{},
		Providers: ProvidersConfig{
			GithubActions: ProviderConfig{Enabled: true},
			GitlabCI:      ProviderConfig{Enabled: false},
			Jenkins:       ProviderConfig{Enabled: false},
			ArgoCD:        ArgoCDConfig{Enabled: true},
		},
		Workflows: WorkflowsConfig{
			MaxConcurrentRuns:     10,
			DefaultTimeoutMinutes: 60,
			RetentionDays:         30,
		},
	}
}
