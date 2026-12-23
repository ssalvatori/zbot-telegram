package command_definition

import (
	"testing"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

var randCommand = RandCommand{}

func TestRandCommandOK(t *testing.T) {

	randCommand.Db = &repository.ZbotDatabaseMock{
		RandDef: []repository.Definition{repository.Definition{Term: "foo", Meaning: "bar"}},
	}

	result, _ := randCommand.ProcessText("!rand", userTest, 0, "testchat", false, false)
	assert.Equal(t, "[foo] - [bar]", result, "Rand command")

}

func TestRandCommandWithLimit(t *testing.T) {
	randCommand.Db = &repository.ZbotDatabaseMock{
		RandDef: []repository.Definition{{Term: "foo", Meaning: "bar"}},
	}

	result, _ := randCommand.ProcessText("!rand 5", userTest, 0, "testchat", false, false)
	assert.Equal(t, "[foo] - [bar]", result, "Rand with numeric limit")

	result, _ = randCommand.ProcessText("!rand 200", userTest, 0, "testchat", false, false)
	assert.Equal(t, "[foo] - [bar]", result, "Rand with limit capped at 100")
}

func TestRandCommandDisabledChannel(t *testing.T) {
	command.DisableLearnChannels = []string{"disabled-chat"}
	defer func() { command.DisableLearnChannels = nil }()
	_, err := randCommand.ProcessText("!rand", userTest, 0, "disabled-chat", false, false)
	assert.Equal(t, command.ErrLearnDisabledChannel, err)
}

func TestRandCommandNotMatch(t *testing.T) {

	result, err := randCommand.ProcessText("!rand6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "", result, "Empty output doesn't match")
	assert.Equal(t, err, command.ErrNextCommand, "Command doesn't match")
}

func TestRandCommandError(t *testing.T) {

	randCommand.Db = &repository.ZbotDatabaseMock{
		RandDef: []repository.Definition{repository.Definition{Term: "foo", Meaning: "bar"}},
		Error:   true,
	}
	_, err := randCommand.ProcessText("!rand", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "Internal Error")

	_, err = randCommand.ProcessText("!rand", userTest, 0, "testchat", true, false)
	assert.Error(t, err, "Private Message")
}
