package command_definition

import (
	"testing"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

var getCommand = GetCommand{}

func TestGetCommandOK(t *testing.T) {

	getCommand.Db = &repository.ZbotDatabaseMock{
		Term:    "foo",
		Meaning: "bar",
	}

	result, _ := getCommand.ProcessText("? foo", userTest, 0, "testchat", false, false)
	assert.Equal(t, "[foo] - [bar]", result, "Get Command")

}

func TestGetCommandNoFound(t *testing.T) {
	getCommand.Db = &repository.ZbotDatabaseMock{
		NotFound: true,
	}

	result, _ := getCommand.ProcessText("? foo2", userTest, 0, "testchat", false, false)
	assert.Equal(t, "[foo2] Not found!", result, "Get no next command")
}

func TestGetCommandDisabledChannel(t *testing.T) {
	command.DisableLearnChannels = []string{"disabled-chat"}
	defer func() { command.DisableLearnChannels = nil }()
	_, err := getCommand.ProcessText("? foo", userTest, 0, "disabled-chat", false, false)
	assert.Equal(t, command.ErrLearnDisabledChannel, err)
}

func TestGetCommandNotMatch(t *testing.T) {

	result, _ := getCommand.ProcessText("?6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "", result, "Empty output doesn't match")

	_, err := getCommand.ProcessText("?6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "no action in command", err.Error(), "Error output doesn't match")
}

func TestGetCommandError(t *testing.T) {

	getCommand.Db = &repository.ZbotDatabaseMock{
		RandDef: []repository.Definition{repository.Definition{Term: "foo", Meaning: "bar"}},
		Error:   true,
	}
	_, err := getCommand.ProcessText("? foo", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "DB error")

	_, err = getCommand.ProcessText("? foo", userTest, 0, "testchat", true, false)
	assert.Error(t, err, "DB error")
}
