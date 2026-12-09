package bot

import (
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"watch_tower/pkg/model"
	"watch_tower/pkg/vars"
)

var testStatus = &model.StatusMessage{GuildID: testGuild, ChannelID: testChannel, MessageID: testMessage, Offset: 10}

func TestPageTarget_Offset(t *testing.T) {
	tests := []struct {
		name    string
		target  pageTarget
		current int
		want    int
	}{
		{name: "previous", target: pageTarget{relative: true, pages: -1}, current: 20, want: 10},
		{name: "next", target: pageTarget{relative: true, pages: 1}, current: 20, want: 30},
		{name: "previous on the first page", target: pageTarget{relative: true, pages: -1}, current: 0, want: -10},
		{name: "page 1", target: pageTarget{pages: 1}, current: 20, want: 0},
		{name: "page 3", target: pageTarget{pages: 3}, current: 0, want: 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.target.offset(tt.current, 10))
		})
	}
}

func TestModalValue(t *testing.T) {
	data := modalSubmit(vars.PageJumpModalID, "3").ModalSubmitData()

	t.Run("found", func(t *testing.T) {
		assert.Equal(t, "3", modalValue(data, vars.PageJumpInputID))
	})

	t.Run("unknown field", func(t *testing.T) {
		assert.Empty(t, modalValue(data, "other"))
	})

	t.Run("component outside a row", func(t *testing.T) {
		assert.Empty(t, modalValue(discordgo.ModalSubmitInteractionData{
			Components: []discordgo.MessageComponent{&discordgo.TextDisplay{Content: "not a row"}},
		}, vars.PageJumpInputID))
	})
}

func TestBot_UpdateStatusMessage(t *testing.T) {
	t.Run("edits the message", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(testStatus, nil)
		tb.expectPage(10, 10, 25)
		tb.discordMock.EXPECT().ChannelMessageEditComplex(gomock.Any(), gomock.Any()).
			DoAndReturn(func(edit *discordgo.MessageEdit, _ ...discordgo.RequestOption) (*discordgo.Message, error) {
				assert.Equal(t, testChannel, edit.Channel)
				assert.Equal(t, testMessage, edit.ID)
				assert.Equal(t, discordgo.MessageFlagsIsComponentsV2, edit.Flags)
				require.NotNil(t, edit.Components)
				assert.NotEmpty(t, *edit.Components)
				return &discordgo.Message{}, nil
			})

		tb.updateStatusMessage(t.Context(), testGuild)
	})

	t.Run("no status message", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(nil, nil)

		tb.updateStatusMessage(t.Context(), testGuild)
	})

	t.Run("read error", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(nil, errFake)

		tb.updateStatusMessage(t.Context(), testGuild)
	})

	t.Run("render error", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(testStatus, nil)
		tb.monitorMock.EXPECT().GuildPage(gomock.Any(), testGuild, 10, 10).Return(nil, errFake)

		tb.updateStatusMessage(t.Context(), testGuild)
	})

	t.Run("message deleted: publishes a new one", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(testStatus, nil)
		tb.expectPage(10, 10, 25)
		tb.discordMock.EXPECT().ChannelMessageEditComplex(gomock.Any(), gomock.Any()).Return(nil, restError(discordgo.ErrCodeUnknownMessage))
		tb.expectPage(10, 10, 25)
		tb.discordMock.EXPECT().ChannelMessageSendComplex(testChannel, gomock.Any(), gomock.Any()).Return(&discordgo.Message{ID: "m2"}, nil)
		tb.statusRepo.EXPECT().Upsert(gomock.Any(), &model.StatusMessage{GuildID: testGuild, ChannelID: testChannel, MessageID: "m2", Offset: 10}).Return(nil)

		tb.updateStatusMessage(t.Context(), testGuild)
	})

	t.Run("channel deleted: forgets the message", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(testStatus, nil)
		tb.expectPage(10, 10, 25)
		tb.discordMock.EXPECT().ChannelMessageEditComplex(gomock.Any(), gomock.Any()).Return(nil, restError(discordgo.ErrCodeUnknownChannel))
		tb.statusRepo.EXPECT().Delete(gomock.Any(), testGuild).Return(nil)

		tb.updateStatusMessage(t.Context(), testGuild)
	})

	t.Run("legacy embed message: replaced", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(testStatus, nil)
		tb.expectPage(10, 10, 25)
		tb.discordMock.EXPECT().ChannelMessageEditComplex(gomock.Any(), gomock.Any()).Return(nil, errFake)
		tb.discordMock.EXPECT().ChannelMessage(testChannel, testMessage, gomock.Any()).Return(&discordgo.Message{ID: testMessage}, nil)
		tb.expectPage(10, 10, 25)
		tb.discordMock.EXPECT().ChannelMessageSendComplex(testChannel, gomock.Any(), gomock.Any()).Return(&discordgo.Message{ID: "m2"}, nil)
		tb.statusRepo.EXPECT().Upsert(gomock.Any(), gomock.Any()).Return(nil)
		tb.discordMock.EXPECT().ChannelMessageDelete(testChannel, testMessage, gomock.Any()).Return(nil)

		tb.updateStatusMessage(t.Context(), testGuild)
	})

	t.Run("other edit error: nothing else", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(testStatus, nil)
		tb.expectPage(10, 10, 25)
		tb.discordMock.EXPECT().ChannelMessageEditComplex(gomock.Any(), gomock.Any()).Return(nil, errFake)
		tb.discordMock.EXPECT().ChannelMessage(testChannel, testMessage, gomock.Any()).
			Return(&discordgo.Message{ID: testMessage, Flags: discordgo.MessageFlagsIsComponentsV2}, nil)

		tb.updateStatusMessage(t.Context(), testGuild)
	})
}

