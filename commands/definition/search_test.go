package command_definition

import (
	"testing"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

var searchCommand = SearchCommand{}

func TestSearchCommandOK(t *testing.T) {

	var result string

	searchCommand.Db = &repository.ZbotDatabaseMock{
		SearchTerms: []string{"foo", "bar"},
	}

	result, _ = searchCommand.ProcessText("!search foo", userTest, 0, "testchat", false, false)
	assert.Equal(t, "foo bar", result, "Search Command")

	searchCommand.Db = &repository.ZbotDatabaseMock{
		SearchTerms: []string{},
	}

	result, _ = searchCommand.ProcessText("!search", userTest, 0, "testchat", false, false)
	assert.Equal(t, "", result, "Search empty")
}
func TestSearchCommandDisabledChannel(t *testing.T) {
	command.DisableLearnChannels = []string{"disabled-chat"}
	defer func() { command.DisableLearnChannels = nil }()
	_, err := searchCommand.ProcessText("!search foo", userTest, 0, "disabled-chat", false, false)
	assert.Equal(t, command.ErrLearnDisabledChannel, err)
}

func TestSearchCommandNotMatch(t *testing.T) {

	result, err := searchCommand.ProcessText("!search6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "", result, "Empty output doesn't match")
	assert.Equal(t, err, command.ErrNextCommand, "Error output doesn't match")
}

func TestSearchCommandError(t *testing.T) {

	searchCommand.Db = &repository.ZbotDatabaseMock{
		RandDef: []repository.Definition{repository.Definition{Term: "foo", Meaning: "bar"}},
		Error:   true,
	}
	_, err := searchCommand.ProcessText("!search foo", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "Internal Error")

	_, err = searchCommand.ProcessText("!search foo", userTest, 0, "testchat", true, false)
	assert.Error(t, err, "Private message")
}
