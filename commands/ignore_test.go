package command

import (
	"fmt"
	"testing"
	"time"

	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/ssalvatori/zbot-telegram/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var ignoreTestAdmin = repository.User{ID: 42, Username: "admin"}

func newTestIgnoreCommand(db repository.IgnoreListRepository) *IgnoreCommand {
	return &IgnoreCommand{
		Db: db,
		IsAdmin: func(userID int64) bool {
			return userID == ignoreTestAdmin.ID
		},
	}
}

func TestIgnoreCommandHelp(t *testing.T) {
	handler := &IgnoreCommand{}
	assert.Equal(t, IgnoreHelpMessage, handler.ShowHelp())
	assert.Contains(t, handler.ShowHelp(), "!ignore remove-all")
	assert.Equal(t, IgnoreDescription, handler.ShowDescription())
}

func TestIgnoreCommandNotMatch(t *testing.T) {
	handler := newTestIgnoreCommand(&repository.ZbotDatabaseMock{})
	result, err := handler.ProcessText("!ignore6", ignoreTestAdmin, 1, "channel", false, false)
	assert.Empty(t, result)
	assert.ErrorIs(t, err, ErrNextCommand)
}

func TestIgnoreCommandPrivateChat(t *testing.T) {
	handler := newTestIgnoreCommand(&repository.ZbotDatabaseMock{})
	result, err := handler.ProcessText("!ignore list", ignoreTestAdmin, 1, "channel", true, false)
	assert.Empty(t, result)
	assert.ErrorIs(t, err, ErrNextCommand)
}

func TestIgnoreCommandRequiresAdmin(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{name: "add", text: "!ignore add alice"},
		{name: "list", text: "!ignore list"},
		{name: "delete", text: "!ignore del alice"},
		{name: "remove all", text: "!ignore remove-all"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestIgnoreCommand(&repository.ZbotDatabaseMock{})
			result, err := handler.ProcessText(tt.text, repository.User{ID: 7, Username: "user"}, 1, "channel", false, false)
			require.NoError(t, err)
			assert.Equal(t, "You are not an administrator", result)
		})
	}
}

