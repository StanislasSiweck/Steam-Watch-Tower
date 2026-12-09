package steam

import (
	"errors"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/rumblefrog/go-a2s"

	"watch_tower/pkg/model"
	"watch_tower/pkg/vars"
)

//go:generate go tool mockgen -source=server_info.go -destination=../mocks/server_info.go -package=mocks

type ServerInfoRepository interface {
	GetInfo(host string, port uint16) (*model.ServerInfo, error)
	GetPlayers(host string, port uint16) ([]model.Player, error)
}

type serverInfoRepository struct {
	timeout time.Duration
}

func NewServerInfoRepository(timeout time.Duration) ServerInfoRepository {
	return &serverInfoRepository{timeout: timeout}
}

func (r *serverInfoRepository) GetInfo(host string, port uint16) (*model.ServerInfo, error) {
	addr := net.JoinHostPort(host, strconv.Itoa(int(port)))

	client, err := a2s.NewClient(addr, a2s.TimeoutOption(r.timeout))
	if err != nil {
		return nil, err
	}
	defer client.Close()

	start := time.Now()
	res, err := client.QueryInfo()
	if err != nil {
		return nil, err
	}

	latency := time.Since(start)

	var tags []string
	if res.ExtendedServerInfo != nil {
		// Depending on the game, tags are separated by commas or spaces.
		tags = strings.Fields(strings.ReplaceAll(res.ExtendedServerInfo.Keywords, ",", " "))
	}

	return &model.ServerInfo{
		Online:     true,
		Name:       res.Name,
		Map:        res.Map,
		Gamemode:   res.Game,
		Players:    int(res.Players),
		MaxPlayers: int(res.MaxPlayers),
		Bots:       int(res.Bots),
		Password:   res.Visibility,
		VAC:        res.VAC,
		Version:    res.Version,
		Tags:       tags,
		Latency:    latency,
		QueriedAt:  time.Now(),
	}, nil
}

func (r *serverInfoRepository) GetPlayers(host string, port uint16) ([]model.Player, error) {
	addr := net.JoinHostPort(host, strconv.Itoa(int(port)))

	client, err := a2s.NewClient(addr, a2s.TimeoutOption(r.timeout))
	if err != nil {
		return nil, err
	}
	defer client.Close()

	// Some servers (or their anti-DDoS proxy) send a new challenge instead of the list
	// until the IP is validated: go-a2s only handles one, so the query is retried.
	var res *a2s.PlayerInfo
	for range vars.A2SPlayerAttempts {
		res, err = client.QueryPlayer()
		if !errors.Is(err, a2s.ErrBadPlayerReply) {
			break
		}
	}
	if err != nil {
		return nil, err
	}

	players := make([]model.Player, 0, len(res.Players))
	for _, p := range res.Players {
		players = append(players, model.Player{
			Name:     p.Name,
			Score:    int(p.Score),
			Duration: time.Duration(float64(p.Duration) * float64(time.Second)),
		})
	}
	return players, nil
}