func TestBot_SetStatusChannel(t *testing.T) {
	t.Run("replaces the previous message", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(testStatus, nil)
		tb.expectPage(0, 0, 3)
		tb.discordMock.EXPECT().ChannelMessageSendComplex("c2", gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ string, data *discordgo.MessageSend, _ ...discordgo.RequestOption) (*discordgo.Message, error) {
				assert.Equal(t, discordgo.MessageFlagsIsComponentsV2, data.Flags)
				assert.NotEmpty(t, data.Components)
				return &discordgo.Message{ID: "m2"}, nil
			})
		tb.statusRepo.EXPECT().Upsert(gomock.Any(), &model.StatusMessage{GuildID: testGuild, ChannelID: "c2", MessageID: "m2", Offset: 0}).Return(nil)
		tb.discordMock.EXPECT().ChannelMessageDelete(testChannel, testMessage, gomock.Any()).Return(nil)

		embed := tb.setStatusChannel(t.Context(), serverCommand("channel"), "c2")

		assert.Equal(t, "✅ The server status is now displayed in <#c2>.", embed.Description)
	})

	t.Run("first channel", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(nil, nil)
		tb.expectPage(0, 0, 3)
		tb.discordMock.EXPECT().ChannelMessageSendComplex("c2", gomock.Any(), gomock.Any()).Return(&discordgo.Message{ID: "m2"}, nil)
		tb.statusRepo.EXPECT().Upsert(gomock.Any(), gomock.Any()).Return(nil)

		embed := tb.setStatusChannel(t.Context(), serverCommand("channel"), "c2")

		assert.Equal(t, "✅ The server status is now displayed in <#c2>.", embed.Description)
	})

	t.Run("missing permissions", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(nil, nil)
		tb.expectPage(0, 0, 3)
		tb.discordMock.EXPECT().ChannelMessageSendComplex("c2", gomock.Any(), gomock.Any()).Return(nil, restError(discordgo.ErrCodeMissingPermissions))

		embed := tb.setStatusChannel(t.Context(), serverCommand("channel"), "c2")

		assert.Equal(t, "❌ Cannot post in <#c2>.", embed.Description)
		require.NotNil(t, embed.Footer)
		assert.Contains(t, embed.Footer.Text, "permissions")
	})

	t.Run("render error", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(nil, nil)
		tb.monitorMock.EXPECT().GuildPage(gomock.Any(), testGuild, 0, 10).Return(nil, errFake)

		embed := tb.setStatusChannel(t.Context(), serverCommand("channel"), "c2")

		assert.Equal(t, "❌ Failed to prepare the status.", embed.Description)
	})

	t.Run("read error", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(nil, errFake)

		embed := tb.setStatusChannel(t.Context(), serverCommand("channel"), "c2")

		assert.Equal(t, "❌ Failed to read the configuration.", embed.Description)
	})
}

