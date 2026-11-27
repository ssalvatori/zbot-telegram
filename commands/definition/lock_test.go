package command_definition

import (
	"testing"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

var lockCommand = LockCommand{}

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
