package command_learn

import (
	"fmt"
	"regexp"

	"log/slog"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/db"
	"github.com/ssalvatori/zbot-telegram/user"
)

const StatsHelpMessage = "!stats - get the total number of terms"
const StatsDescription = "Get the total number of terms"

// StatsCommand definition
type StatsCommand struct {
	Db          db.ZbotDatabase
	HelpMessage string
}

// ShowHelp returns the help message for the command.
func (handler *StatsCommand) ShowHelp(args ...string) string { return StatsHelpMessage }
func (handler *StatsCommand) ShowDescription() string        { return StatsDescription }

// ProcessText run command
func (handler *StatsCommand) ProcessText(text string, user user.User, channelID int, channelName string, private bool, isCommand bool) (string, error) {

	if private {
		return "", command.ErrNextCommand
	}

	commandPattern := regexp.MustCompile(`^!stats$`)

	if commandPattern.MatchString(text) {
		if command.CheckLearnCommandOnChannel(channelName) {
			return "", command.ErrLearnDisabledChannel
		}
		statTotal, err := handler.Db.Statistics(uint(channelID))
		if err != nil {
			slog.Error("statistics error", "err", err)
			return "", db.ErrInternalError
		}
		return fmt.Sprintf("Number of definitions: %s", statTotal), nil

	}
	//	return "", result
	return "", command.ErrNextCommand
}
