package monitor

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"watch_tower/pkg/model"
	"watch_tower/pkg/vars"
)

var testServer = model.Server{ID: 1, GuildID: "g1", Host: "1.2.3.4", Port: 27015}

func TestEntries_StatusColor(t *testing.T) {
	online := Entry{Info: model.ServerInfo{Online: true}}
	offline := Entry{}

	tests := []struct {
		name    string
		entries Entries
		want    int
	}{
		{name: "no servers", entries: nil, want: vars.ColorEmpty},
		{name: "all online", entries: Entries{online, online}, want: vars.ColorOK},
		{name: "some offline", entries: Entries{online, offline}, want: vars.ColorWarning},
		{name: "all offline", entries: Entries{offline, offline}, want: vars.ColorDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.entries.StatusColor())
		})
	}
}

func TestEntry_Field(t *testing.T) {
	tests := []struct {
		name      string
		info      model.ServerInfo
		wantName  string
		wantValue string
	}{
		{
			name:      "offline",
			info:      model.ServerInfo{Online: false, Name: "ignored"},
			wantName:  "🔴 1.2.3.4:27015",
			wantValue: "`1.2.3.4:27015` · offline",
		},
		{
			name:      "minimal online",
			info:      model.ServerInfo{Online: true, Name: "My server", Players: 3, MaxPlayers: 10, Latency: 42 * time.Millisecond},
			wantName:  "🟢 My server",
			wantValue: "`1.2.3.4:27015` · 👥 3/10 · 📶 42 ms",
		},
		{
			name:      "no name uses the address",
			info:      model.ServerInfo{Online: true, MaxPlayers: 10},
			wantName:  "🟢 1.2.3.4:27015",
			wantValue: "`1.2.3.4:27015` · 👥 0/10 · 📶 0 ms",
		},
		{
			name:      "full and password protected",
			info:      model.ServerInfo{Online: true, Name: "My server", Password: true, Players: 10, MaxPlayers: 10},
			wantName:  "🟠 🔒 My server",
			wantValue: "`1.2.3.4:27015` · 👥 10/10 · full · 📶 0 ms",
		},
		{
			name:      "no max players is never full",
			info:      model.ServerInfo{Online: true, Name: "My server", Players: 0, MaxPlayers: 0},
			wantName:  "🟢 My server",
			wantValue: "`1.2.3.4:27015` · 👥 0/0 · 📶 0 ms",
		},
		{
			name: "all details",
			info: model.ServerInfo{
				Online: true, Name: "My server", Players: 12, MaxPlayers: 32, Bots: 2,
				Map: "gm_construct", Gamemode: "Sandbox", Latency: 42 * time.Millisecond,
				VAC: true, Version: "1.0", Tags: []string{"a", "b"},
			},
			wantName:  "🟢 My server",
			wantValue: "`1.2.3.4:27015` · 👥 10/32 · 🤖 2 · 🗺️ gm_construct · 🎮 Sandbox · 📶 42 ms\n-# 🛡️ VAC · v1.0 · 🏷️ a, b",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := Entry{Server: testServer, Info: tt.info}

			name, value := e.Field()

			assert.Equal(t, tt.wantName, name)
			assert.Equal(t, tt.wantValue, value)
		})
	}
}

func TestEntry_Text(t *testing.T) {
	t.Run("fits", func(t *testing.T) {
		e := Entry{Server: testServer, Info: model.ServerInfo{Online: true, Name: "My server", MaxPlayers: 10}}

		assert.Equal(t, "**🟢 My server**\n`1.2.3.4:27015` · 👥 0/10 · 📶 0 ms", e.text(1000))
	})

	t.Run("truncated to the limit", func(t *testing.T) {
		e := Entry{Server: testServer, Info: model.ServerInfo{
			Online: true, Name: strings.Repeat("N", 500), MaxPlayers: 10,
			Map: strings.Repeat("m", 500), Tags: []string{strings.Repeat("t", 500)},
		}}

		for _, limit := range []int{60, 150, 400, 1000} {
			text := e.text(limit)

			assert.LessOrEqual(t, utf8.RuneCountInString(text), limit, "limit %d", limit)
			assert.True(t, strings.HasPrefix(text, "**🟢 N"), "limit %d", limit)
		}
	})

	t.Run("name capped at the Discord field limit", func(t *testing.T) {
		e := Entry{Server: testServer, Info: model.ServerInfo{Online: true, Name: strings.Repeat("N", 500)}}

		name, _, _ := strings.Cut(strings.TrimPrefix(e.text(10_000), "**"), "**\n")

		assert.Equal(t, vars.MaxFieldName, utf8.RuneCountInString(name))
	})
}
