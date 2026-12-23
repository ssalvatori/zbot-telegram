package command_definition

import (
	"testing"

	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

var learnCommand = LearnCommand{}

func TestLearnCommandOK(t *testing.T) {
	var result string
	learnCommand.Db = &repository.ZbotDatabaseMock{}

	result, _ = learnCommand.ProcessText("!learn foo bar", userTest, 0, "test", false, false)
	assert.Equal(t, "[foo] - [bar]", result, "Lean Command")

}

func TestLearnCommandNotMatch(t *testing.T) {

	result, err := learnCommand.ProcessText("!learn6 foor ala", userTest, 0, "test", false, false)
	assert.Equal(t, "", result, "Empty output")
	assert.Error(t, err, "Command doesn't match")

}

func TestLearnCommandError(t *testing.T) {

	learnCommand.Db = &repository.ZbotDatabaseMock{
		RandDef: []repository.Definition{repository.Definition{Term: "foo", Meaning: "bar"}},
		Error:   true,
	}
	_, err := learnCommand.ProcessText("!learn foo lala", userTest, 0, "test", false, false)
	assert.Error(t, err, "Internal error")

	_, err = learnCommand.ProcessText("!learn foo lala", userTest, 0, "test", true, false)
	assert.Error(t, err, "Private message")
}
