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

var forgetPattern = regexp.MustCompile(`^!forget\s(\S*)$`)

// ForgetCommand definition
type ForgetCommand struct {
	Db          repository.DefinitionRepository
	HelpMessage string
	IsAdmin     func(userID int64) bool
}

// ShowHelp returns the help message for the command.
func (handler *ForgetCommand) ShowHelp(args ...string) string { return ForgetHelpMessage }
func (handler *ForgetCommand) ShowDescription() string        { return ForgetDescription }

// ProcessText run command
func (handler *ForgetCommand) ProcessText(text string, user repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error) {

	if err := privateGuard(private); err != nil {
		return "", err
	}

	if forgetPattern.MatchString(text) {
		if handler.IsAdmin == nil || !handler.IsAdmin(user.ID) {
			return "You are not an administrator", nil
		}
		if err := channelGuard(channelName); err != nil {
			return "", err
		}
		term := forgetPattern.FindStringSubmatch(text)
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
