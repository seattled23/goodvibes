package ssot

import (
	"context"

	"github.com/seattled23/goodvibes/pkg/storage"
)

// SSOT provides the Single Source of Truth interface.
// It wraps the underlying storage implementation.
type SSOT struct {
	storage *storage.SQLiteStorage
}

// New creates a new SSOT instance backed by SQLite.
//
// If dbPath is ":memory:", an in-memory database is created.
func New(dbPath string) (*SSOT, error) {
	// Create storage backend
	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		return nil, err
	}

	ssot := &SSOT{
		storage: store,
	}

	return ssot, nil
}

// Close closes the database connection.
func (s *SSOT) Close() error {
	return s.storage.Close()
}

// Ping verifies database connectivity.
func (s *SSOT) Ping() error {
	return s.storage.Ping(context.Background())
}

// Storage returns the underlying storage interface.
// This allows access to all entity methods (artifacts, tasks, etc.).
func (s *SSOT) Storage() *storage.SQLiteStorage {
	return s.storage
}
