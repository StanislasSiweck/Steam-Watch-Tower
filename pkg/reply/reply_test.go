package reply

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"watch_tower/pkg/vars"
)

func TestEmbed(t *testing.T) {
	t.Run("formats the description", func(t *testing.T) {
		embed := Embed(0x123456, "server %s:%d added", "127.0.0.1", 27015)

		assert.Equal(t, "server 127.0.0.1:27015 added", embed.Description)
		assert.Equal(t, 0x123456, embed.Color)
		assert.Nil(t, embed.Footer)
	})

	t.Run("without arguments", func(t *testing.T) {
		embed := Embed(0, "plain text")

		assert.Equal(t, "plain text", embed.Description)
	})
}

func TestSuccess(t *testing.T) {
	t.Run("green with a check mark", func(t *testing.T) {
		embed := Success("added %d servers", 3)

		assert.Equal(t, vars.ColorOK, embed.Color)
		assert.Equal(t, "✅ added 3 servers", embed.Description)
	})
}

func TestFailure(t *testing.T) {
	t.Run("red with a cross", func(t *testing.T) {
		embed := Failure("added %d servers", 3)

		assert.Equal(t, vars.ColorDown, embed.Color)
		assert.Equal(t, "❌ added 3 servers", embed.Description)
	})
}

func TestNotice(t *testing.T) {
	t.Run("blue with an info sign", func(t *testing.T) {
		embed := Notice("added %d servers", 3)

		assert.Equal(t, vars.ColorInfo, embed.Color)
		assert.Equal(t, "ℹ️ added 3 servers", embed.Description)
	})
}

func TestWithHint(t *testing.T) {
	t.Run("sets the footer and returns the same embed", func(t *testing.T) {
		embed := Success("done")

		got := WithHint(embed, "use /list to see them")

		assert.Same(t, embed, got)
		if assert.NotNil(t, got.Footer) {
			assert.Equal(t, "use /list to see them", got.Footer.Text)
		}
	})

	t.Run("replaces an existing footer", func(t *testing.T) {
		embed := WithHint(Notice("nothing changed"), "first")

		WithHint(embed, "second")

		assert.Equal(t, "second", embed.Footer.Text)
	})
}