func TestBot_HandlePageButton(t *testing.T) {
	tests := []struct {
		name      string
		customID  string
		requested int
	}{
		{name: "previous", customID: vars.PrevButtonID, requested: 0},
		{name: "next", customID: vars.NextButtonID, requested: 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tb := newTestBot(t)
			var resp *discordgo.InteractionResponse
			tb.captureRespond(&resp, nil)
			tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(testStatus, nil)
			tb.expectPage(tt.requested, tt.requested, 25)
			tb.discordMock.EXPECT().ChannelMessageEditComplex(gomock.Any(), gomock.Any()).Return(&discordgo.Message{}, nil)
			tb.statusRepo.EXPECT().SetOffset(gomock.Any(), testGuild, tt.requested).Return(nil)

			tb.handlePageButton(t.Context(), click(tt.customID))

			assert.Equal(t, discordgo.InteractionResponseDeferredMessageUpdate, resp.Type)
		})
	}

	t.Run("page jump opens the modal", func(t *testing.T) {
		tb := newTestBot(t)
		var resp *discordgo.InteractionResponse
		tb.serverRepo.EXPECT().CountByGuild(gomock.Any(), testGuild).Return(25, nil)
		tb.captureRespond(&resp, nil)

		tb.handlePageButton(t.Context(), click(vars.PageJumpButtonID))

		assert.Equal(t, discordgo.InteractionResponseModal, resp.Type)
		assert.Equal(t, vars.PageJumpModalID, resp.Data.CustomID)
		input := resp.Data.Components[0].(discordgo.ActionsRow).Components[0].(discordgo.TextInput)
		assert.Equal(t, vars.PageJumpInputID, input.CustomID)
		assert.Equal(t, "Page number (1 to 3)", input.Label)
	})

	t.Run("page jump without the count", func(t *testing.T) {
		tb := newTestBot(t)
		var resp *discordgo.InteractionResponse
		tb.serverRepo.EXPECT().CountByGuild(gomock.Any(), testGuild).Return(0, errFake)
		tb.captureRespond(&resp, nil)

		tb.handlePageButton(t.Context(), click(vars.PageJumpButtonID))

		input := resp.Data.Components[0].(discordgo.ActionsRow).Components[0].(discordgo.TextInput)
		assert.Equal(t, "Page number", input.Label)
	})
}

func TestBot_ChangePage(t *testing.T) {
	next := pageTarget{relative: true, pages: 1}

	t.Run("saves the clamped offset", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().InteractionRespond(gomock.Any(), gomock.Any()).Return(nil)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(testStatus, nil)
		tb.expectPage(20, 10, 15) // the monitor brings the offset back to the last page
		tb.discordMock.EXPECT().ChannelMessageEditComplex(gomock.Any(), gomock.Any()).Return(&discordgo.Message{}, nil)
		tb.statusRepo.EXPECT().SetOffset(gomock.Any(), testGuild, 10).Return(nil)

		tb.changePage(t.Context(), click(vars.NextButtonID), next)
	})

	t.Run("click on an old message", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().InteractionRespond(gomock.Any(), gomock.Any()).Return(nil)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(&model.StatusMessage{GuildID: testGuild, MessageID: "other"}, nil)

		tb.changePage(t.Context(), click(vars.NextButtonID), next)
	})

	t.Run("no status message", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().InteractionRespond(gomock.Any(), gomock.Any()).Return(nil)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(nil, nil)

		tb.changePage(t.Context(), click(vars.NextButtonID), next)
	})

	t.Run("edit error: offset not saved", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().InteractionRespond(gomock.Any(), gomock.Any()).Return(nil)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(testStatus, nil)
		tb.expectPage(20, 20, 25)
		tb.discordMock.EXPECT().ChannelMessageEditComplex(gomock.Any(), gomock.Any()).Return(nil, errFake)

		tb.changePage(t.Context(), click(vars.NextButtonID), next)
	})

	t.Run("acknowledge fails", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().InteractionRespond(gomock.Any(), gomock.Any()).Return(errFake)

		tb.changePage(t.Context(), click(vars.NextButtonID), next)
	})
}

