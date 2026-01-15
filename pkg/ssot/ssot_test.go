package ssot

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	// Create in-memory database
	db, err := New(":memory:")
	require.NoError(t, err, "New should not error with :memory:")
	defer db.Close()

	assert.NotNil(t, db, "SSOT instance should not be nil")
}

func TestPing(t *testing.T) {
	db, err := New(":memory:")
	require.NoError(t, err)
	defer db.Close()

	err = db.Ping()
	assert.NoError(t, err, "Ping should succeed on active database")
}

func TestClose(t *testing.T) {
	db, err := New(":memory:")
	require.NoError(t, err)

	err = db.Close()
	assert.NoError(t, err, "Close should not error")

	// Ping should fail after close
	err = db.Ping()
	assert.Error(t, err, "Ping should fail after database is closed")
}
