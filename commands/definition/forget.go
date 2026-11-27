package command_definition

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
)

const ForgetHelpMessage = "!forget <term> - delete a <term> from the dictionary (only bot administrators)"
const ForgetDescription = "Delete a term from the dictionary."

// ForgetCommand definition
type ForgetCommand struct {
	Db          repository.DefinitionRepository
	HelpMessage string
}

// ShowHelp returns the help message for the command.
func (handler *ForgetCommand) ShowHelp(args ...string) string { return ForgetHelpMessage }
func (handler *ForgetCommand) ShowDescription() string        { return ForgetDescription }

// ProcessText run command
func (handler *ForgetCommand) ProcessText(text string, user repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error) {

	if private {
		return "", command.ErrNextCommand
	}

	commandPattern := regexp.MustCompile(`^!forget\s(\S*)$`)

	if commandPattern.MatchString(text) {
		// TODO: restrict !forget so it can only be triggered by bot administrators.
		if command.CheckLearnCommandOnChannel(channelName) {
			return "", command.ErrLearnDisabledChannel
		}
		term := commandPattern.FindStringSubmatch(text)
		def := repository.Definition{
			Term:      term[1],
			ChannelID: channelID,
			DeletedBy: sql.NullString{String: user.Username, Valid: true},
		}
		err := handler.Db.Forget(def)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return fmt.Sprintf("[%s] not found", def.Term), nil
			}
			if errors.Is(err, repository.ErrLocked) {
				return fmt.Sprintf("[%s] is locked", def.Term), nil
			}
			return "", command.ErrInternalError
		}
		return fmt.Sprintf("[%s] deleted", def.Term), nil
	}
	return "", command.ErrNextCommand
}
