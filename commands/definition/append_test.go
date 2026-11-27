package command_definition

import (
	"testing"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

var appendCommand = AppendCommand{}

func TestAppendCommandPrivateMessage(t *testing.T) {

	appendCommand.Db = &repository.ZbotDatabaseMock{
		Term:    "foo",
		Meaning: "bar",
	}

	result, err := appendCommand.ProcessText("!append foo bar", userTest, 0, "testchat", true, false)
	assert.Equal(t, "", result, "Private message")
	assert.Equal(t, command.ErrNextCommand, err, "Private message")

}

func TestAppendCommandOK(t *testing.T) {

	appendCommand.Db = &repository.ZbotDatabaseMock{
		Term:    "foo",
		Meaning: "bar",
	}

	result, _ := appendCommand.ProcessText("!append foo bar", userTest, 0, "testchat", false, false)
	assert.Equal(t, "[foo] = [bar]", result, "Append Command")

}

func TestAppendCommandDisabledChannel(t *testing.T) {
	command.DisableLearnChannels = []string{"disabled-chat"}
	defer func() { command.DisableLearnChannels = nil }()
	_, err := appendCommand.ProcessText("!append foo bar", userTest, 0, "disabled-chat", false, false)
	assert.Equal(t, command.ErrLearnDisabledChannel, err)
}

func TestAppendCommandNotMatch(t *testing.T) {

	result, _ := appendCommand.ProcessText("!append6 foor ala", userTest, 0, "testchat", false, false)
	assert.Equal(t, "", result, "Empty output doesn't match")

	_, err := appendCommand.ProcessText("!append6 fo lala", userTest, 0, "testchat", false, false)
	assert.Equal(t, "no action in command", err.Error(), "Error output doesn't match")
}

func TestAppendCommandError(t *testing.T) {

	appendCommand.Db = &repository.ZbotDatabaseMock{
		RandDef: []repository.Definition{
			repository.Definition{Term: "foo", Meaning: "bar"},
		},
		Error: true,
	}
	_, err := appendCommand.ProcessText("!append foo lala", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "DB Error")

	appendCommand.Db = &repository.ZbotDatabaseMock{
		Error: true,
	}

	_, err = appendCommand.ProcessText("!append foo bar2", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "Append Error Get")
}
