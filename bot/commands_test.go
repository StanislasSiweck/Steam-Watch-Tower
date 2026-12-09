package bot

import (
	"context"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"watch_tower/pkg/model"
	"watch_tower/pkg/vars"
	gormrepo "watch_tower/repository/gorm"
)

func TestParseAddress(t *testing.T) {
	tests := []struct {
		name     string
		options  map[string]*discordgo.ApplicationCommandInteractionDataOption
		wantHost string
		wantPort uint16
		wantErr  string
	}{
		{name: "host only", options: optionMap(hostOption("1.2.3.4")), wantHost: "1.2.3.4", wantPort: vars.DefaultPort},
		{name: "host:port", options: optionMap(hostOption("1.2.3.4:27016")), wantHost: "1.2.3.4", wantPort: 27016},
		{name: "port option", options: optionMap(hostOption("1.2.3.4"), portOption(27020)), wantHost: "1.2.3.4", wantPort: 27020},
		{name: "port option wins", options: optionMap(hostOption("1.2.3.4:27016"), portOption(27020)), wantHost: "1.2.3.4", wantPort: 27020},
		{name: "domain", options: optionMap(hostOption("play.example.com:27016")), wantHost: "play.example.com", wantPort: 27016},
		{name: "bracketed IPv6", options: optionMap(hostOption("[::1]:27016")), wantHost: "::1", wantPort: 27016},
		{name: "bare IPv6", options: optionMap(hostOption("::1")), wantHost: "::1", wantPort: vars.DefaultPort},
		{name: "non numeric port", options: optionMap(hostOption("1.2.3.4:abc")), wantErr: "invalid port: `abc`"},
		{name: "port zero", options: optionMap(hostOption("1.2.3.4:0")), wantErr: "invalid port: `0`"},
		{name: "port too big", options: optionMap(hostOption("1.2.3.4:70000")), wantErr: "invalid port: `70000`"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host, port, err := parseAddress(tt.options)

			if tt.wantErr != "" {
				assert.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantHost, host)
			assert.Equal(t, tt.wantPort, port)
		})
	}
}

func TestBot_AddServer(t *testing.T) {
	options := optionMap(hostOption("1.2.3.4:27015"))

	t.Run("added, no status channel yet", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, s *model.Server) error {
				assert.Equal(t, model.Server{GuildID: testGuild, Host: "1.2.3.4", Port: 27015, AddedBy: testUser}, *s)
				s.ID = 1
				return nil
			})
		tb.infoRepo.EXPECT().GetInfo("1.2.3.4", uint16(27015)).Return(&model.ServerInfo{Online: true, Name: "My server"}, nil)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(nil, nil)

		embed := tb.addServer(t.Context(), serverCommand("add"), options)

		assert.Equal(t, "✅ Server added to monitoring.", embed.Description)
		require.Len(t, embed.Fields, 1)
		assert.Equal(t, "🟢 My server", embed.Fields[0].Name)
		require.NotNil(t, embed.Footer, "hint to choose a status channel")
		assert.Contains(t, embed.Footer.Text, "/server channel")
	})

	t.Run("added, offline, status channel already set", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
		tb.infoRepo.EXPECT().GetInfo("1.2.3.4", uint16(27015)).Return(nil, errFake)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(&model.StatusMessage{GuildID: testGuild}, nil)

		embed := tb.addServer(t.Context(), serverCommand("add"), options)

		require.Len(t, embed.Fields, 1)
		assert.Equal(t, "🔴 1.2.3.4:27015", embed.Fields[0].Name)
		assert.Nil(t, embed.Footer)
	})

	t.Run("already monitored", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(gormrepo.ErrServerExists)

		embed := tb.addServer(t.Context(), serverCommand("add"), options)

		assert.Equal(t, "ℹ️ `1.2.3.4:27015` is already monitored.", embed.Description)
	})

	t.Run("save error", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(errFake)

		embed := tb.addServer(t.Context(), serverCommand("add"), options)

		assert.Equal(t, "❌ Failed to save the server.", embed.Description)
	})

	t.Run("invalid address", func(t *testing.T) {
		tb := newTestBot(t)

		embed := tb.addServer(t.Context(), serverCommand("add"), optionMap(hostOption("1.2.3.4:abc")))

		assert.Equal(t, "❌ invalid port: `abc`", embed.Description)
	})

	t.Run("no member", func(t *testing.T) {
		tb := newTestBot(t)
		i := serverCommand("add")
		i.Member = nil

		embed := tb.addServer(t.Context(), i, options)

		assert.Equal(t, "❌ Member not found", embed.Description)
	})
}

