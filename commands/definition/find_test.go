package command_definition

import (
	"testing"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

var findCommand = FindCommand{}

func TestFindCommandOK(t *testing.T) {

	findCommand.Db = &repository.ZbotDatabaseMock{
		Term:    "bar",
		Meaning: "bar",
	}

	var result string

	result, _ = findCommand.ProcessText("!find foo", userTest, 0, "testchat", false, false)
	assert.Equal(t, "bar", result, "Last Command")
	findCommand.Db = &repository.ZbotDatabaseMock{
		NotFound: true,
	}
	result, _ = findCommand.ProcessText("!find lalal", userTest, 0, "testchat", false, false)
	assert.Equal(t, "", result, "Last Command")

	result, err := findCommand.ProcessText("!find lalal", userTest, 0, "testchat", true, false)
	assert.Equal(t, "", result, "Private Message")
	assert.Equal(t, command.ErrNextCommand, err, "Private Message")

}
func TestFindCommandDisabledChannel(t *testing.T) {
	command.DisableLearnChannels = []string{"disabled-chat"}
	defer func() { command.DisableLearnChannels = nil }()
	_, err := findCommand.ProcessText("!find foo", userTest, 0, "disabled-chat", false, false)
	assert.Equal(t, command.ErrLearnDisabledChannel, err)
}

func TestFindCommandNotMatch(t *testing.T) {

	result, _ := findCommand.ProcessText("!find6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "", result, "Empty output doesn't match")

	_, err := findCommand.ProcessText("!find6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "no action in command", err.Error(), "Error output doesn't match")
}

func TestFindCommandError(t *testing.T) {

	findCommand.Db = &repository.ZbotDatabaseMock{
		RandDef: []repository.Definition{repository.Definition{Term: "foo", Meaning: "bar"}},
		Error:   true,
	}
	_, err := findCommand.ProcessText("!find lala", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "DB Error")
}
