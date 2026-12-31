package sqlite

import (
	"testing"
	"time"

	"github.com/ssalvatori/zbot-telegram/repository"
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

func TestSetIgnoreEnabledClearsOnlyDisabledChannel(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := newIgnoreListTestDB(t, &now)
	const disabledID, otherID = -1, -2
	for _, telegramID := range []int64{disabledID, otherID} {
		require.NoError(t, db.AddChannel(telegramID, "group"))
		channel, err := db.GetChannel(telegramID)
		require.NoError(t, err)
		seedIgnoreList(t, db, repository.IgnoreList{
			Username:   "alice",
			ChannelID:  channel.ID,
			ValidUntil: now.Add(testIgnoreDuration).Unix(),
		})
	}

	updated, err := db.SetIgnoreEnabled(disabledID, false)
	require.NoError(t, err)
	assert.True(t, updated)
	channel, err := db.GetChannel(disabledID)
	require.NoError(t, err)
	assert.False(t, channel.IgnoreEnabled)

	updated, err = db.SetIgnoreEnabled(disabledID, true)
	require.NoError(t, err)
	assert.True(t, updated)
	channel, err = db.GetChannel(disabledID)
	require.NoError(t, err)
	assert.True(t, channel.IgnoreEnabled)
	ignored, err := db.CheckIgnore("alice", channel.ID)
	require.NoError(t, err)
	assert.False(t, ignored, "re-enabling must not restore cleared entries")

	other, err := db.GetChannel(otherID)
	require.NoError(t, err)
	ignored, err = db.CheckIgnore("alice", other.ID)
	require.NoError(t, err)
	assert.True(t, ignored, "disabling one channel must not clear entries in another")
}
