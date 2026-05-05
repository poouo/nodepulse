package config

import (
	"crypto/rand"
	"encoding/hex"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App      AppConfig      `yaml:"app"`
	Database DatabaseConfig `yaml:"database"`
	Auth     AuthConfig     `yaml:"auth"`
	Agent    AgentConfig    `yaml:"agent"`
}

type AppConfig struct {
	Title string `yaml:"title"`
	Host  string `yaml:"host"`
	Port  int    `yaml:"port"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}

type AuthConfig struct {
	AdminUsername   string `yaml:"admin_username"`
	AdminPassword   string `yaml:"admin_password"`
	JWTSecret       string `yaml:"jwt_secret"`
	JWTExpiryHours  int    `yaml:"jwt_expiry_hours"`
}

type AgentConfig struct {
	DefaultTimeout    int `yaml:"default_timeout"`
	PollInterval      int `yaml:"poll_interval"`
	HeartbeatInterval int `yaml:"heartbeat_interval"`
	OfflineThreshold  int `yaml:"offline_threshold"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	cfg.applyDefaults()
	cfg.applyEnvOverrides()
	return cfg, nil
}

func (c *Config) applyDefaults() {
	if c.App.Host == "" {
		c.App.Host = "0.0.0.0"
	}
	if c.App.Port == 0 {
		c.App.Port = 5000
	}
	if c.Database.Path == "" {
		c.Database.Path = "data/probe.db"
	}
	if c.Auth.JWTExpiryHours == 0 {
		c.Auth.JWTExpiryHours = 24
	}
	if c.Agent.DefaultTimeout == 0 {
		c.Agent.DefaultTimeout = 30
	}
	if c.Agent.PollInterval == 0 {
		c.Agent.PollInterval = 2
	}
	if c.Agent.HeartbeatInterval == 0 {
		c.Agent.HeartbeatInterval = 30
	}
	if c.Agent.OfflineThreshold == 0 {
		c.Agent.OfflineThreshold = 90
	}
	if c.Auth.JWTSecret == "" {
		b := make([]byte, 32)
		rand.Read(b)
		c.Auth.JWTSecret = hex.EncodeToString(b)
	}
}

func (c *Config) applyEnvOverrides() {
	if v := os.Getenv("PROBE_PORT"); v != "" {
		// simple override not needed for most cases
		_ = v
	}
	if v := os.Getenv("PROBE_DB_PATH"); v != "" {
		c.Database.Path = v
	}
	if v := os.Getenv("PROBE_JWT_SECRET"); v != "" {
		c.Auth.JWTSecret = v
	}
}