func TestBot_HandlePageJumpModal(t *testing.T) {
	t.Run("goes to the page", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().InteractionRespond(gomock.Any(), gomock.Any()).Return(nil)
		tb.statusRepo.EXPECT().Get(gomock.Any(), testGuild).Return(testStatus, nil)
		tb.expectPage(20, 20, 25)
		tb.discordMock.EXPECT().ChannelMessageEditComplex(gomock.Any(), gomock.Any()).Return(&discordgo.Message{}, nil)
		tb.statusRepo.EXPECT().SetOffset(gomock.Any(), testGuild, 20).Return(nil)

		tb.handlePageJumpModal(t.Context(), modalSubmit(vars.PageJumpModalID, " 3 "))
	})

	for _, value := range []string{"abc", "0", "-2", ""} {
		t.Run("invalid page "+value, func(t *testing.T) {
			tb := newTestBot(t)
			var resp *discordgo.InteractionResponse
			tb.captureRespond(&resp, nil)

			tb.handlePageJumpModal(t.Context(), modalSubmit(vars.PageJumpModalID, value))

			assert.Equal(t, discordgo.InteractionResponseChannelMessageWithSource, resp.Type)
			assert.Equal(t, discordgo.MessageFlagsEphemeral, resp.Data.Flags)
			assert.Contains(t, resp.Data.Embeds[0].Description, "Invalid page number")
		})
	}

	t.Run("other modal", func(t *testing.T) {
		tb := newTestBot(t)

		tb.handlePageJumpModal(t.Context(), modalSubmit("other", "3"))
	})
}

func TestBot_Refresh(t *testing.T) {
	t.Run("updates every guild", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().ListAll(gomock.Any()).Return([]model.StatusMessage{{GuildID: "g1"}, {GuildID: "g2"}, {GuildID: "g3"}}, nil)
		for _, guild := range []string{"g1", "g2", "g3"} {
			tb.statusRepo.EXPECT().Get(gomock.Any(), guild).Return(nil, nil)
		}

		tb.Refresh(t.Context())
	})

	t.Run("list error", func(t *testing.T) {
		tb := newTestBot(t)
		tb.statusRepo.EXPECT().ListAll(gomock.Any()).Return(nil, errFake)

		tb.Refresh(t.Context())
	})
}

func TestBot_OnInteraction(t *testing.T) {
	t.Run("outside a guild", func(t *testing.T) {
		tb := newTestBot(t)
		i := serverCommand("remove", hostOption("1.2.3.4"))
		i.GuildID = ""

		tb.onInteraction(nil, i)
	})

	t.Run("players menu", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().InteractionRespond(gomock.Any(), gomock.Any()).Return(errFake)

		tb.onInteraction(nil, click(vars.PlayersSelectID, "7"))
	})

	t.Run("page button", func(t *testing.T) {
		tb := newTestBot(t)
		tb.serverRepo.EXPECT().CountByGuild(gomock.Any(), testGuild).Return(0, nil)
		tb.discordMock.EXPECT().InteractionRespond(gomock.Any(), gomock.Any()).Return(nil)

		tb.onInteraction(nil, click(vars.PageJumpButtonID))
	})

	t.Run("modal", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().InteractionRespond(gomock.Any(), gomock.Any()).Return(nil)

		tb.onInteraction(nil, modalSubmit(vars.PageJumpModalID, "abc"))
	})

	t.Run("command", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().InteractionRespond(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ *discordgo.Interaction, _ *discordgo.InteractionResponse, _ ...discordgo.RequestOption) error {
				return errFake
			})

		tb.onInteraction(nil, serverCommand("remove", hostOption("1.2.3.4")))
	})
}
