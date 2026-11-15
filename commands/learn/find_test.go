package command_learn

import (
	"testing"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/db"
	"github.com/stretchr/testify/assert"
)

var findCommand = FindCommand{}

func TestFindCommandOK(t *testing.T) {

	findCommand.Db = &db.ZbotDatabaseMock{
		Term:    "bar",
		Meaning: "bar",
	}

	var result string

	result, _ = findCommand.ProcessText("!find foo", userTest, 0, "testchat", false, false)
	assert.Equal(t, "bar", result, "Last Command")
	findCommand.Db = &db.ZbotDatabaseMock{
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

	findCommand.Db = &db.ZbotDatabaseMock{
		RandDef: []db.Definition{db.Definition{Term: "foo", Meaning: "bar"}},
		Error:   true,
	}
	_, err := findCommand.ProcessText("!find lala", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "DB Error")
}
