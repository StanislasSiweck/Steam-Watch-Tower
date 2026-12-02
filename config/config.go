package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"

	"watch_tower/pkg/vars"
)

type Config struct {
	DiscordToken   string `env:"DISCORD_TOKEN,notEmpty"`
	DiscordGuildID string `env:"DISCORD_GUILD_ID"`

	MySQLDSN string `env:"MYSQL_DSN,notEmpty"`

	RefreshSchedule string        `env:"REFRESH_SCHEDULE" envDefault:"@every 1m"`
	QueryTimeout    time.Duration `env:"QUERY_TIMEOUT" envDefault:"2s"`
	PageLimit       int           `env:"PAGE_LIMIT" envDefault:"10"`

	ConnectURL string `env:"CONNECT_URL"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read .env: %w", err)
	}

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) validate() error {
	switch {
	case c.QueryTimeout <= 0:
		return errors.New("QUERY_TIMEOUT must be strictly positive")
	case c.PageLimit < 1 || c.PageLimit > vars.MaxPageLimit:
		return fmt.Errorf("PAGE_LIMIT must be between 1 and %d", vars.MaxPageLimit)
	case c.ConnectURL != "" && c.PageLimit > vars.MaxPageLimitWithConnect:
		return fmt.Errorf("PAGE_LIMIT must be at most %d with CONNECT_URL (\"Connect\" buttons)", vars.MaxPageLimitWithConnect)
	}

	if c.ConnectURL != "" {
		u, err := url.Parse(c.ConnectURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
			!strings.Contains(c.ConnectURL, vars.ConnectAddrPlaceholder) {
			return fmt.Errorf("CONNECT_URL must be an http(s) URL containing %s, e.g. https://example.com/connect?ip=%s",
				vars.ConnectAddrPlaceholder, vars.ConnectAddrPlaceholder)
		}
	}
	return nil
}
