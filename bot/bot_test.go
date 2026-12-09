package bot

import (
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"watch_tower/pkg/vars"
)

func TestBot_Open(t *testing.T) {
	t.Run("connects then registers the commands", func(t *testing.T) {
		tb := newTestBot(t)
		tb.cfg.DiscordGuildID = "g9"
		gomock.InOrder(
			tb.discordMock.EXPECT().Open().Return(nil),
			tb.discordMock.EXPECT().Application("@me").Return(&discordgo.Application{ID: "app1"}, nil),
			tb.discordMock.EXPECT().ApplicationCommandBulkOverwrite("app1", "g9", vars.Commands).Return(vars.Commands, nil),
		)

		assert.NoError(t, tb.Open())
	})

	t.Run("connection error", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().Open().Return(errFake)

		err := tb.Open()

		assert.ErrorIs(t, err, errFake)
		assert.ErrorContains(t, err, "connect")
	})

	t.Run("application error", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().Open().Return(nil)
		tb.discordMock.EXPECT().Application("@me").Return(nil, errFake)

		err := tb.Open()

		assert.ErrorIs(t, err, errFake)
		assert.ErrorContains(t, err, "get application")
	})

	t.Run("registration error", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().Open().Return(nil)
		tb.discordMock.EXPECT().Application("@me").Return(&discordgo.Application{ID: "app1"}, nil)
		tb.discordMock.EXPECT().ApplicationCommandBulkOverwrite("app1", "", vars.Commands).Return(nil, errFake)

		err := tb.Open()

		assert.ErrorIs(t, err, errFake)
		assert.ErrorContains(t, err, "register commands")
	})
}

func TestBot_Close(t *testing.T) {
	t.Run("closes the session", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().Close().Return(nil)

		assert.NoError(t, tb.Close())
	})

	t.Run("close error", func(t *testing.T) {
		tb := newTestBot(t)
		tb.discordMock.EXPECT().Close().Return(errFake)

		assert.ErrorIs(t, tb.Close(), errFake)
	})
}
