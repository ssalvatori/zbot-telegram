package command_definition

import (
	"testing"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

var whoCommand = WhoCommand{}

func TestWhoCommand(t *testing.T) {

	whoCommand.Db = &repository.ZbotDatabaseMock{
		Term:     "foo",
		Meaning:  "bar",
		Author:   "ssalvatori",
		UpdateAt: 1604225446,
		CreateAt: 1604225446,
	}
	result, _ := whoCommand.ProcessText("!who foo", userTest, 0, "testchat", false, false)
	assert.Equal(t, "[foo] by [ssalvatori] on [2020-11-01 10:10:46 +0000 UTC] hits [0]", result, "Who Command OK")
}

func TestWhoCommandDisabledChannel(t *testing.T) {
	command.DisableLearnChannels = []string{"disabled-chat"}
	defer func() { command.DisableLearnChannels = nil }()
	_, err := whoCommand.ProcessText("!who foo", userTest, 0, "disabled-chat", false, false)
	assert.Equal(t, command.ErrLearnDisabledChannel, err)
}

func TestWhoCommandNotMatch(t *testing.T) {

	result, _ := whoCommand.ProcessText("!who6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "", result, "Empty output doesn't match")

	_, err := whoCommand.ProcessText("!who6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "no action in command", err.Error(), "Error output doesn't match")
}

func TestWhoCommandSetDb(t *testing.T) {
	whoCommand.SetDb(&repository.ZbotDatabaseMock{})
}

func TestWhoCommandNotFound(t *testing.T) {
	whoCommand.Db = &repository.ZbotDatabaseMock{
		NotFound: true,
	}
	const (
		input = "!who foo"
		want  = "Definition [foo] not found"
	)
	result, err := whoCommand.ProcessText(input, userTest, 0, "testchat", false, false)
	if err != nil {
		t.Fatalf("WhoCommand.ProcessText(%q) error = %v, want nil", input, err)
	}
	if result != want {
		t.Errorf("WhoCommand.ProcessText(%q) result = %q, want %q", input, result, want)
	}
}

func TestWhoCommandError(t *testing.T) {

	whoCommand.Db = &repository.ZbotDatabaseMock{
		RandDef: []repository.Definition{repository.Definition{Term: "foo", Meaning: "bar"}},
		Error:   true,
	}
	_, err := whoCommand.ProcessText("!who foo", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "DB Error")

	_, err = whoCommand.ProcessText("!who foo", userTest, 0, "testchat", true, false)
	assert.Error(t, err, "Private Message")
}
