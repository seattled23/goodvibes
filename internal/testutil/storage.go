package testutil

import (
	"testing"

	"github.com/seattled23/goodvibes/pkg/contracts"
	"github.com/seattled23/goodvibes/pkg/storage"
	"github.com/stretchr/testify/require"
)

// SetupTestStorage creates an in-memory storage instance for testing.
func SetupTestStorage(t *testing.T) *storage.SQLiteStorage {
	contracts.Pre(t != nil, "testing.T cannot be nil")

	store, err := storage.NewSQLiteStorage(":memory:")
	require.NoError(t, err, "failed to create test storage")

	t.Cleanup(func() {
		err := store.Close()
		if err != nil {
			t.Logf("failed to close test storage: %v", err)
		}
	})

	return store
}
