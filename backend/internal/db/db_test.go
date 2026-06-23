package db_test

import (
	"path/filepath"
	"testing"

	"github.com/xcvrys/jobd/backend/internal/db"
)

func TestOpenCreatesAllTables(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	tables := []string{"scrapes", "jobs", "ai_queue"}
	for _, table := range tables {
		var name string
		err := conn.QueryRow(
			`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table,
		).Scan(&name)
		if err != nil {
			t.Errorf("table %q not found: %v", table, err)
		}
	}
}
