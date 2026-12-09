package gorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"watch_tower/pkg/model"
	"watch_tower/pkg/testdb"
)

func TestServerRepository_Create(t *testing.T) {
	t.Run("assigns an ID", func(t *testing.T) {
		repo := NewServerRepository(testdb.NewTx(t))

		server := seedServer(t, repo, "g1", "127.0.0.1", 27015)

		assert.NotZero(t, server.ID)
		assert.False(t, server.CreatedAt.IsZero())
	})

	t.Run("duplicate in the same guild", func(t *testing.T) {
		repo := NewServerRepository(testdb.NewTx(t))
		seedServer(t, repo, "g1", "127.0.0.1", 27015)

		err := repo.Create(t.Context(), &model.Server{GuildID: "g1", Host: "127.0.0.1", Port: 27015})

		assert.ErrorIs(t, err, ErrServerExists)
	})

	t.Run("same address in another guild", func(t *testing.T) {
		repo := NewServerRepository(testdb.NewTx(t))
		seedServer(t, repo, "g1", "127.0.0.1", 27015)

		err := repo.Create(t.Context(), &model.Server{GuildID: "g2", Host: "127.0.0.1", Port: 27015})

		assert.NoError(t, err)
	})

	t.Run("same host with another port", func(t *testing.T) {
		repo := NewServerRepository(testdb.NewTx(t))
		seedServer(t, repo, "g1", "127.0.0.1", 27015)

		err := repo.Create(t.Context(), &model.Server{GuildID: "g1", Host: "127.0.0.1", Port: 27016})

		assert.NoError(t, err)
	})
}

func TestServerRepository_Get(t *testing.T) {
	t.Run("found", func(t *testing.T) {
		repo := NewServerRepository(testdb.NewTx(t))
		seeded := seedServer(t, repo, "g1", "example.com", 27015)

		server, err := repo.Get(t.Context(), "g1", seeded.ID)

		require.NoError(t, err)
		require.NotNil(t, server)
		assert.Equal(t, seeded.ID, server.ID)
		assert.Equal(t, "g1", server.GuildID)
		assert.Equal(t, "example.com", server.Host)
		assert.Equal(t, uint16(27015), server.Port)
		assert.Equal(t, "tester", server.AddedBy)
	})

	t.Run("other guild", func(t *testing.T) {
		repo := NewServerRepository(testdb.NewTx(t))
		seeded := seedServer(t, repo, "g1", "example.com", 27015)

		server, err := repo.Get(t.Context(), "g2", seeded.ID)

		assert.NoError(t, err)
		assert.Nil(t, server)
	})

	t.Run("unknown ID", func(t *testing.T) {
		repo := NewServerRepository(testdb.NewTx(t))
		seeded := seedServer(t, repo, "g1", "example.com", 27015)

		server, err := repo.Get(t.Context(), "g1", seeded.ID+1000)

		assert.NoError(t, err)
		assert.Nil(t, server)
	})
}

func TestServerRepository_Delete(t *testing.T) {
	t.Run("existing", func(t *testing.T) {
		repo := NewServerRepository(testdb.NewTx(t))
		seeded := seedServer(t, repo, "g1", "127.0.0.1", 27015)

		deleted, err := repo.Delete(t.Context(), "g1", "127.0.0.1", 27015)

		require.NoError(t, err)
		assert.True(t, deleted)
		server, err := repo.Get(t.Context(), "g1", seeded.ID)
		require.NoError(t, err)
		assert.Nil(t, server)
	})

	t.Run("unknown", func(t *testing.T) {
		repo := NewServerRepository(testdb.NewTx(t))

		deleted, err := repo.Delete(t.Context(), "g1", "127.0.0.1", 27015)

		assert.NoError(t, err)
		assert.False(t, deleted)
	})

	t.Run("keeps other guilds", func(t *testing.T) {
		repo := NewServerRepository(testdb.NewTx(t))
		other := seedServer(t, repo, "g2", "127.0.0.1", 27015)

		deleted, err := repo.Delete(t.Context(), "g1", "127.0.0.1", 27015)

		require.NoError(t, err)
		assert.False(t, deleted)
		server, err := repo.Get(t.Context(), "g2", other.ID)
		require.NoError(t, err)
		assert.NotNil(t, server)
	})
}

func TestServerRepository_CountByGuild(t *testing.T) {
	t.Run("empty guild", func(t *testing.T) {
		repo := NewServerRepository(testdb.NewTx(t))

		n, err := repo.CountByGuild(t.Context(), "g1")

		require.NoError(t, err)
		assert.Zero(t, n)
	})

	t.Run("counts only the guild", func(t *testing.T) {
		repo := NewServerRepository(testdb.NewTx(t))
		seedServer(t, repo, "g1", "127.0.0.1", 27015)
		seedServer(t, repo, "g1", "127.0.0.1", 27016)
		seedServer(t, repo, "g2", "127.0.0.1", 27015)

		n, err := repo.CountByGuild(t.Context(), "g1")
		require.NoError(t, err)
		assert.Equal(t, 2, n)

		n, err = repo.CountByGuild(t.Context(), "g2")
		require.NoError(t, err)
		assert.Equal(t, 1, n)
	})
}

func TestServerRepository_ListPage(t *testing.T) {
	repo := NewServerRepository(testdb.NewTx(t))

	var ids []uint
	for port := uint16(27015); port < 27020; port++ {
		ids = append(ids, seedServer(t, repo, "g1", "127.0.0.1", port).ID)
	}
	seedServer(t, repo, "g2", "127.0.0.1", 27015)

	tests := []struct {
		name    string
		guildID string
		offset  int
		limit   int
		want    []uint
	}{
		{name: "first page", guildID: "g1", offset: 0, limit: 2, want: ids[0:2]},
		{name: "middle page", guildID: "g1", offset: 2, limit: 2, want: ids[2:4]},
		{name: "partial last page", guildID: "g1", offset: 4, limit: 2, want: ids[4:5]},
		{name: "offset past the end", guildID: "g1", offset: 10, limit: 2, want: nil},
		{name: "limit larger than the guild", guildID: "g1", offset: 0, limit: 25, want: ids},
		{name: "unknown guild", guildID: "g3", offset: 0, limit: 25, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			servers, err := repo.ListPage(t.Context(), tt.guildID, tt.offset, tt.limit)
			require.NoError(t, err)

			var got []uint
			for _, s := range servers {
				assert.Equal(t, tt.guildID, s.GuildID)
				got = append(got, s.ID)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
