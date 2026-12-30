package sqlite

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormsqlite "gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestSetIgnoreEnabledClearsChannelEntries(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := newIgnoreListTestDB(t, &now)
	require.NoError(t, db.AddChannel(-1, "one"))
	require.NoError(t, db.AddChannel(-2, "two"))

	first, err := db.GetChannel(-1)
	require.NoError(t, err)
	require.True(t, first.IgnoreEnabled)
	second, err := db.GetChannel(-2)
	require.NoError(t, err)
	require.True(t, second.IgnoreEnabled)

	_, err = db.IgnoreListAdd(repository.IgnoreList{Username: "alice", ChannelID: first.ID}, testIgnoreDuration)
	require.NoError(t, err)
	_, err = db.IgnoreListAdd(repository.IgnoreList{Username: "bobby", ChannelID: second.ID}, testIgnoreDuration)
	require.NoError(t, err)

	updated, err := db.SetIgnoreEnabled(-1, false)
	require.NoError(t, err)
	assert.True(t, updated)
	first, err = db.GetChannel(-1)
	require.NoError(t, err)
	assert.False(t, first.IgnoreEnabled)

	items, err := db.IgnoreList(first.ID)
	require.NoError(t, err)
	assert.Empty(t, items)
	items, err = db.IgnoreList(second.ID)
	require.NoError(t, err)
	require.Len(t, items, 1, "other channels keep their entries")

	updated, err = db.SetIgnoreEnabled(-1, false)
	require.NoError(t, err)
	assert.True(t, updated, "disabling an already disabled channel is idempotent")
	updated, err = db.SetIgnoreEnabled(-1, true)
	require.NoError(t, err)
	assert.True(t, updated)
	first, err = db.GetChannel(-1)
	require.NoError(t, err)
	assert.True(t, first.IgnoreEnabled)
	items, err = db.IgnoreList(first.ID)
	require.NoError(t, err)
	assert.Empty(t, items, "re-enabling starts with an empty list")

	updated, err = db.SetIgnoreEnabled(-99, true)
	assert.False(t, updated)
	assert.Error(t, err, "unknown channels return an error")
}

func TestIgnoreEnabledBackfillAndPersistence(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "channels.db")
	legacyDB, err := gorm.Open(gormsqlite.Open(path), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := legacyDB.DB()
	require.NoError(t, err)
	defer func() { _ = sqlDB.Close() }()

	require.NoError(t, legacyDB.Exec(`CREATE TABLE channels (
		id integer primary key autoincrement,
		telegram_id integer,
		name text,
		definition_enabled boolean,
		external_enabled boolean,
		created_at integer,
		deactivate boolean,
		deactivated_at integer
	)`).Error)
	require.NoError(t, legacyDB.Exec(`INSERT INTO channels
		(telegram_id, name, definition_enabled, external_enabled, created_at, deactivate, deactivated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, -1, "legacy", true, true, now.Unix(), false, 0).Error)
	require.NoError(t, sqlDB.Close())

	first := NewDatabase(path)
	first.now = func() time.Time { return now }
	require.NoError(t, first.Init())
	t.Cleanup(first.Close)
	channel, err := first.GetChannel(-1)
	require.NoError(t, err)
	assert.True(t, channel.IgnoreEnabled, "legacy channels are backfilled to enabled")

	updated, err := first.SetIgnoreEnabled(-1, false)
	require.NoError(t, err)
	assert.True(t, updated)
	first.Close()

	reopened := NewDatabase(path)
	reopened.now = func() time.Time { return now }
	require.NoError(t, reopened.Init())
	defer reopened.Close()
	channel, err = reopened.GetChannel(-1)
	require.NoError(t, err)
	assert.False(t, channel.IgnoreEnabled, "a later restart must not override an intentional disable")
}
