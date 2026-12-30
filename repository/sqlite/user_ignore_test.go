package sqlite

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormsqlite "gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const testIgnoreDuration = 10 * time.Minute

func newIgnoreListTestDB(t *testing.T, now *time.Time) *Database {
	t.Helper()
	db := NewDatabase(filepath.Join(t.TempDir(), "ignore.db"))
	db.now = func() time.Time { return *now }
	require.NoError(t, db.Init())
	t.Cleanup(db.Close)
	return db
}

func seedIgnoreList(t *testing.T, db *Database, ignore repository.IgnoreList) {
	t.Helper()
	require.NoError(t, db.DB.Create(&ignore).Error)
}

func TestIgnoreListPreservesTableName(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := newIgnoreListTestDB(t, &now)

	var tables []string
	require.NoError(t, db.DB.Raw("SELECT name FROM sqlite_master WHERE type = 'table' AND name IN ('user_ignores', 'ignore_lists')").Scan(&tables).Error)
	assert.Equal(t, []string{"user_ignores"}, tables)
}

func TestIgnoreListMigrationPreservesDataAndIndex(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "ignore.db")
	legacyDB, err := gorm.Open(gormsqlite.Open(path), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := legacyDB.DB()
	require.NoError(t, err)
	defer func() { _ = sqlDB.Close() }()

	require.NoError(t, legacyDB.Exec(`CREATE TABLE user_ignores (
		username text,
		created_at integer,
		valid_until integer,
		created_by text,
		channel_id integer
	)`).Error)
	require.NoError(t, legacyDB.Exec(`CREATE INDEX idx_user_ignore_channel_username
		ON user_ignores (channel_id, username)`).Error)
	require.NoError(t, legacyDB.Exec(`INSERT INTO user_ignores
		(username, created_at, valid_until, created_by, channel_id)
		VALUES (?, ?, ?, ?, ?)`, "alice", now.Unix(), now.Add(time.Minute).Unix(), "admin", 1).Error)
	require.NoError(t, sqlDB.Close())

	db := NewDatabase(path)
	db.now = func() time.Time { return now }
	require.NoError(t, db.Init())
	t.Cleanup(db.Close)

	ignored, err := db.CheckIgnore("alice", 1)
	require.NoError(t, err)
	assert.True(t, ignored, "the legacy row remains active after migration")

	var indexes []string
	require.NoError(t, db.DB.Raw(`SELECT name FROM sqlite_master
		WHERE type = 'index' AND tbl_name = 'user_ignores'
		AND name IN ('idx_user_ignore_channel_username', 'idx_ignore_list_channel_username')
		ORDER BY name`).Scan(&indexes).Error)
	assert.Equal(t, []string{"idx_ignore_list_channel_username"}, indexes)
}

func TestIgnoreListAddAndCheck(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := newIgnoreListTestDB(t, &now)

	got, err := db.IgnoreListAdd(repository.IgnoreList{
		Username:  "@Alice",
		CreatedBy: "admin",
		ChannelID: 1,
	}, testIgnoreDuration)
	require.NoError(t, err)
	assert.Equal(t, "alice", got.Username)
	assert.Equal(t, "admin", got.CreatedBy)
	assert.Equal(t, uint(1), got.ChannelID)
	assert.Equal(t, now.Unix(), got.CreatedAt)
	assert.Equal(t, now.Add(testIgnoreDuration).Unix(), got.ValidUntil)

	ignored, err := db.CheckIgnore("ALICE", 1)
	require.NoError(t, err)
	assert.True(t, ignored)

	ignored, err = db.CheckIgnore("alice", 2)
	require.NoError(t, err)
	assert.False(t, ignored, "another channel must not inherit the ignore")

	now = now.Add(testIgnoreDuration)
	ignored, err = db.CheckIgnore("alice", 1)
	require.NoError(t, err)
	assert.False(t, ignored, "an ignore expires at its valid_until timestamp")
}

