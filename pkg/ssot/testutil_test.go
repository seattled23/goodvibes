package ssot

import (
	"testing"

	"github.com/seattled23/goodvibes/pkg/contracts"
	"github.com/stretchr/testify/require"
)

// setupTestDB creates an in-memory SSOT instance for testing.
func setupTestDB(t *testing.T) *SSOT {
	contracts.Pre(t != nil, "testing.T cannot be nil")

	db, err := New(":memory:")
	require.NoError(t, err, "failed to create test database")

	t.Cleanup(func() {
		err := db.Close()
		if err != nil {
			t.Logf("failed to close test database: %v", err)
		}
	})

	return db
}
