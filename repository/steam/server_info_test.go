package steam

import (
	"errors"
	"net"
	"testing"
	"time"

	"github.com/rumblefrog/go-a2s"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"watch_tower/pkg/model"
	"watch_tower/pkg/vars"
)

func TestServerInfoRepository_GetInfo(t *testing.T) {
	repo := NewServerInfoRepository(time.Second)

	t.Run("maps the A2S reply", func(t *testing.T) {
		server := startFakeServer(t, infoPacket{
			name: "My server", mapName: "gm_construct", game: "Sandbox", version: "2023.06.28",
			players: 12, maxPlayers: 32, bots: 2, password: true, vac: true,
		}.build())
		host, port := server.addr()

		info, err := repo.GetInfo(host, port)

		require.NoError(t, err)
		assert.True(t, info.Online)
		assert.Equal(t, "My server", info.Name)
		assert.Equal(t, "gm_construct", info.Map)
		assert.Equal(t, "Sandbox", info.Gamemode)
		assert.Equal(t, 12, info.Players)
		assert.Equal(t, 32, info.MaxPlayers)
		assert.Equal(t, 2, info.Bots)
		assert.True(t, info.Password)
		assert.True(t, info.VAC)
		assert.Equal(t, "2023.06.28", info.Version)
		assert.Nil(t, info.Tags)
		assert.GreaterOrEqual(t, info.Latency, time.Duration(0)) // a local reply can be under the clock resolution
		assert.False(t, info.QueriedAt.IsZero())
	})

	tagTests := []struct {
		name     string
		keywords string
		want     []string
	}{
		{name: "comma separated", keywords: "a,b,c", want: []string{"a", "b", "c"}},
		{name: "space separated", keywords: "a b c", want: []string{"a", "b", "c"}},
		{name: "mixed separators", keywords: " a, b,,c  d ", want: []string{"a", "b", "c", "d"}},
		{name: "empty keywords", keywords: "", want: []string{}},
	}
	for _, tt := range tagTests {
		t.Run("tags "+tt.name, func(t *testing.T) {
			server := startFakeServer(t, infoPacket{keywords: &tt.keywords}.build())
			host, port := server.addr()

			info, err := repo.GetInfo(host, port)

			require.NoError(t, err)
			assert.Equal(t, tt.want, info.Tags)
		})
	}

	t.Run("server not answering", func(t *testing.T) {
		server := startFakeServer(t, nil)
		host, port := server.addr()

		info, err := NewServerInfoRepository(200*time.Millisecond).GetInfo(host, port)

		var netErr net.Error
		assert.True(t, errors.As(err, &netErr) && netErr.Timeout(), "expected a timeout, got %v", err)
		assert.Nil(t, info)
	})
}

func TestServerInfoRepository_GetPlayers(t *testing.T) {
	repo := NewServerInfoRepository(time.Second)

	t.Run("maps the A2S reply", func(t *testing.T) {
		server := startFakeServer(t, nil, playersReply(
			playerPacket{name: "Alice", score: 15, duration: 90.5},
			playerPacket{name: "Bob", score: -3, duration: 3600},
		))
		host, port := server.addr()

		players, err := repo.GetPlayers(host, port)

		require.NoError(t, err)
		assert.Equal(t, []model.Player{
			{Name: "Alice", Score: 15, Duration: 90*time.Second + 500*time.Millisecond},
			{Name: "Bob", Score: -3, Duration: time.Hour},
		}, players)
		assert.EqualValues(t, 1, server.playerRequests.Load())
	})

	t.Run("no players", func(t *testing.T) {
		server := startFakeServer(t, nil, playersReply())
		host, port := server.addr()

		players, err := repo.GetPlayers(host, port)

		require.NoError(t, err)
		assert.NotNil(t, players)
		assert.Empty(t, players)
	})

	t.Run("answers through a challenge", func(t *testing.T) {
		server := startFakeServer(t, nil, challengeReply(), playersReply(playerPacket{name: "Alice"}))
		host, port := server.addr()

		players, err := repo.GetPlayers(host, port)

		require.NoError(t, err)
		assert.Len(t, players, 1)
		assert.EqualValues(t, 2, server.playerRequests.Load())
	})

	t.Run("retries after a second challenge", func(t *testing.T) {
		// 1st attempt: challenge, then a new challenge instead of the list (ErrBadPlayerReply).
		// 2nd attempt: the list.
		server := startFakeServer(t, nil, challengeReply(), challengeReply(), playersReply(playerPacket{name: "Alice"}))
		host, port := server.addr()

		players, err := repo.GetPlayers(host, port)

		require.NoError(t, err)
		assert.Len(t, players, 1)
		assert.EqualValues(t, 3, server.playerRequests.Load())
	})

	t.Run("gives up after the max attempts", func(t *testing.T) {
		server := startFakeServer(t, nil, challengeReply())
		host, port := server.addr()

		players, err := repo.GetPlayers(host, port)

		assert.ErrorIs(t, err, a2s.ErrBadPlayerReply)
		assert.Nil(t, players)
		// Each attempt sends the challenge request, then the request with the challenge.
		assert.EqualValues(t, 2*vars.A2SPlayerAttempts, server.playerRequests.Load())
	})

	t.Run("no retry on a timeout", func(t *testing.T) {
		server := startFakeServer(t, nil)
		host, port := server.addr()

		players, err := NewServerInfoRepository(200*time.Millisecond).GetPlayers(host, port)

		var netErr net.Error
		assert.True(t, errors.As(err, &netErr) && netErr.Timeout(), "expected a timeout, got %v", err)
		assert.Nil(t, players)
		assert.EqualValues(t, 1, server.playerRequests.Load())
	})
}