func TestIgnoreCommandUsage(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{name: "missing subcommand", text: "!ignore", want: IgnoreHelpMessage},
		{name: "unknown subcommand", text: "!ignore unknown", want: IgnoreHelpMessage},
		{name: "add missing username", text: "!ignore add", want: ignoreAddUsage},
		{name: "add extra argument", text: "!ignore add alice extra", want: ignoreAddUsage},
		{name: "delete missing username", text: "!ignore del", want: ignoreDelUsage},
		{name: "list extra argument", text: "!ignore list extra", want: ignoreListUsage},
		{name: "remove all extra argument", text: "!ignore remove-all extra", want: ignoreRemoveAllUsage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestIgnoreCommand(&repository.ZbotDatabaseMock{})
			result, err := handler.ProcessText(tt.text, ignoreTestAdmin, 1, "channel", false, false)
			require.NoError(t, err)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestIgnoreCommandAdd(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := &repository.ZbotDatabaseMock{Now: now}
	handler := newTestIgnoreCommand(db)

	result, err := handler.ProcessText("!ignore add @Alice", ignoreTestAdmin, 7, "channel", false, false)
	require.NoError(t, err)
	const duration = 10 * time.Minute
	want := fmt.Sprintf("[@alice] ignored until %s", utils.ConvertToDateToUTC(now.Add(duration).Unix()))
	assert.Equal(t, want, result)
	assert.Equal(t, duration, db.IgnoreDuration)
	assert.Equal(t, "alice", db.AddedIgnore.Username)
	assert.Equal(t, ignoreTestAdmin.Username, db.AddedIgnore.CreatedBy)
	assert.Equal(t, uint(7), db.AddedIgnore.ChannelID)
}

func TestIgnoreCommandAddExtendsActiveIgnore(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := &repository.ZbotDatabaseMock{Now: now}
	handler := newTestIgnoreCommand(db)

	first, err := handler.ProcessText("!ignore add @Alice", ignoreTestAdmin, 7, "channel", false, false)
	require.NoError(t, err)
	const duration = 10 * time.Minute
	assert.Equal(t, fmt.Sprintf("[@alice] ignored until %s", utils.ConvertToDateToUTC(now.Add(duration).Unix())), first)

	second, err := handler.ProcessText("!ignore add alice", ignoreTestAdmin, 7, "channel", false, false)
	require.NoError(t, err)
	assert.Equal(t, fmt.Sprintf("[@alice] ignore extended until %s", utils.ConvertToDateToUTC(now.Add(2*duration).Unix())), second)
}

func TestIgnoreCommandAddRejectsExemptUser(t *testing.T) {
	db := &repository.ZbotDatabaseMock{}
	handler := newTestIgnoreCommand(db)
	handler.IsExempt = func(username string) bool {
		return username == "zbot_self"
	}

	result, err := handler.ProcessText("!ignore add @Zbot_Self", ignoreTestAdmin, 1, "channel", false, false)
	require.NoError(t, err)
	assert.Equal(t, "[@zbot_self] cannot be ignored", result)
	assert.Empty(t, db.UserIgnored)
}

func TestIgnoreCommandAddRejectsInvalidUsername(t *testing.T) {
	for _, username := range []string{"x", "alice!", "@@alice"} {
		t.Run(username, func(t *testing.T) {
			db := &repository.ZbotDatabaseMock{}
			handler := newTestIgnoreCommand(db)
			result, err := handler.ProcessText("!ignore add "+username, ignoreTestAdmin, 1, "channel", false, false)
			require.NoError(t, err)
			assert.Contains(t, result, "Invalid username")
			assert.Empty(t, db.UserIgnored)
		})
	}
}

func TestIgnoreCommandAddDatabaseError(t *testing.T) {
	handler := newTestIgnoreCommand(&repository.ZbotDatabaseMock{Error: true})
	result, err := handler.ProcessText("!ignore add alice", ignoreTestAdmin, 1, "channel", false, false)
	assert.Empty(t, result)
	assert.ErrorIs(t, err, ErrInternalError)
}

func TestIgnoreCommandList(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := &repository.ZbotDatabaseMock{
		Now: now,
		UserIgnored: []repository.IgnoreList{
			{Username: "bob", ChannelID: 1, ValidUntil: now.Add(5 * time.Minute).Unix()},
			{Username: "alice", ChannelID: 1, ValidUntil: now.Add(10 * time.Minute).Unix()},
			{Username: "other", ChannelID: 2, ValidUntil: now.Add(time.Minute).Unix()},
			{Username: "expired", ChannelID: 1, ValidUntil: now.Add(-time.Minute).Unix()},
		},
	}
	handler := newTestIgnoreCommand(db)

	result, err := handler.ProcessText("!ignore list", ignoreTestAdmin, 1, "channel", false, false)
	require.NoError(t, err)
	want := fmt.Sprintf("Ignored users:\n- @bob - expires %s\n- @alice - expires %s",
		utils.ConvertToDateToUTC(now.Add(5*time.Minute).Unix()),
		utils.ConvertToDateToUTC(now.Add(10*time.Minute).Unix()),
	)
	assert.Equal(t, want, result)
}

func TestIgnoreCommandListEmpty(t *testing.T) {
	handler := newTestIgnoreCommand(&repository.ZbotDatabaseMock{})
	result, err := handler.ProcessText("!ignore list", ignoreTestAdmin, 1, "channel", false, false)
	require.NoError(t, err)
	assert.Equal(t, "No ignored users for this channel.", result)
}

func TestIgnoreCommandListDatabaseError(t *testing.T) {
	handler := newTestIgnoreCommand(&repository.ZbotDatabaseMock{Error: true})
	result, err := handler.ProcessText("!ignore list", ignoreTestAdmin, 1, "channel", false, false)
	assert.Empty(t, result)
	assert.ErrorIs(t, err, ErrInternalError)
}

func TestIgnoreCommandDelete(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := &repository.ZbotDatabaseMock{
		Now: now,
		UserIgnored: []repository.IgnoreList{
			{Username: "alice", ChannelID: 1, ValidUntil: now.Add(10 * time.Minute).Unix()},
			{Username: "alice", ChannelID: 2, ValidUntil: now.Add(10 * time.Minute).Unix()},
		},
	}
	handler := newTestIgnoreCommand(db)

	result, err := handler.ProcessText("!ignore del @Alice", ignoreTestAdmin, 1, "channel", false, false)
	require.NoError(t, err)
	assert.Equal(t, "[@alice] removed from the ignore list", result)
	assert.Equal(t, "alice", db.DeletedIgnoreName)
	assert.Equal(t, uint(1), db.DeletedIgnoreChannel)
	require.Len(t, db.UserIgnored, 1)
	assert.Equal(t, uint(2), db.UserIgnored[0].ChannelID)
}

func TestIgnoreCommandDeleteNotFound(t *testing.T) {
	handler := newTestIgnoreCommand(&repository.ZbotDatabaseMock{})
	result, err := handler.ProcessText("!ignore del alice", ignoreTestAdmin, 1, "channel", false, false)
	require.NoError(t, err)
	assert.Equal(t, "[@alice] has no active ignore in this channel", result)
}

func TestIgnoreCommandDeleteRejectsInvalidUsername(t *testing.T) {
	handler := newTestIgnoreCommand(&repository.ZbotDatabaseMock{})
	result, err := handler.ProcessText("!ignore del x", ignoreTestAdmin, 1, "channel", false, false)
	require.NoError(t, err)
	assert.Contains(t, result, "Invalid username")
}

func TestIgnoreCommandDeleteDatabaseError(t *testing.T) {
	handler := newTestIgnoreCommand(&repository.ZbotDatabaseMock{Error: true})
	result, err := handler.ProcessText("!ignore del alice", ignoreTestAdmin, 1, "channel", false, false)
	assert.Empty(t, result)
	assert.ErrorIs(t, err, ErrInternalError)
}

func TestIgnoreCommandRemoveAll(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	db := &repository.ZbotDatabaseMock{
		Now: now,
		UserIgnored: []repository.IgnoreList{
			{Username: "active", ChannelID: 1, ValidUntil: now.Add(time.Minute).Unix()},
			{Username: "expired", ChannelID: 1, ValidUntil: now.Add(-time.Minute).Unix()},
			{Username: "other", ChannelID: 2, ValidUntil: now.Add(time.Minute).Unix()},
		},
	}
	handler := newTestIgnoreCommand(db)

	result, err := handler.ProcessText("!ignore remove-all", ignoreTestAdmin, 1, "channel", false, false)
	require.NoError(t, err)
	assert.Equal(t, "Ignore list cleared for this channel.", result)
	assert.Equal(t, uint(1), db.ClearedIgnoreChannel)
	require.Len(t, db.UserIgnored, 1)
	assert.Equal(t, uint(2), db.UserIgnored[0].ChannelID)

	result, err = handler.ProcessText("!ignore remove-all", ignoreTestAdmin, 1, "channel", false, false)
	require.NoError(t, err)
	assert.Equal(t, "Ignore list cleared for this channel.", result, "clearing an empty list succeeds")
}

func TestIgnoreCommandRemoveAllDatabaseError(t *testing.T) {
	handler := newTestIgnoreCommand(&repository.ZbotDatabaseMock{Error: true})
	result, err := handler.ProcessText("!ignore remove-all", ignoreTestAdmin, 1, "channel", false, false)
	assert.Empty(t, result)
	assert.ErrorIs(t, err, ErrInternalError)
}
