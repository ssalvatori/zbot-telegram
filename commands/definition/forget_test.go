package command_definition

import (
	"testing"

	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

func alwaysAdmin(int64) bool { return true }

var forgetCommand = ForgetCommand{IsAdmin: alwaysAdmin}

func TestForgetCommandPrivateMessage(t *testing.T) {
	forgetCommand.Db = &repository.ZbotDatabaseMock{}
	result, err := forgetCommand.ProcessText("!forget foo", userTest, 0, "testchat", true, false)
	assert.Equal(t, "", result, "Private message")
	assert.Error(t, err, "Private message")
}

func TestForgetCommandOK(t *testing.T) {
	forgetCommand.Db = &repository.ZbotDatabaseMock{}
	result, _ := forgetCommand.ProcessText("!forget foo", userTest, 0, "testchat", false, false)
	assert.Equal(t, "[foo] deleted", result, "Forget Command OK")
}

func TestForgetCommandNotMatch(t *testing.T) {

	result, _ := forgetCommand.ProcessText("!forget6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "", result, "Empty output doesn't match")

	_, err := forgetCommand.ProcessText("!forget6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "no action in command", err.Error(), "Error output doesn't match")
}

func TestForgetCommandError(t *testing.T) {

	forgetCommand.Db = &repository.ZbotDatabaseMock{
		Error: true,
	}
	_, err := forgetCommand.ProcessText("!forget lal", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "DB error")
}

type forgetErrMock struct {
	*repository.ZbotDatabaseMock
	forgetErr   error
	forgetCalls int
}

func (m *forgetErrMock) Forget(repository.Definition) error {
	m.forgetCalls++
	return m.forgetErr
}

func TestForgetCommandNotFoundAndLocked(t *testing.T) {
	t.Run("not found", func(t *testing.T) {
		cmd := &ForgetCommand{IsAdmin: alwaysAdmin, Db: &forgetErrMock{ZbotDatabaseMock: &repository.ZbotDatabaseMock{}, forgetErr: repository.ErrNotFound}}
		result, err := cmd.ProcessText("!forget ghost", userTest, 1, "testchat", false, false)
		assert.NoError(t, err)
		assert.Equal(t, "[ghost] not found", result)
	})

	t.Run("locked", func(t *testing.T) {
		cmd := &ForgetCommand{IsAdmin: alwaysAdmin, Db: &forgetErrMock{ZbotDatabaseMock: &repository.ZbotDatabaseMock{}, forgetErr: repository.ErrLocked}}
		result, err := cmd.ProcessText("!forget pinned", userTest, 1, "testchat", false, false)
		assert.NoError(t, err)
		assert.Equal(t, "[pinned] is locked", result)
	})
}

func TestForgetCommandIgnoresNonAdmin(t *testing.T) {
	const (
		input = "!forget foo"
		want  = "You are not an administrator"
	)
	db := &forgetErrMock{ZbotDatabaseMock: &repository.ZbotDatabaseMock{}}
	cmd := &ForgetCommand{Db: db, IsAdmin: func(int64) bool { return false }}

	result, err := cmd.ProcessText(input, userTest, 1, "testchat", false, false)
	if err != nil {
		t.Fatalf("ForgetCommand.ProcessText(%q) error = %v, want nil", input, err)
	}
	if result != want {
		t.Errorf("ForgetCommand.ProcessText(%q) result = %q, want %q", input, result, want)
	}
	if db.forgetCalls != 0 {
		t.Errorf("ForgetCommand.ProcessText(%q) Db.Forget calls = %d, want 0", input, db.forgetCalls)
	}
}
