package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"watch_tower/pkg/model"
	"watch_tower/pkg/vars"
)

func TestConnect(t *testing.T) {
	t.Run("unreachable", func(t *testing.T) {
		db, err := Connect("user:password@tcp(127.0.0.1:1)/watch_tower")

		assert.Error(t, err)
		assert.Nil(t, db)
	})

	t.Run("test database", func(t *testing.T) {
		db, err := Connect(vars.TestMySQLDSN)

		require.NoError(t, err)
		assert.NoError(t, Close(db))
	})
}

func TestMigrate(t *testing.T) {
	t.Run("creates the tables", func(t *testing.T) {
		db, err := Connect(vars.TestMySQLDSN)
		require.NoError(t, err)
		t.Cleanup(func() { _ = Close(db) })

		require.NoError(t, Migrate(db))

		assert.True(t, db.Migrator().HasTable(&model.Server{}))
		assert.True(t, db.Migrator().HasTable(&model.StatusMessage{}))
		assert.True(t, db.Migrator().HasIndex(&model.Server{}, "idx_guild_host_port"))
	})
}
