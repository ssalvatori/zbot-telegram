package sqlite

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDatabaseTrackChannel(t *testing.T) {
	db := NewDatabase(":memory:")
	require.NoError(t, db.Init())
	defer db.Close()

	const chatID int64 = -1001234567890

	// First call inserts the channel.
	require.NoError(t, db.TrackChannel(chatID, "initial-name"))

	ch, err := db.GetChannel(chatID)
	require.NoError(t, err)
	assert.Equal(t, chatID, ch.TelegramID)
	assert.Equal(t, "initial-name", ch.Name)
	assert.True(t, ch.IgnoreEnabled, "new channels default to ignore enabled")

	// Second call updates the existing channel's name without error.
	require.NoError(t, db.TrackChannel(chatID, "renamed-channel"))

	ch, err = db.GetChannel(chatID)
	require.NoError(t, err)
	assert.Equal(t, "renamed-channel", ch.Name)
	assert.True(t, ch.IgnoreEnabled, "tracking preserves the ignore setting")
}
