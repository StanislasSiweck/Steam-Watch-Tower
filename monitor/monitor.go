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

//go:generate go tool mockgen -source=monitor.go -destination=mocks/monitor.go -package=mocks

type Monitor interface {
	GuildPage(ctx context.Context, guildID string, offset, limit int) (*Page, error)
}

type monitor struct {
	servers    gormrepo.ServerRepository
	serverInfo steam.ServerInfoRepository
	timeout    time.Duration
}

func New(servers gormrepo.ServerRepository, serverInfo steam.ServerInfoRepository, timeout time.Duration) Monitor {
	return &monitor{
		servers:    servers,
		serverInfo: serverInfo,
		timeout:    timeout,
	}
}

func (m *monitor) GuildPage(ctx context.Context, guildID string, offset, limit int) (*Page, error) {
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
func (m *monitor) queryAll(servers []model.Server) Entries {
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

func (m *monitor) query(server model.Server) Entry {
	info, err := m.serverInfo.GetInfo(server.Host, server.Port)
	if err != nil {
		return Entry{Server: server, Info: model.ServerInfo{Online: false, QueriedAt: time.Now()}}
	}
	return Entry{Server: server, Info: *info}
}