func TestIgnoreListAddExtendsLatestActiveAndConsolidatesLegacyRows(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := newIgnoreListTestDB(t, &now)
	seedIgnoreList(t, db, repository.IgnoreList{Username: "Alice", ChannelID: 1, ValidUntil: now.Add(5 * time.Minute).Unix()})
	seedIgnoreList(t, db, repository.IgnoreList{Username: "alice", ChannelID: 1, ValidUntil: now.Add(10 * time.Minute).Unix()})
	seedIgnoreList(t, db, repository.IgnoreList{Username: "alice", ChannelID: 2, ValidUntil: now.Add(30 * time.Minute).Unix()})

	got, err := db.IgnoreListAdd(repository.IgnoreList{
		Username:  "@ALICE",
		CreatedBy: "newadmin",
		ChannelID: 1,
	}, testIgnoreDuration)
	require.NoError(t, err)
	assert.Equal(t, now.Add(20*time.Minute).Unix(), got.ValidUntil)

	var channelRows []repository.IgnoreList
	require.NoError(t, db.DB.Where("channel_id = ?", 1).Find(&channelRows).Error)
	require.Len(t, channelRows, 1, "legacy duplicates must be consolidated")
	assert.Equal(t, "alice", channelRows[0].Username)
	assert.Equal(t, "newadmin", channelRows[0].CreatedBy)
	assert.Equal(t, now.Add(20*time.Minute).Unix(), channelRows[0].ValidUntil)

	var otherChannelRows []repository.IgnoreList
	require.NoError(t, db.DB.Where("channel_id = ?", 2).Find(&otherChannelRows).Error)
	require.Len(t, otherChannelRows, 1)
	assert.Equal(t, now.Add(30*time.Minute).Unix(), otherChannelRows[0].ValidUntil)
}

func TestIgnoreListAddAfterExpiryStartsFresh(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := newIgnoreListTestDB(t, &now)
	seedIgnoreList(t, db, repository.IgnoreList{
		Username:   "alice",
		ChannelID:  1,
		ValidUntil: now.Add(-time.Second).Unix(),
	})

	got, err := db.IgnoreListAdd(repository.IgnoreList{Username: "alice", ChannelID: 1}, testIgnoreDuration)
	require.NoError(t, err)
	assert.Equal(t, now.Add(testIgnoreDuration).Unix(), got.ValidUntil)
}

func TestIgnoreListAddRejectsInvalidInput(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := newIgnoreListTestDB(t, &now)

	_, err := db.IgnoreListAdd(repository.IgnoreList{Username: "x", ChannelID: 1}, testIgnoreDuration)
	assert.ErrorIs(t, err, repository.ErrInvalidUsername)

	_, err = db.IgnoreListAdd(repository.IgnoreList{Username: "alice", ChannelID: 1}, 0)
	assert.Error(t, err)

	var count int64
	require.NoError(t, db.DB.Model(&repository.IgnoreList{}).Count(&count).Error)
	assert.Zero(t, count)
}

func TestIgnoreListListFiltersAndConsolidates(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := newIgnoreListTestDB(t, &now)
	seedIgnoreList(t, db, repository.IgnoreList{Username: "Alice", ChannelID: 1, ValidUntil: now.Add(10 * time.Minute).Unix()})
	seedIgnoreList(t, db, repository.IgnoreList{Username: "alice", ChannelID: 1, ValidUntil: now.Add(20 * time.Minute).Unix()})
	seedIgnoreList(t, db, repository.IgnoreList{Username: "bob", ChannelID: 1, ValidUntil: now.Add(5 * time.Minute).Unix()})
	seedIgnoreList(t, db, repository.IgnoreList{Username: "expired", ChannelID: 1, ValidUntil: now.Add(-time.Second).Unix()})
	seedIgnoreList(t, db, repository.IgnoreList{Username: "other", ChannelID: 2, ValidUntil: now.Add(time.Minute).Unix()})

	items, err := db.IgnoreList(1)
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, "bob", items[0].Username, "entries are ordered by expiry")
	assert.Equal(t, now.Add(5*time.Minute).Unix(), items[0].ValidUntil)
	assert.Equal(t, "alice", items[1].Username)
	assert.Equal(t, now.Add(20*time.Minute).Unix(), items[1].ValidUntil, "the latest legacy expiry wins")

	items, err = db.IgnoreList(2)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "other", items[0].Username)

	items, err = db.IgnoreList(3)
	require.NoError(t, err)
	assert.Empty(t, items)
}

