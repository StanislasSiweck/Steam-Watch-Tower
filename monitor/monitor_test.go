package monitor

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"watch_tower/pkg/model"
	"watch_tower/pkg/vars"
	"watch_tower/repository/mocks"
)

var errFake = errors.New("fake error")

func TestMonitor_GuildPage(t *testing.T) {
	offsetTests := []struct {
		name       string
		total      int
		offset     int
		wantOffset int
	}{
		{name: "first page", total: 25, offset: 0, wantOffset: 0},
		{name: "aligned on the page start", total: 25, offset: 15, wantOffset: 10},
		{name: "exact page start", total: 25, offset: 10, wantOffset: 10},
		{name: "last partial page", total: 25, offset: 24, wantOffset: 20},
		{name: "past the end goes to the last page", total: 25, offset: 100, wantOffset: 20},
		{name: "exactly one page past the end", total: 20, offset: 20, wantOffset: 10},
		{name: "negative offset", total: 25, offset: -5, wantOffset: 0},
		{name: "no servers", total: 0, offset: 30, wantOffset: 0},
	}
	for _, tt := range offsetTests {
		t.Run("offset "+tt.name, func(t *testing.T) {
			servers, serverInfo := newMocks(t)
			page := newServers("g1", tt.total)[tt.wantOffset:min(tt.wantOffset+10, tt.total)]

			servers.EXPECT().CountByGuild(gomock.Any(), "g1").Return(tt.total, nil)
			servers.EXPECT().ListPage(gomock.Any(), "g1", tt.wantOffset, 10).Return(page, nil)
			serverInfo.EXPECT().GetInfo(gomock.Any(), gomock.Any()).Return(&model.ServerInfo{Online: true}, nil).Times(len(page))

			got, err := New(servers, serverInfo, time.Second).GuildPage(t.Context(), "g1", tt.offset, 10)

			require.NoError(t, err)
			assert.Equal(t, tt.wantOffset, got.Offset)
			assert.Equal(t, 10, got.Limit)
			assert.Equal(t, tt.total, got.Total)
			assert.Len(t, got.Entries, len(page))
		})
	}

	t.Run("entries", func(t *testing.T) {
		servers, serverInfo := newMocks(t)
		list := newServers("g1", 3)

		servers.EXPECT().CountByGuild(gomock.Any(), "g1").Return(3, nil)
		servers.EXPECT().ListPage(gomock.Any(), "g1", 0, 10).Return(list, nil)
		serverInfo.EXPECT().GetInfo("10.0.0.1", uint16(27015)).Return(&model.ServerInfo{Online: true, Name: "First"}, nil)
		serverInfo.EXPECT().GetInfo("10.0.0.1", uint16(27016)).Return(nil, errFake)
		serverInfo.EXPECT().GetInfo("10.0.0.1", uint16(27017)).Return(&model.ServerInfo{Online: true, Name: "Third"}, nil)

		before := time.Now()
		page, err := New(servers, serverInfo, time.Second).GuildPage(t.Context(), "g1", 0, 10)

		require.NoError(t, err)
		require.Len(t, page.Entries, 3)
		assert.False(t, page.RefreshedAt.Before(before))

		// Entries keep the order of the DB, whatever the order the queries end in.
		for i, e := range page.Entries {
			assert.Equal(t, list[i], e.Server)
		}
		assert.Equal(t, model.ServerInfo{Online: true, Name: "First"}, page.Entries[0].Info)
		assert.Equal(t, "Third", page.Entries[2].Info.Name)

		// A query error makes the server offline.
		offline := page.Entries[1].Info
		assert.False(t, offline.Online)
		assert.Empty(t, offline.Name)
		assert.False(t, offline.QueriedAt.Before(before))
	})

	t.Run("count error", func(t *testing.T) {
		servers, serverInfo := newMocks(t)
		servers.EXPECT().CountByGuild(gomock.Any(), "g1").Return(0, errFake)

		page, err := New(servers, serverInfo, time.Second).GuildPage(t.Context(), "g1", 0, 10)

		assert.ErrorIs(t, err, errFake)
		assert.ErrorContains(t, err, "count servers")
		assert.Nil(t, page)
	})

	t.Run("list error", func(t *testing.T) {
		servers, serverInfo := newMocks(t)
		servers.EXPECT().CountByGuild(gomock.Any(), "g1").Return(3, nil)
		servers.EXPECT().ListPage(gomock.Any(), "g1", 0, 10).Return(nil, errFake)

		page, err := New(servers, serverInfo, time.Second).GuildPage(t.Context(), "g1", 0, 10)

		assert.ErrorIs(t, err, errFake)
		assert.ErrorContains(t, err, "list servers")
		assert.Nil(t, page)
	})

	t.Run("bounded parallel queries", func(t *testing.T) {
		const total = vars.MaxConcurrentQueries * 2
		servers, serverInfo := newMocks(t)

		var (
			mu                    sync.Mutex
			inFlight, maxInFlight int
		)
		servers.EXPECT().CountByGuild(gomock.Any(), "g1").Return(total, nil)
		servers.EXPECT().ListPage(gomock.Any(), "g1", 0, total).Return(newServers("g1", total), nil)
		serverInfo.EXPECT().GetInfo(gomock.Any(), gomock.Any()).Times(total).
			DoAndReturn(func(_ string, port uint16) (*model.ServerInfo, error) {
				mu.Lock()
				inFlight++
				maxInFlight = max(maxInFlight, inFlight)
				mu.Unlock()

				time.Sleep(20 * time.Millisecond)

				mu.Lock()
				inFlight--
				mu.Unlock()
				return &model.ServerInfo{Online: true, Name: fmt.Sprint(port)}, nil
			})

		page, err := New(servers, serverInfo, time.Second).GuildPage(t.Context(), "g1", 0, total)

		require.NoError(t, err)
		require.Len(t, page.Entries, total)
		for _, e := range page.Entries {
			assert.Equal(t, fmt.Sprint(e.Server.Port), e.Info.Name)
		}
		assert.Greater(t, maxInFlight, 1, "queries should run in parallel")
		assert.LessOrEqual(t, maxInFlight, vars.MaxConcurrentQueries)
	})
}

// newServers returns n servers of guildID, on ports 27015, 27016…
func newServers(guildID string, n int) []model.Server {
	servers := make([]model.Server, n)
	for i := range servers {
		servers[i] = model.Server{ID: uint(i + 1), GuildID: guildID, Host: "10.0.0.1", Port: uint16(27015 + i)}
	}
	return servers
}

func newMocks(t *testing.T) (*mocks.MockServerRepository, *mocks.MockServerInfoRepository) {
	ctrl := gomock.NewController(t)
	return mocks.NewMockServerRepository(ctrl), mocks.NewMockServerInfoRepository(ctrl)
}
