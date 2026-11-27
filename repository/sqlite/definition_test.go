package sqlite

import (
	"database/sql"
	"testing"

	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDatabaseFindAndSearchEscapeLikeWildcards(t *testing.T) {
	db := NewDatabase(":memory:")
	require.NoError(t, db.Init())
	defer db.Close()

	const chID uint = 1
	seed := []repository.Definition{
		{Term: "plain", Meaning: "hello world", ChannelID: chID},
		{Term: "discount_50%", Meaning: "save 50% today", ChannelID: chID},
		{Term: "snake_case", Meaning: "uses_underscores", ChannelID: chID},
		{Term: `back\slash`, Meaning: `path\to\file`, ChannelID: chID},
	}
	for _, def := range seed {
		_, err := db.Set(def)
		require.NoError(t, err)
	}

	t.Run("Find escapes percent wildcard", func(t *testing.T) {
		got, err := db.Find("%", chID, 10)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, "discount_50%", got[0].Term)
	})

	t.Run("Find escapes underscore wildcard", func(t *testing.T) {
		got, err := db.Find("_", chID, 10)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, "snake_case", got[0].Term)
	})

	t.Run("Find escapes backslash", func(t *testing.T) {
		got, err := db.Find(`\`, chID, 10)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, `back\slash`, got[0].Term)
	})

	t.Run("Find returns ErrNotFound when wildcard pattern has no literal match", func(t *testing.T) {
		_, err := db.Find("%%", chID, 10)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Search escapes percent wildcard", func(t *testing.T) {
		got, err := db.Search("%", chID, 10)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, "discount_50%", got[0].Term)
	})

	t.Run("Search escapes underscore wildcard", func(t *testing.T) {
		got, err := db.Search("snake_case", chID, 10)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, "snake_case", got[0].Term)

		_, err = db.Search("plain_x", chID, 10)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Search is case insensitive", func(t *testing.T) {
		got, err := db.Search("PLAIN", chID, 10)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, "plain", got[0].Term)
	})
}

func TestDatabaseForget(t *testing.T) {
	db := NewDatabase(":memory:")
	require.NoError(t, db.Init())
	defer db.Close()

	const chID uint = 1

	t.Run("soft-deletes term, records deleted_by, and allows re-learning same term", func(t *testing.T) {
		term, err := db.Set(repository.Definition{Term: "foo", Meaning: "first", ChannelID: chID})
		require.NoError(t, err)
		assert.Equal(t, "foo", term)

		err = db.Forget(repository.Definition{
			Term:      "foo",
			ChannelID: chID,
			DeletedBy: sql.NullString{String: "alice", Valid: true},
		})
		require.NoError(t, err)

		// Active lookup no longer finds it.
		_, err = db.Get("foo", chID)
		assert.ErrorIs(t, err, repository.ErrNotFound)

		// Unscoped row preserves DeletedBy and DeletedAt.
		var softDeleted repository.Definition
		require.NoError(t, db.DB.Unscoped().Where("term = ? AND channel_id = ?", "foo", chID).First(&softDeleted).Error)
		assert.True(t, softDeleted.DeletedAt.Valid)
		assert.Equal(t, "alice", softDeleted.DeletedBy.String)

		// Partial unique index allows re-learning the exact same term without suffix.
		relearned, err := db.Set(repository.Definition{Term: "foo", Meaning: "second", ChannelID: chID})
		require.NoError(t, err)
		assert.Equal(t, "foo", relearned)
	})

	t.Run("returns ErrNotFound for missing term", func(t *testing.T) {
		err := db.Forget(repository.Definition{Term: "missing", ChannelID: chID})
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("refuses to delete a locked term", func(t *testing.T) {
		_, err := db.Set(repository.Definition{Term: "locked_term", Meaning: "keep me", ChannelID: chID})
		require.NoError(t, err)
		require.NoError(t, db.Lock(repository.Definition{Term: "locked_term", Author: "admin", ChannelID: chID}))

		err = db.Forget(repository.Definition{Term: "locked_term", ChannelID: chID})
		assert.ErrorIs(t, err, repository.ErrLocked)

		got, err := db.Get("locked_term", chID)
		require.NoError(t, err)
		assert.Equal(t, "keep me", got.Meaning)
	})
}

func TestDatabaseFindAndSearchPropagateDBErrors(t *testing.T) {
	db := NewDatabase(":memory:")
	require.NoError(t, db.Init())
	db.Close()

	_, err := db.Find("anything", 1, 10)
	require.Error(t, err)
	assert.NotErrorIs(t, err, repository.ErrNotFound)

	_, err = db.Search("anything", 1, 10)
	require.Error(t, err)
	assert.NotErrorIs(t, err, repository.ErrNotFound)
}

func TestDatabaseAppendAndLockWrapSentinelErrors(t *testing.T) {
	db := NewDatabase(":memory:")
	require.NoError(t, db.Init())
	defer db.Close()

	const chID uint = 1

	t.Run("Append wraps ErrNotFound for missing term", func(t *testing.T) {
		err := db.Append(repository.Definition{Term: "missing", Meaning: "more", ChannelID: chID})
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Lock wraps ErrLocked when already locked", func(t *testing.T) {
		_, err := db.Set(repository.Definition{Term: "item", Meaning: "val", ChannelID: chID})
		require.NoError(t, err)
		require.NoError(t, db.Lock(repository.Definition{Term: "item", Author: "alice", ChannelID: chID}))

		err = db.Lock(repository.Definition{Term: "item", Author: "bob", ChannelID: chID})
		assert.ErrorIs(t, err, repository.ErrLocked)
		assert.Contains(t, err.Error(), "alice")
	})
}
