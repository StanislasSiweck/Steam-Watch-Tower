package gorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"watch_tower/pkg/model"
	"watch_tower/pkg/testdb"
)

func TestStatusMessageRepository_Get(t *testing.T) {
	t.Run("found", func(t *testing.T) {
		repo := NewStatusMessageRepository(testdb.NewTx(t))
		require.NoError(t, repo.Upsert(t.Context(), &model.StatusMessage{GuildID: "g1", ChannelID: "c1", MessageID: "m1", Offset: 10}))

		msg, err := repo.Get(t.Context(), "g1")

		require.NoError(t, err)
		require.NotNil(t, msg)
		assert.Equal(t, "c1", msg.ChannelID)
		assert.Equal(t, "m1", msg.MessageID)
		assert.Equal(t, 10, msg.Offset)
	})

	t.Run("not found", func(t *testing.T) {
		repo := NewStatusMessageRepository(testdb.NewTx(t))

		msg, err := repo.Get(t.Context(), "g1")

		assert.NoError(t, err)
		assert.Nil(t, msg)
	})
}

func TestStatusMessageRepository_Upsert(t *testing.T) {
	t.Run("insert", func(t *testing.T) {
		repo := NewStatusMessageRepository(testdb.NewTx(t))

		err := repo.Upsert(t.Context(), &model.StatusMessage{GuildID: "g1", ChannelID: "c1", MessageID: "m1", Offset: 10})
		require.NoError(t, err)

		msg, err := repo.Get(t.Context(), "g1")
		require.NoError(t, err)
		require.NotNil(t, msg)
		assert.Equal(t, "c1", msg.ChannelID)
		assert.Equal(t, "m1", msg.MessageID)
		assert.Equal(t, 10, msg.Offset)
		assert.False(t, msg.UpdatedAt.IsZero())
	})

	t.Run("update on conflict", func(t *testing.T) {
		repo := NewStatusMessageRepository(testdb.NewTx(t))
		require.NoError(t, repo.Upsert(t.Context(), &model.StatusMessage{GuildID: "g1", ChannelID: "c1", MessageID: "m1", Offset: 10}))

		err := repo.Upsert(t.Context(), &model.StatusMessage{GuildID: "g1", ChannelID: "c2", MessageID: "m2", Offset: 0})
		require.NoError(t, err)

		msg, err := repo.Get(t.Context(), "g1")
		require.NoError(t, err)
		require.NotNil(t, msg)
		assert.Equal(t, "c2", msg.ChannelID)
		assert.Equal(t, "m2", msg.MessageID)
		assert.Equal(t, 0, msg.Offset)

		all, err := repo.ListAll(t.Context())
		require.NoError(t, err)
		assert.Len(t, all, 1)
	})
}

func TestStatusMessageRepository_SetOffset(t *testing.T) {
	t.Run("existing", func(t *testing.T) {
		repo := NewStatusMessageRepository(testdb.NewTx(t))
		require.NoError(t, repo.Upsert(t.Context(), &model.StatusMessage{GuildID: "g1", ChannelID: "c1", MessageID: "m1"}))

		err := repo.SetOffset(t.Context(), "g1", 20)
		require.NoError(t, err)

		msg, err := repo.Get(t.Context(), "g1")
		require.NoError(t, err)
		require.NotNil(t, msg)
		assert.Equal(t, 20, msg.Offset)
		assert.Equal(t, "c1", msg.ChannelID)
		assert.Equal(t, "m1", msg.MessageID)
	})

	t.Run("unknown guild", func(t *testing.T) {
		repo := NewStatusMessageRepository(testdb.NewTx(t))

		err := repo.SetOffset(t.Context(), "g1", 20)
		require.NoError(t, err)

		msg, err := repo.Get(t.Context(), "g1")
		require.NoError(t, err)
		assert.Nil(t, msg)
	})
}

func TestStatusMessageRepository_Delete(t *testing.T) {
	t.Run("existing", func(t *testing.T) {
		repo := NewStatusMessageRepository(testdb.NewTx(t))
		require.NoError(t, repo.Upsert(t.Context(), &model.StatusMessage{GuildID: "g1", ChannelID: "c1", MessageID: "m1"}))
		require.NoError(t, repo.Upsert(t.Context(), &model.StatusMessage{GuildID: "g2", ChannelID: "c2", MessageID: "m2"}))

		err := repo.Delete(t.Context(), "g1")
		require.NoError(t, err)

		msg, err := repo.Get(t.Context(), "g1")
		require.NoError(t, err)
		assert.Nil(t, msg)

		other, err := repo.Get(t.Context(), "g2")
		require.NoError(t, err)
		assert.NotNil(t, other)
	})

	t.Run("unknown guild", func(t *testing.T) {
		repo := NewStatusMessageRepository(testdb.NewTx(t))

		assert.NoError(t, repo.Delete(t.Context(), "g1"))
	})
}

func TestStatusMessageRepository_ListAll(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		repo := NewStatusMessageRepository(testdb.NewTx(t))

		all, err := repo.ListAll(t.Context())

		require.NoError(t, err)
		assert.Empty(t, all)
	})

	t.Run("every guild", func(t *testing.T) {
		repo := NewStatusMessageRepository(testdb.NewTx(t))
		require.NoError(t, repo.Upsert(t.Context(), &model.StatusMessage{GuildID: "g1", ChannelID: "c1", MessageID: "m1"}))
		require.NoError(t, repo.Upsert(t.Context(), &model.StatusMessage{GuildID: "g2", ChannelID: "c2", MessageID: "m2"}))

		all, err := repo.ListAll(t.Context())
		require.NoError(t, err)

		guilds := make([]string, 0, len(all))
		for _, msg := range all {
			guilds = append(guilds, msg.GuildID)
		}
		assert.ElementsMatch(t, []string{"g1", "g2"}, guilds)
	})
}
