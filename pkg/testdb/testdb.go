package testdb

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"watch_tower/database"
	"watch_tower/pkg/vars"
)

var db *gorm.DB

// Run connects to the test database, migrates it, runs the tests and exits.
func Run(m *testing.M) {
	conn, err := database.Connect(vars.TestMySQLDSN)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "connect to the test database (run database/testdata/setup_test_db.sql first):", err)
		os.Exit(1)
	}
	if err := database.Migrate(conn); err != nil {
		_ = database.Close(conn)
		_, _ = fmt.Fprintln(os.Stderr, "migrate the test database:", err)
		os.Exit(1)
	}
	db = conn

	code := m.Run()

	_ = database.Close(db)
	os.Exit(code)
}

// NewTx opens a transaction rolled back at the end of the test, so nothing is ever committed.
func NewTx(t *testing.T) *gorm.DB {
	t.Helper()
	require.NotNil(t, db, "testdb.Run must be called from TestMain")

	tx := db.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { tx.Rollback() })
	return tx
}