func TestIgnoreListDelete(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := newIgnoreListTestDB(t, &now)
	seedIgnoreList(t, db, repository.IgnoreList{Username: "Alice", ChannelID: 1, ValidUntil: now.Add(5 * time.Minute).Unix()})
	seedIgnoreList(t, db, repository.IgnoreList{Username: "alice", ChannelID: 1, ValidUntil: now.Add(10 * time.Minute).Unix()})
	seedIgnoreList(t, db, repository.IgnoreList{Username: "alice", ChannelID: 2, ValidUntil: now.Add(10 * time.Minute).Unix()})

	require.NoError(t, db.IgnoreListDelete("@ALICE", 1))

	var count int64
	require.NoError(t, db.DB.Model(&repository.IgnoreList{}).Where("channel_id = ?", 1).Count(&count).Error)
	assert.Zero(t, count)
	require.NoError(t, db.DB.Model(&repository.IgnoreList{}).Where("channel_id = ?", 2).Count(&count).Error)
	assert.Equal(t, int64(1), count, "deletion must not affect another channel")

	err := db.IgnoreListDelete("alice", 1)
	assert.ErrorIs(t, err, repository.ErrIgnoreNotFound)
	assert.ErrorIs(t, db.IgnoreListDelete("x", 1), repository.ErrInvalidUsername)
}

func TestIgnoreListCleanup(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := newIgnoreListTestDB(t, &now)
	seedIgnoreList(t, db, repository.IgnoreList{Username: "expired", ChannelID: 1, ValidUntil: now.Unix()})
	seedIgnoreList(t, db, repository.IgnoreList{Username: "active", ChannelID: 1, ValidUntil: now.Add(time.Minute).Unix()})

	require.NoError(t, db.CleanupIgnoreList())
	items, err := db.IgnoreList(1)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "active", items[0].Username)

	var count int64
	require.NoError(t, db.DB.Model(&repository.IgnoreList{}).Count(&count).Error)
	assert.Equal(t, int64(1), count, "the expired row is physically removed")
}

func TestIgnoreListPersistsAcrossReopen(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "ignore.db")

	first := NewDatabase(path)
	first.now = func() time.Time { return now }
	require.NoError(t, first.Init())
	_, err := first.IgnoreListAdd(repository.IgnoreList{Username: "alice", ChannelID: 1}, testIgnoreDuration)
	require.NoError(t, err)
	first.Close()

	now = now.Add(time.Minute)
	second := NewDatabase(path)
	second.now = func() time.Time { return now }
	require.NoError(t, second.Init())
	defer second.Close()

	ignored, err := second.CheckIgnore("alice", 1)
	require.NoError(t, err)
	assert.True(t, ignored)
}

func TestIgnoreListAddConcurrent(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := newIgnoreListTestDB(t, &now)
	const adds = 8

	// One result per worker is buffered so no worker blocks while Wait runs.
	errCh := make(chan error, adds)
	var wg sync.WaitGroup
	for range adds {
		wg.Go(func() {
			_, err := db.IgnoreListAdd(repository.IgnoreList{Username: "alice", ChannelID: 1}, testIgnoreDuration)
			errCh <- err
		})
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		require.NoError(t, err)
	}

	var rows []repository.IgnoreList
	require.NoError(t, db.DB.Where("channel_id = ?", 1).Find(&rows).Error)
	require.Len(t, rows, 1)
	assert.Equal(t, now.Add(adds*testIgnoreDuration).Unix(), rows[0].ValidUntil)
}

func TestIgnoreListClear(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := newIgnoreListTestDB(t, &now)
	seedIgnoreList(t, db, repository.IgnoreList{Username: "active", ChannelID: 1, ValidUntil: now.Add(time.Minute).Unix()})
	seedIgnoreList(t, db, repository.IgnoreList{Username: "expired", ChannelID: 1, ValidUntil: now.Add(-time.Minute).Unix()})
	seedIgnoreList(t, db, repository.IgnoreList{Username: "other", ChannelID: 2, ValidUntil: now.Add(time.Minute).Unix()})

	require.NoError(t, db.IgnoreListClear(1))

	var count int64
	require.NoError(t, db.DB.Model(&repository.IgnoreList{}).Where("channel_id = ?", 1).Count(&count).Error)
	assert.Zero(t, count, "active and expired rows are cleared")
	require.NoError(t, db.DB.Model(&repository.IgnoreList{}).Where("channel_id = ?", 2).Count(&count).Error)
	assert.Equal(t, int64(1), count, "other channels are not affected")

	require.NoError(t, db.IgnoreListClear(1), "clearing an empty list is idempotent")
}
