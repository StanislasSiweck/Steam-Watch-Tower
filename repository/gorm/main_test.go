package gorm

import (
	"testing"

	"github.com/stretchr/testify/require"

	"watch_tower/pkg/model"
	"watch_tower/pkg/testdb"
)

func TestMain(m *testing.M) {
	testdb.Run(m)
}

func seedServer(t *testing.T, repo ServerRepository, guildID, host string, port uint16) *model.Server {
	t.Helper()
	server := &model.Server{GuildID: guildID, Host: host, Port: port, AddedBy: "tester"}
	require.NoError(t, repo.Create(t.Context(), server))
	return server
}
