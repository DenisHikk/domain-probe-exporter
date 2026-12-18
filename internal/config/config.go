package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Domains  []DomainConfig `yaml:"domains"`
	Timeout  time.Duration  `yaml:"timeout"`
	CacheTTL time.Duration  `yaml:"cache_ttl"`
	Port     string         `yaml:"port"`
}

type DomainConfig struct {
	Domain      string `yaml:"name"`
	WhoisServer string `yaml:"whois_server"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}

	if cfg.Timeout <= 0 {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.CacheTTL <= 0 {
		cfg.CacheTTL = time.Hour
	}

	cfg.Port, err = normalizePort(cfg.Port)
	if err != nil {
		return nil, err
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) validate() error {
	if len(c.Domains) == 0 {
		return fmt.Errorf("no domains specified")
	}

	seen := make(map[string]struct{}, len(c.Domains))
	for i := range c.Domains {
		d := &c.Domains[i]
		d.Domain = strings.TrimSpace(d.Domain)
		if d.Domain == "" {
			return fmt.Errorf("domains[%d].name is empty", i)
		}
		if _, ok := seen[d.Domain]; ok {
			return fmt.Errorf("duplicate domain %q", d.Domain)
		}
		seen[d.Domain] = struct{}{}
	}

	return nil
}

func normalizePort(raw string) (string, error) {
	p := strings.TrimSpace(raw)
	p = strings.TrimPrefix(p, ":")
	if p == "" {
		return "9093", nil
	}

	n, err := strconv.Atoi(p)
	if err != nil || n < 1 || n > 65535 {
		return "", fmt.Errorf("invalid port %q: must be an integer between 1 and 65535", raw)
	}
	return strconv.Itoa(n), nil
}
