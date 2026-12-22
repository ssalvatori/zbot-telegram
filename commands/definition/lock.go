package command_definition

import (
	"fmt"
	"regexp"

	"log/slog"

	command "github.com/ssalvatori/zbot-telegram/commands"
	"github.com/ssalvatori/zbot-telegram/repository"
)

const LockHelpMessage = "!lock <term> - lock a <term> to prevent modifications"
const LockDescription = "Lock a term to prevent modifications."

var lockPattern = regexp.MustCompile(`^!lock\s(\S*)$`)

// LockCommand definition
type LockCommand struct {
	Db          repository.DefinitionRepository
	HelpMessage string
	IsAdmin     func(userID int64) bool
}

// ShowHelp returns the help message for the command.
func (handler *LockCommand) ShowHelp(args ...string) string { return LockHelpMessage }
func (handler *LockCommand) ShowDescription() string        { return LockDescription }

// ProcessText run command
func (handler *LockCommand) ProcessText(text string, user repository.User, channelID uint, channelName string, private bool, isCommand bool) (string, error) {

	if err := privateGuard(private); err != nil {
		return "", err
	}

	if lockPattern.MatchString(text) {
		if handler.IsAdmin == nil || !handler.IsAdmin(user.ID) {
			return "You are not an administrator", nil
		}
		if err := channelGuard(channelName); err != nil {
			return "", err
		}
		term := lockPattern.FindStringSubmatch(text)
		def := repository.Definition{
			Author:    user.Username,
			Term:      term[1],
			ChannelID: channelID,
		}
		err := handler.Db.Lock(def)
		if err != nil {
			slog.Error("lock error", "err", err)
			return "", err
		}
		return fmt.Sprintf("[%s] locked", def.Term), nil
	}

	return "", command.ErrNextCommand
}
