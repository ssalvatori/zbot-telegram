package command_definition

import (
	"testing"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

var lockCommand = LockCommand{IsAdmin: alwaysAdmin}

func TestTemplateCommandOK(t *testing.T) {

	lockCommand.Db = &repository.ZbotDatabaseMock{
		Term:    "foo",
		Meaning: "bar",
	}

	result, _ := lockCommand.ProcessText("!lock foo", userTest, 0, "testchat", false, false)
	assert.Equal(t, "[foo] locked", result, "Template Command")
}

func TestLockCommandDisabledChannel(t *testing.T) {
	command.DisableLearnChannels = []string{"disabled-chat"}
	defer func() { command.DisableLearnChannels = nil }()
	_, err := lockCommand.ProcessText("!lock foo", userTest, 0, "disabled-chat", false, false)
	assert.Equal(t, command.ErrLearnDisabledChannel, err)
}

func TestTemplateCommandErro(t *testing.T) {

	lockCommand.Db = &repository.ZbotDatabaseMock{
		Error: true,
	}

	_, err := lockCommand.ProcessText("!lock foo", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "Internal error")

	_, err = lockCommand.ProcessText("!lock foo", userTest, 0, "testchat", true, false)
	assert.Error(t, err, "Private message")
}

type lockTrackingMock struct {
	*repository.ZbotDatabaseMock
	lockCalls int
}

func (m *lockTrackingMock) Lock(repository.Definition) error {
	m.lockCalls++
	return nil
}

func TestLockCommandRejectsNonAdmin(t *testing.T) {
	const (
		input = "!lock foo"
		want  = "You are not an administrator"
	)
	db := &lockTrackingMock{ZbotDatabaseMock: &repository.ZbotDatabaseMock{}}
	cmd := &LockCommand{Db: db, IsAdmin: func(int64) bool { return false }}

	result, err := cmd.ProcessText(input, userTest, 1, "testchat", false, false)
	if err != nil {
		t.Fatalf("LockCommand.ProcessText(%q) error = %v, want nil", input, err)
	}
	if result != want {
		t.Errorf("LockCommand.ProcessText(%q) result = %q, want %q", input, result, want)
	}
	if db.lockCalls != 0 {
		t.Errorf("LockCommand.ProcessText(%q) Db.Lock calls = %d, want 0", input, db.lockCalls)
	}
}
