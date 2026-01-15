// Package testutil provides testing utilities for goodvibes.
package testutil

import (
	"database/sql"
	"testing"

	"github.com/seattled23/goodvibes/pkg/contracts"
	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

// TestDB represents a test database instance
type TestDB struct {
	DB   *sql.DB
	Path string
	t    *testing.T
}

// SetupTestDB creates an in-memory SQLite database for testing.
func SetupTestDB(t *testing.T) *TestDB {
	contracts.Pre(t != nil, "testing.T cannot be nil")

	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}

	if err := db.Ping(); err != nil {
		t.Fatalf("failed to ping test database: %v", err)
	}

	testDB := &TestDB{
		DB:   db,
		Path: ":memory:",
		t:    t,
	}

	t.Cleanup(func() {
		db.Close()
	})

	return testDB
}