func TestBot_RemoveServer(t *testing.T) {
	options := optionMap(hostOption("1.2.3.4"), portOption(27016))

	t.Run("removed", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Delete(gomock.Any(), testGuild, "1.2.3.4", uint16(27016)).Return(true, nil)

		embed := tb.removeServer(t.Context(), serverCommand("remove"), options)

		assert.Equal(t, "✅ `1.2.3.4:27016` removed from monitoring.", embed.Description)
		assert.NotNil(t, embed.Footer)
	})

	t.Run("not monitored", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Delete(gomock.Any(), testGuild, "1.2.3.4", uint16(27016)).Return(false, nil)

		embed := tb.removeServer(t.Context(), serverCommand("remove"), options)

		assert.Equal(t, "ℹ️ `1.2.3.4:27016` is not monitored.", embed.Description)
	})

	t.Run("delete error", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().Delete(gomock.Any(), testGuild, "1.2.3.4", uint16(27016)).Return(false, errFake)

		embed := tb.removeServer(t.Context(), serverCommand("remove"), options)

		assert.Equal(t, "❌ Failed to remove the server.", embed.Description)
	})

	t.Run("invalid address", func(t *testing.T) {
		tb := newTestBot(t)

		embed := tb.removeServer(t.Context(), serverCommand("remove"), optionMap(hostOption("1.2.3.4:0")))

		assert.Equal(t, "❌ invalid port: `0`", embed.Description)
	})
}

func TestBot_HandleServerCommand(t *testing.T) {
	t.Run("defers then edits the reply", func(t *testing.T) {
		tb := newTestBot(t)
		var resp *discordgo.InteractionResponse
		var embed *discordgo.MessageEmbed
		tb.captureRespond(&resp, nil)
		tb.serverRepo.EXPECT().Delete(gomock.Any(), testGuild, "1.2.3.4", uint16(27015)).Return(true, nil)
		tb.captureEdit(&embed)

		tb.handleServerCommand(t.Context(), serverCommand("remove", hostOption("1.2.3.4")))

		assert.Equal(t, discordgo.InteractionResponseDeferredChannelMessageWithSource, resp.Type)
		assert.Equal(t, discordgo.MessageFlagsEphemeral, resp.Data.Flags)
		assert.Equal(t, "✅ `1.2.3.4:27015` removed from monitoring.", embed.Description)
	})

	t.Run("channel subcommand", func(t *testing.T) {
		tb := newTestBot(t)
		var resp *discordgo.InteractionResponse
		var embed *discordgo.MessageEmbed
		tb.captureRespond(&resp, nil)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(nil, nil)
		tb.expectPage(0, 0, 0)
		tb.discordMock.EXPECT().ChannelMessageSendComplex("c9", gomock.Any(), gomock.Any()).Return(&discordgo.Message{ID: "m9"}, nil)
		tb.statusRepo.EXPECT().Upsert(gomock.Any(), gomock.Any()).Return(nil)
		tb.captureEdit(&embed)

		tb.handleServerCommand(t.Context(), serverCommand("channel", channelOption("c9")))

		assert.Equal(t, "✅ The server status is now displayed in <#c9>.", embed.Description)
	})

	t.Run("unknown subcommand", func(t *testing.T) {
		tb := newTestBot(t)
		var resp *discordgo.InteractionResponse
		var embed *discordgo.MessageEmbed
		tb.captureRespond(&resp, nil)
		tb.captureEdit(&embed)

		tb.handleServerCommand(t.Context(), serverCommand("other"))

		assert.Equal(t, "❌ Unknown subcommand.", embed.Description)
	})

	t.Run("deferred response fails", func(t *testing.T) {
		tb := newTestBot(t)
		var resp *discordgo.InteractionResponse
		tb.captureRespond(&resp, errFake)

		// No repository call nor edit expected.
		tb.handleServerCommand(t.Context(), serverCommand("remove", hostOption("1.2.3.4")))
	})

	t.Run("other command", func(t *testing.T) {
		tb := newTestBot(t)
		i := interaction(discordgo.InteractionApplicationCommand, discordgo.ApplicationCommandInteractionData{Name: "other"})

		// Nothing expected.
		tb.handleServerCommand(t.Context(), i)
	})
}
