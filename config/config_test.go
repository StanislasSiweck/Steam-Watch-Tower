package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		t.Setenv("DISCORD_TOKEN", "token")
		t.Setenv("MYSQL_DSN", "dsn")

		cfg, err := Load()

		require.NoError(t, err)
		assert.Equal(t, "token", cfg.DiscordToken)
		assert.Equal(t, "@every 1m", cfg.RefreshSchedule)
		assert.Equal(t, 2*time.Second, cfg.QueryTimeout)
		assert.Equal(t, 10, cfg.PageLimit)
	})

	t.Run("missing token", func(t *testing.T) {
		t.Setenv("DISCORD_TOKEN", "")
		t.Setenv("MYSQL_DSN", "dsn")

		_, err := Load()

		assert.ErrorContains(t, err, "DISCORD_TOKEN")
	})
}

func TestValidate(t *testing.T) {
	valid := Config{QueryTimeout: time.Second, PageLimit: 10}

	tests := []struct {
		name    string
		edit    func(c *Config)
		wantErr string
	}{
		{name: "valid", edit: func(c *Config) {}},
		{name: "valid connect URL", edit: func(c *Config) { c.ConnectURL = "https://example.com/?ip={addr}" }},
		{name: "zero timeout", edit: func(c *Config) { c.QueryTimeout = 0 }, wantErr: "QUERY_TIMEOUT"},
		{name: "page limit too small", edit: func(c *Config) { c.PageLimit = 0 }, wantErr: "PAGE_LIMIT"},
		{name: "page limit too big", edit: func(c *Config) { c.PageLimit = 26 }, wantErr: "PAGE_LIMIT"},
		{name: "page limit too big with connect URL", edit: func(c *Config) {
			c.PageLimit = 11
			c.ConnectURL = "https://example.com/?ip={addr}"
		}, wantErr: "PAGE_LIMIT"},
		{name: "connect URL without placeholder", edit: func(c *Config) { c.ConnectURL = "https://example.com/" }, wantErr: "CONNECT_URL"},
		{name: "connect URL not http", edit: func(c *Config) { c.ConnectURL = "steam://connect/{addr}" }, wantErr: "CONNECT_URL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := valid
			tt.edit(&c)

			err := c.validate()

			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tt.wantErr)
			}
		})
	}
}
