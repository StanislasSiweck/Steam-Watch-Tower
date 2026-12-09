package bot

import (
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/assert"
)

func TestNewSession(t *testing.T) {
	t.Run("bot token and guilds intent", func(t *testing.T) {
		session := NewSession("my-token")

		assert.Equal(t, "Bot my-token", session.Token)
		assert.Equal(t, discordgo.IntentsGuilds, session.Identify.Intents)
	})
}
