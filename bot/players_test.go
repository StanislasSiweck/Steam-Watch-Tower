package bot

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"watch_tower/pkg/model"
	"watch_tower/pkg/vars"
)

var testServer = &model.Server{ID: 7, GuildID: testGuild, Host: "1.2.3.4", Port: 27015}

func TestPlayerLines(t *testing.T) {
	t.Run("format", func(t *testing.T) {
		got := playerLines([]model.Player{
			{Name: "Alice", Score: 15, Duration: time.Hour},
			{Name: "", Score: 0, Duration: 45 * time.Second},
		})

		assert.Equal(t, "` 1.` Alice · ⏱️ 1h00 · 15 pts\n` 2.` *(connecting)* · ⏱️ 45 s\n", got)
	})

	t.Run("stops before the embed limit", func(t *testing.T) {
		players := make([]model.Player, 200)
		for i := range players {
			players[i] = model.Player{Name: strings.Repeat("N", 30) + fmt.Sprint(i), Duration: time.Minute}
		}

		got := playerLines(players)

		assert.LessOrEqual(t, utf8.RuneCountInString(got), vars.PlayersListChars)
		assert.Regexp(t, `\*… and \d+ more\*$`, got)
	})
}

func TestBot_PlayersList(t *testing.T) {
	t.Run("sorted by connection time", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Get(gomock.Any(), testGuild, uint(7)).Return(testServer, nil)
		tb.infoRepo.EXPECT().GetPlayers("1.2.3.4", uint16(27015)).Return([]model.Player{
			{Name: "Short", Duration: time.Minute},
			{Name: "Long", Duration: time.Hour},
		}, nil)
		tb.infoRepo.EXPECT().GetInfo("1.2.3.4", uint16(27015)).Return(&model.ServerInfo{Online: true, Name: "My server"}, nil)

		embed := tb.playersList(t.Context(), testGuild, 7)

		assert.Equal(t, "👥 2 player(s) · My server", embed.Title)
		assert.Equal(t, vars.ColorInfo, embed.Color)
		assert.Equal(t, "1.2.3.4:27015", embed.Footer.Text)
		assert.Less(t, strings.Index(embed.Description, "Long"), strings.Index(embed.Description, "Short"))
	})

	t.Run("no name uses the address", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Get(gomock.Any(), testGuild, uint(7)).Return(testServer, nil)
		tb.infoRepo.EXPECT().GetPlayers("1.2.3.4", uint16(27015)).Return([]model.Player{{Name: "Alice"}}, nil)
		tb.infoRepo.EXPECT().GetInfo("1.2.3.4", uint16(27015)).Return(nil, errFake)

		embed := tb.playersList(t.Context(), testGuild, 7)

		assert.Equal(t, "👥 1 player(s) · 1.2.3.4:27015", embed.Title)
	})

	t.Run("no players", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Get(gomock.Any(), testGuild, uint(7)).Return(testServer, nil)
		tb.infoRepo.EXPECT().GetPlayers("1.2.3.4", uint16(27015)).Return([]model.Player{}, nil)
		tb.infoRepo.EXPECT().GetInfo("1.2.3.4", uint16(27015)).Return(&model.ServerInfo{Online: true, Name: "My server"}, nil)

		embed := tb.playersList(t.Context(), testGuild, 7)

		assert.Equal(t, "ℹ️ No players connected on **My server**.", embed.Description)
	})

	t.Run("server not responding", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Get(gomock.Any(), testGuild, uint(7)).Return(testServer, nil)
		tb.infoRepo.EXPECT().GetPlayers("1.2.3.4", uint16(27015)).Return(nil, errFake)

		embed := tb.playersList(t.Context(), testGuild, 7)

		assert.Equal(t, "❌ `1.2.3.4:27015` is not responding.", embed.Description)
	})

	t.Run("server no longer monitored", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Get(gomock.Any(), testGuild, uint(7)).Return(nil, nil)

		embed := tb.playersList(t.Context(), testGuild, 7)

		assert.Equal(t, "ℹ️ This server is no longer monitored.", embed.Description)
	})

	t.Run("read error", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Get(gomock.Any(), testGuild, uint(7)).Return(nil, errFake)

		embed := tb.playersList(t.Context(), testGuild, 7)

		assert.Equal(t, "❌ Failed to read the server.", embed.Description)
	})
}

func TestBot_HandlePlayersSelect(t *testing.T) {
	t.Run("replies with the list", func(t *testing.T) {
		tb := newTestBot(t)
		var resp *discordgo.InteractionResponse
		var embed *discordgo.MessageEmbed
		tb.captureRespond(&resp, nil)
		tb.serverRepo.EXPECT().Get(gomock.Any(), testGuild, uint(7)).Return(nil, nil)
		tb.captureEdit(&embed)

		tb.handlePlayersSelect(t.Context(), click(vars.PlayersSelectID, "7"))

		assert.Equal(t, discordgo.InteractionResponseDeferredChannelMessageWithSource, resp.Type)
		assert.Equal(t, discordgo.MessageFlagsEphemeral, resp.Data.Flags)
		require.NotNil(t, embed)
		assert.Equal(t, "ℹ️ This server is no longer monitored.", embed.Description)
	})

	t.Run("no value", func(t *testing.T) {
		tb := newTestBot(t)

		tb.handlePlayersSelect(t.Context(), click(vars.PlayersSelectID))
	})

	t.Run("invalid value", func(t *testing.T) {
		tb := newTestBot(t)

		tb.handlePlayersSelect(t.Context(), click(vars.PlayersSelectID, "abc"))
	})

	t.Run("acknowledge fails", func(t *testing.T) {
		tb := newTestBot(t)
		var resp *discordgo.InteractionResponse
		tb.captureRespond(&resp, errFake)

		tb.handlePlayersSelect(t.Context(), click(vars.PlayersSelectID, "7"))
	})
}
