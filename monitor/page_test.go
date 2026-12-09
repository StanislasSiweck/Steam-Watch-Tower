package monitor

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"watch_tower/pkg/model"
	"watch_tower/pkg/vars"
)

func TestPage_PageNumber(t *testing.T) {
	tests := []struct {
		name   string
		offset int
		want   int
	}{
		{name: "first page", offset: 0, want: 1},
		{name: "second page", offset: 10, want: 2},
		{name: "third page", offset: 20, want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, (&Page{Offset: tt.offset, Limit: 10, Total: 25}).PageNumber())
		})
	}
}

func TestPage_PageCount(t *testing.T) {
	tests := []struct {
		name  string
		total int
		want  int
	}{
		{name: "no servers is still one page", total: 0, want: 1},
		{name: "exactly one page", total: 10, want: 1},
		{name: "one more server", total: 11, want: 2},
		{name: "partial last page", total: 25, want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, (&Page{Limit: 10, Total: tt.total}).PageCount())
		})
	}
}

func TestPage_Header(t *testing.T) {
	t.Run("no servers", func(t *testing.T) {
		assert.Contains(t, (&Page{Total: 0}).Header(), "No servers monitored")
	})

	t.Run("with servers", func(t *testing.T) {
		assert.Equal(t, "## 📡 Steam Watch Tower — 3 servers", (&Page{Total: 3}).Header())
	})
}

func TestPage_PageButtons(t *testing.T) {
	t.Run("single page", func(t *testing.T) {
		_, ok := (&Page{Offset: 0, Limit: 10, Total: 10}).pageButtons()

		assert.False(t, ok)
	})

	tests := []struct {
		name         string
		offset       int
		wantPrevOff  bool
		wantNextOff  bool
		wantPageText string
	}{
		{name: "first page", offset: 0, wantPrevOff: true, wantNextOff: false, wantPageText: "1/3"},
		{name: "middle page", offset: 10, wantPrevOff: false, wantNextOff: false, wantPageText: "2/3"},
		{name: "last page", offset: 20, wantPrevOff: false, wantNextOff: true, wantPageText: "3/3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row, ok := (&Page{Offset: tt.offset, Limit: 10, Total: 25}).pageButtons()

			require.True(t, ok)
			require.Len(t, row.Components, 3)
			prev, page, next := row.Components[0].(discordgo.Button), row.Components[1].(discordgo.Button), row.Components[2].(discordgo.Button)
			assert.Equal(t, vars.PrevButtonID, prev.CustomID)
			assert.Equal(t, tt.wantPrevOff, prev.Disabled)
			assert.Equal(t, vars.PageJumpButtonID, page.CustomID)
			assert.Equal(t, tt.wantPageText, page.Label)
			assert.Equal(t, vars.NextButtonID, next.CustomID)
			assert.Equal(t, tt.wantNextOff, next.Disabled)
		})
	}
}

func TestPage_PlayersSelect(t *testing.T) {
	t.Run("empty page", func(t *testing.T) {
		_, ok := (&Page{}).playersSelect()

		assert.False(t, ok)
	})

	t.Run("options", func(t *testing.T) {
		entries := Entries{
			{Server: model.Server{ID: 7, Host: "1.2.3.4", Port: 27015}, Info: model.ServerInfo{Online: true, Name: "My server", Players: 5, Bots: 1, MaxPlayers: 16}},
			{Server: model.Server{ID: 8, Host: "1.2.3.4", Port: 27016}, Info: model.ServerInfo{Online: true, MaxPlayers: 16}},
			{Server: model.Server{ID: 9, Host: "1.2.3.4", Port: 27017}},
			{Server: model.Server{ID: 10, Host: "1.2.3.4", Port: 27018}, Info: model.ServerInfo{Online: true, Name: strings.Repeat("N", 300)}},
		}

		row, ok := (&Page{Entries: entries}).playersSelect()

		require.True(t, ok)
		menu := row.Components[0].(discordgo.SelectMenu)
		assert.Equal(t, vars.PlayersSelectID, menu.CustomID)
		require.Len(t, menu.Options, 4)

		assert.Equal(t, "My server", menu.Options[0].Label)
		assert.Equal(t, "7", menu.Options[0].Value)
		assert.Equal(t, "1.2.3.4:27015 · 👥 4/16", menu.Options[0].Description)
		assert.Equal(t, "🟢", menu.Options[0].Emoji.Name)

		assert.Equal(t, "1.2.3.4:27016", menu.Options[1].Label, "no name uses the address")

		assert.Equal(t, "1.2.3.4:27017", menu.Options[2].Label)
		assert.Equal(t, "offline", menu.Options[2].Description)
		assert.Equal(t, "🔴", menu.Options[2].Emoji.Name)

		assert.Equal(t, vars.MaxSelectLabel, utf8.RuneCountInString(menu.Options[3].Label))
	})
}

