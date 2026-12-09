package utils

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/assert"
)

func TestTruncate(t *testing.T) {
	tests := []struct {
		name  string
		value string
		limit int
		want  string
	}{
		{"shorter than limit", "hello", 10, "hello"},
		{"exactly at limit", "hello", 5, "hello"},
		{"longer than limit", "hello world", 5, "hell…"},
		{"empty string", "", 5, ""},
		{"multi-byte runes", "éèàùçô", 4, "éèà…"},
		{"limit of one", "hello", 1, "…"},
		{"limit of zero", "hello", 0, "…"},
		{"negative limit", "hello", -3, "…"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Truncate(tt.value, tt.limit))
		})
	}
}

func TestIsDiscordError(t *testing.T) {

	tests := []struct {
		name string
		err  error
		code int
		want bool
	}{
		{"matching code", &discordgo.RESTError{Message: &discordgo.APIErrorMessage{Code: discordgo.ErrCodeUnknownMessage}}, discordgo.ErrCodeUnknownMessage, true},
		{"other code", &discordgo.RESTError{Message: &discordgo.APIErrorMessage{Code: discordgo.ErrCodeMissingAccess}}, discordgo.ErrCodeUnknownMessage, false},
		{"wrapped matching code", fmt.Errorf("edit: %w", &discordgo.RESTError{Message: &discordgo.APIErrorMessage{Code: discordgo.ErrCodeUnknownMessage}}), discordgo.ErrCodeUnknownMessage, true},
		{"rest error without message", &discordgo.RESTError{}, discordgo.ErrCodeUnknownMessage, false},
		{"plain error", errors.New("boom"), discordgo.ErrCodeUnknownMessage, false},
		{"nil error", nil, discordgo.ErrCodeUnknownMessage, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, IsDiscordError(tt.err, tt.code))
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		want     string
	}{
		{"zero", 0, "0 s"},
		{"seconds", 45 * time.Second, "45 s"},
		{"just under a minute", 59*time.Second + 999*time.Millisecond, "59 s"},
		{"exactly a minute", time.Minute, "1 min"},
		{"minutes truncated", 12*time.Minute + 59*time.Second, "12 min"},
		{"just under an hour", 59*time.Minute + 59*time.Second, "59 min"},
		{"exactly an hour", time.Hour, "1h00"},
		{"hours and minutes", 2*time.Hour + 30*time.Minute + 10*time.Second, "2h30"},
		{"more than a day", 25*time.Hour + 1*time.Minute, "25h01"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, FormatDuration(tt.duration))
		})
	}
}
