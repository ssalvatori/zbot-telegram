package command_learn

import (
	"fmt"
	"regexp"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/db"
	"github.com/ssalvatori/zbot-telegram/user"
)

const ForgetHelpMessage = "!forget <term> - delete a <term> from the dictionary"
const ForgetDescription = "Delete a term from the dictionary."

// ForgetCommand definition
type ForgetCommand struct {
	Db          db.ZbotDatabase
	HelpMessage string
}

// ShowHelp returns the help message for the command.
func (handler *ForgetCommand) ShowHelp(args ...string) string { return ForgetHelpMessage }
func (handler *ForgetCommand) ShowDescription() string        { return ForgetDescription }

// ProcessText run command
func (handler *ForgetCommand) ProcessText(text string, user user.User, channelID int, channelName string, private bool, isCommand bool) (string, error) {

	if private {
		return "", command.ErrNextCommand
	}

	commandPattern := regexp.MustCompile(`^!forget\s(\S*)$`)

	if commandPattern.MatchString(text) {
		if command.CheckLearnCommandOnChannel(channelName) {
			return "", command.ErrLearnDisabledChannel
		}
		term := commandPattern.FindStringSubmatch(text)
		def := db.Definition{
			Term:      term[1],
			ChannelID: uint(channelID),
		}
		err := handler.Db.Forget(def)
		if err != nil {
			return "", command.ErrInternalError
		}
		return fmt.Sprintf("[%s] deleted", def.Term), nil
	}
	return "", command.ErrNextCommand
}