func TestPage_RenderStatus(t *testing.T) {
	refreshedAt := time.Date(2023, 11, 14, 13, 20, 0, 0, time.UTC)

	t.Run("empty page", func(t *testing.T) {
		p := &Page{Limit: 10, RefreshedAt: refreshedAt}

		c := container(t, p.RenderStatus(""))

		assert.Equal(t, vars.ColorEmpty, *c.AccentColor)
		assert.Equal(t, []string{p.Header(), "-# Updated <t:1699968000:R> · Page 1/1"}, texts(c.Components))
		for _, comp := range c.Components {
			assert.NotEqual(t, discordgo.ActionsRowComponent, comp.Type(), "no menu nor buttons on an empty page")
		}
	})

	t.Run("without connect URL", func(t *testing.T) {
		p := &Page{Entries: newEntries(3), Limit: 10, Total: 3, RefreshedAt: refreshedAt}

		c := container(t, p.RenderStatus(""))

		assert.Equal(t, vars.ColorWarning, *c.AccentColor)
		got := texts(c.Components)
		require.Len(t, got, 3, "header, all the servers in one text, footer")
		assert.Contains(t, got[1], "Server 1")
		assert.Contains(t, got[1], "Server 3")
		for _, comp := range c.Components {
			assert.NotEqual(t, discordgo.SectionComponent, comp.Type())
		}
	})

	t.Run("with connect URL", func(t *testing.T) {
		p := &Page{Entries: newEntries(2), Limit: 10, Total: 2, RefreshedAt: refreshedAt}

		c := container(t, p.RenderStatus("https://example.com/connect?ip="+vars.ConnectAddrPlaceholder))

		var sections []discordgo.Section
		for _, comp := range c.Components {
			if s, ok := comp.(discordgo.Section); ok {
				sections = append(sections, s)
			}
		}
		require.Len(t, sections, 2)

		online := sections[0].Accessory.(discordgo.Button)
		assert.Equal(t, "https://example.com/connect?ip=10.0.0.1%3A27015", online.URL)
		assert.False(t, online.Disabled)

		offline := sections[1].Accessory.(discordgo.Button)
		assert.True(t, offline.Disabled)
	})

	t.Run("pagination buttons", func(t *testing.T) {
		p := &Page{Entries: newEntries(10), Offset: 10, Limit: 10, Total: 25, RefreshedAt: refreshedAt}

		c := container(t, p.RenderStatus(""))

		rows := 0
		for _, comp := range c.Components {
			if comp.Type() == discordgo.ActionsRowComponent {
				rows++
			}
		}
		assert.Equal(t, 2, rows, "players menu and page buttons")
		assert.Contains(t, texts(c.Components), "-# Updated <t:1699968000:R> · Page 2/3")
	})

	t.Run("long servers stay within the Discord limits", func(t *testing.T) {
		for _, connectURL := range []string{"", "https://example.com/?ip=" + vars.ConnectAddrPlaceholder} {
			limit := vars.MaxPageLimit
			if connectURL != "" {
				limit = vars.MaxPageLimitWithConnect
			}
			entries := make(Entries, limit)
			for i := range entries {
				entries[i] = Entry{
					Server: model.Server{ID: uint(i + 1), Host: "10.0.0.1", Port: uint16(27015 + i)},
					Info: model.ServerInfo{
						Online: true, Name: strings.Repeat("N", 300), MaxPlayers: 16,
						Map: strings.Repeat("m", 300), Tags: []string{strings.Repeat("t", 300)},
					},
				}
			}
			p := &Page{Entries: entries, Limit: limit, Total: 100, RefreshedAt: refreshedAt}

			c := container(t, p.RenderStatus(connectURL))

			chars := 0
			for _, text := range texts(c.Components) {
				chars += utf8.RuneCountInString(text)
			}
			assert.LessOrEqual(t, chars, vars.TextCharBudget, "connect URL %q", connectURL)
		}
	})
}

// newEntries returns n entries, the odd ones offline.
func newEntries(n int) Entries {
	entries := make(Entries, n)
	for i := range entries {
		entries[i] = Entry{
			Server: model.Server{ID: uint(i + 1), Host: "10.0.0.1", Port: uint16(27015 + i)},
			Info:   model.ServerInfo{Online: i%2 == 0, Name: fmt.Sprintf("Server %d", i+1), Players: 5, Bots: 1, MaxPlayers: 16},
		}
	}
	return entries
}

// texts returns the content of every TextDisplay, at any depth.
func texts(components []discordgo.MessageComponent) []string {
	var out []string
	for _, c := range components {
		switch c := c.(type) {
		case discordgo.TextDisplay:
			out = append(out, c.Content)
		case discordgo.Container:
			out = append(out, texts(c.Components)...)
		case discordgo.Section:
			out = append(out, texts(c.Components)...)
		}
	}
	return out
}

func container(t *testing.T, components []discordgo.MessageComponent) discordgo.Container {
	t.Helper()
	require.Len(t, components, 1)
	c, ok := components[0].(discordgo.Container)
	require.True(t, ok, "expected a Container, got %T", components[0])
	return c
}
