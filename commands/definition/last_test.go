package command_definition

import (
	"testing"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

var lastCommand = LastCommand{}

func TestLastCommandOK(t *testing.T) {
	lastCommand.Db = &repository.ZbotDatabaseMock{
		Term:    "foo",
		Meaning: "bar",
	}
	result, _ := lastCommand.ProcessText("!last", userTest, 0, "testchat", false, false)
	assert.Equal(t, "[ foo ]", result, "Last Command")
}

func TestLastCommandSetDb(t *testing.T) {
	lastCommand.SetDb(&repository.ZbotDatabaseMock{})
}

func TestLastCommandDisabledChannel(t *testing.T) {
	command.DisableLearnChannels = []string{"disabled-chat"}
	defer func() { command.DisableLearnChannels = nil }()
	_, err := lastCommand.ProcessText("!last", userTest, 0, "disabled-chat", false, false)
	assert.Equal(t, command.ErrLearnDisabledChannel, err)
}

func TestLastCommandNotMatch(t *testing.T) {
	result, _ := lastCommand.ProcessText("!last6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "", result, "Empty output doesn't match")

	_, err := lastCommand.ProcessText("!last6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "no action in command", err.Error(), "Error output doesn't match")
}

func TestLastCommandError(t *testing.T) {
	lastCommand.Db = &repository.ZbotDatabaseMock{
		Term:    "foo",
		Meaning: "bar",
		Error:   true,
	}
	_, err := lastCommand.ProcessText("!last", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "Internal Error")

	_, err = lastCommand.ProcessText("!last", userTest, 0, "testchat", true, false)
	assert.Error(t, err, "Private message")
}

func TestPrintTerms(t *testing.T) {
	var items = []repository.Definition{
		{Term: "term1", Meaning: "meaning 1"},
		{Term: "term2", Meaning: "meaning 2"},
	}

	result := PrintTerms(items)
	assert.Equal(t, "[ term1 term2 ]", result, "Last Command")
}
