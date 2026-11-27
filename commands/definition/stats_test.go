package command_definition

import (
	"testing"

	"github.com/ssalvatori/zbot-telegram/repository"
	"github.com/stretchr/testify/assert"
)

var statsCommand = StatsCommand{}

func TestStatsCommandOK(t *testing.T) {
	statsCommand.Db = &repository.ZbotDatabaseMock{
		StatisticsValue: "0",
		RandDef:         []repository.Definition{repository.Definition{Term: "foo", Meaning: "bar"}},
	}

	result, _ := statsCommand.ProcessText("!stats", userTest, 0, "testchat", false, false)
	assert.Equal(t, "Number of definitions: 0", result, "Stats Command")

}

func TestStatsCommandNotMatch(t *testing.T) {

	result, _ := statsCommand.ProcessText("!stats6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "", result, "Empty output doesn't match")

	_, err := statsCommand.ProcessText("!stats6", userTest, 0, "testchat", false, false)
	assert.Equal(t, "no action in command", err.Error(), "Error output doesn't match")
}

func TestStatsCommandError(t *testing.T) {

	statsCommand.Db = &repository.ZbotDatabaseMock{
		RandDef: []repository.Definition{repository.Definition{Term: "foo", Meaning: "bar"}},
		Error:   true,
	}
	_, err := statsCommand.ProcessText("!stats", userTest, 0, "testchat", false, false)
	assert.Error(t, err, "Internal error")

	_, err = statsCommand.ProcessText("!sstats", userTest, 0, "testchat", true, false)
	assert.Error(t, err, "Private message")
}
