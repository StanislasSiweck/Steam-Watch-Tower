package monitor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"watch_tower/pkg/model"
	"watch_tower/pkg/vars"
	gormrepo "watch_tower/repository/gorm"
	"watch_tower/repository/steam"
)

type Monitor struct {
	servers    gormrepo.ServerRepository
	serverInfo steam.ServerInfoRepository
	timeout    time.Duration
}

func New(servers gormrepo.ServerRepository, serverInfo steam.ServerInfoRepository, timeout time.Duration) *Monitor {
	return &Monitor{
		servers:    servers,
		serverInfo: serverInfo,
		timeout:    timeout,
	}
}

// GuildPage reads from the DB only the limit servers starting at offset and queries only those.
func (m *Monitor) GuildPage(ctx context.Context, guildID string, offset, limit int) (*Page, error) {
	total, err := m.servers.CountByGuild(ctx, guildID)
	if err != nil {
		return nil, fmt.Errorf("count servers: %w", err)
	}

	offset = max(min(offset, total-1), 0)
	offset = offset - offset%limit

	servers, err := m.servers.ListPage(ctx, guildID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("list servers: %w", err)
	}

	return &Page{
		Entries:     m.queryAll(servers),
		Offset:      offset,
		Limit:       limit,
		Total:       total,
		RefreshedAt: time.Now(),
	}, nil
}

// queryAll queries the servers in parallel (at most vars.MaxConcurrentQueries at a time)
func (m *Monitor) queryAll(servers []model.Server) Entries {
	entries := make(Entries, len(servers))
	sem := make(chan struct{}, vars.MaxConcurrentQueries)

	var wg sync.WaitGroup
	for i, server := range servers {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			entries[i] = m.query(server)
		})
	}
	wg.Wait()

	return entries
}

func (m *Monitor) query(server model.Server) Entry {
	info, err := m.serverInfo.GetInfo(server.Host, server.Port)
	if err != nil {
		return Entry{Server: server, Info: model.ServerInfo{Online: false, QueriedAt: time.Now()}}
	}
	return Entry{Server: server, Info: *info}
}
