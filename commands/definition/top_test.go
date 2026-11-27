package command_definition

import (
	"testing"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

var topCommand = TopCommand{}

func TestTopCommandOK(t *testing.T) {
	topCommand.Db = &repository.ZbotDatabaseMock{
		FindTerms: []string{"foo", "bar"},
		RandDef:   []repository.Definition{repository.Definition{Term: "foo", Meaning: "bar"}},
	}

	result, _ := topCommand.ProcessText("!top", userTest, 0, "testchat", false, false)
	assert.Equal(t, "foo bar", result, "Top Command")

}

func TestTopCommandDisabledChannel(t *testing.T) {
	command.DisableLearnChannels = []string{"disabled-chat"}
	defer func() { command.DisableLearnChannels = nil }()
	_, err := topCommand.ProcessText("!top", userTest, 0, "disabled-chat", false, false)
	assert.Equal(t, command.ErrLearnDisabledChannel, err)
}

func TestTopCommandNotMatch(t *testing.T) {

	result, _ := topCommand.ProcessText("!top6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "", result, "Empty output doesn't match")

	_, err := topCommand.ProcessText("!top6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "no action in command", err.Error(), "Error output doesn't match")
}

func TestTopCommandPrivate(t *testing.T) {
	_, err := topCommand.ProcessText("!top", userTest, 0, "testchat", true, false)
	assert.Equal(t, command.ErrNextCommand, err, "Private message")
}

func TestTopCommandSetDb(t *testing.T) {
	topCommand.SetDb(&repository.ZbotDatabaseMock{})
}

func TestTopCommandWithLimit(t *testing.T) {
	topCommand.Db = &repository.ZbotDatabaseMock{
		FindTerms: []string{"foo"},
	}
	result, _ := topCommand.ProcessText("!top 5", userTest, 0, "testchat", false, false)
	assert.Equal(t, "foo", result, "Top with limit")

	result, _ = topCommand.ProcessText("!top 200", userTest, 0, "testchat", false, false)
	assert.Equal(t, "foo", result, "Top with limit capped at 100")
}

func TestTopCommandError(t *testing.T) {

	topCommand.Db = &repository.ZbotDatabaseMock{
		Error: true,
	}
	_, err := topCommand.ProcessText("!top", userTest, 0, "testchat", false, false)
	assert.Equal(t, "internal error, check logs", err.Error(), "Db error")

	_, err = topCommand.ProcessText("!top", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "Private mesage")

}
